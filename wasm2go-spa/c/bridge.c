#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include "quickjs.h"
#define EXPORT(n) __attribute__((export_name(n)))
#define IMPORT(n) __attribute__((import_module("go"), import_name(n)))

static JSRuntime *rt;
static JSContext *ctx;

/* DOM操作の列、またはエラーメッセージ。次の呼び出しで上書きされる */
static uint8_t *out;
static size_t out_len, out_cap;
static int op_count, prevented;
static double next_timer;

static int reserve(size_t n) {
  if (out_cap - out_len >= n) return 1;
  size_t cap = out_cap ? out_cap * 2 : 4096;
  while (cap - out_len < n) cap *= 2;
  uint8_t *p = realloc(out, cap);
  if (!p) return 0;
  out = p;
  out_cap = cap;
  return 1;
}

static int put_uint(uint32_t v) {
  if (!reserve(5)) return 0;
  for (; v >= 0x80; v >>= 7) out[out_len++] = v | 0x80;
  out[out_len++] = v;
  return 1;
}

static int put_str(JSValueConst v) {
  size_t n;
  const char *s = JS_ToCStringLen(ctx, &n, v);
  if (!s) return 0;
  int ok = put_uint(n) && reserve(n);
  if (ok) { memcpy(out + out_len, s, n); out_len += n; }
  JS_FreeCString(ctx, s);
  return ok;
}

/* __op(code, id, ...args): 数値はuvarint、文字列は長さ(uvarint)とUTF-8 */
static JSValue js_op(JSContext *c, JSValueConst self, int argc, JSValueConst *argv) {
  size_t start = out_len;
  for (int i = 0; i < argc; i++) {
    uint32_t n;
    int ok = JS_IsString(argv[i]) ? put_str(argv[i])
                                  : !JS_ToUint32(c, &n, argv[i]) && put_uint(n);
    if (!ok) {
      out_len = start;
      return JS_HasException(c) ? JS_EXCEPTION : JS_ThrowOutOfMemory(c);
    }
  }
  op_count++;
  return JS_UNDEFINED;
}

/* 溜まっているmicrotaskをその場で流す。ブラウザはユーザー操作のリスナーを1つ呼ぶたびにこれを行う */
static JSValue js_jobs(JSContext *c, JSValueConst self, int argc, JSValueConst *argv) {
  JSContext *x;
  int n;
  while ((n = JS_ExecutePendingJob(rt, &x)) > 0) {}
  return n < 0 ? JS_EXCEPTION : JS_UNDEFINED;
}

/* ---- Goとの値の受け渡し。形式は docs/adr/0008-go-components.md ---- */
enum { V_UNDEF, V_NULL, V_FALSE, V_TRUE, V_INT, V_FLOAT, V_STR, V_ARRAY, V_OBJECT, V_BOX, V_FUNC, V_REF, V_ELEMENT, V_ERROR };

/* Goの関数を呼ぶ。引数は配列1つ。戻り値は rg_in の長さ、投げるときは -長さ-1 */
IMPORT("call") int go_call(int handle, const uint8_t *args, size_t len);
IMPORT("free") void go_free(int handle);
/* rg_in を読み終えた。ここから先、箱が消えたらGoの値も手放してよい */
IMPORT("read") void go_read(void);

static JSClassID box_class;
/* 番号→Goの値を包んだJSオブジェクト。参照は数えず、finalizerで消す */
static JSValue *boxes;
static int boxes_cap;
/* Goが持っているJSの値 */
static JSValue *refs;
static int refs_cap, refs_free = -1, *refs_next;
/* Goから呼べるJSの関数。0番は要素を作る関数 */
static JSValue table[64];

static uint8_t *in, *val;
static size_t in_cap, val_len, val_cap;

static void box_finalizer(JSRuntime *r, JSValueConst v) {
  int id = (int)(intptr_t)JS_GetOpaque(v, box_class);
  boxes[id] = JS_UNDEFINED;
  go_free(id);
}
static JSClassDef box_def = {"Go", .finalizer = box_finalizer};

static JSValue new_box(int id) {
  if (id >= boxes_cap) {
    int cap = boxes_cap ? boxes_cap * 2 : 256;
    while (cap <= id) cap *= 2;
    boxes = realloc(boxes, cap * sizeof *boxes);
    for (; boxes_cap < cap; boxes_cap++) boxes[boxes_cap] = JS_UNDEFINED;
  }
  if (!JS_IsUndefined(boxes[id])) return JS_DupValue(ctx, boxes[id]);
  JSValue v = JS_NewObjectClass(ctx, box_class);
  if (JS_IsException(v)) return v;
  JS_SetOpaque(v, (void *)(intptr_t)id);
  return boxes[id] = v;
}

static int new_ref(JSValue v) {
  if (refs_free < 0) {
    int cap = refs_cap ? refs_cap * 2 : 256;
    refs = realloc(refs, cap * sizeof *refs);
    refs_next = realloc(refs_next, cap * sizeof *refs_next);
    for (int i = cap - 1; i >= refs_cap; i--) { refs_next[i] = refs_free; refs_free = i; }
    refs_cap = cap;
  }
  int id = refs_free;
  refs_free = refs_next[id];
  refs[id] = v;
  return id;
}

static uint32_t get_uint(const uint8_t **p) {
  uint32_t v = 0;
  for (int s = 0;; s += 7) {
    uint8_t b = *(*p)++;
    v |= (uint32_t)(b & 0x7f) << s;
    if (b < 0x80) return v;
  }
}

static JSValue js_go_func(JSContext *c, JSValueConst self, int argc, JSValueConst *argv, int magic, JSValueConst *data);

static JSValue get_value(const uint8_t **p) {
  uint8_t tag = *(*p)++;
  switch (tag) {
    case V_NULL: return JS_NULL;
    case V_FALSE: return JS_FALSE;
    case V_TRUE: return JS_TRUE;
    case V_INT: {
      uint32_t v = get_uint(p);
      return JS_NewInt32(ctx, (int32_t)(v >> 1) ^ -(int32_t)(v & 1));
    }
    case V_FLOAT: {
      double d;
      memcpy(&d, *p, 8);
      *p += 8;
      return JS_NewFloat64(ctx, d);
    }
    case V_STR: {
      uint32_t n = get_uint(p);
      *p += n;
      return JS_NewStringLen(ctx, (const char *)*p - n, n);
    }
    case V_ARRAY: {
      uint32_t n = get_uint(p);
      JSValue a = JS_NewArray(ctx);
      for (uint32_t i = 0; i < n; i++) JS_SetPropertyUint32(ctx, a, i, get_value(p));
      return a;
    }
    case V_OBJECT: {
      uint32_t n = get_uint(p);
      JSValue o = JS_NewObject(ctx);
      while (n--) {
        uint32_t l = get_uint(p);
        JSAtom k = JS_NewAtomLen(ctx, (const char *)*p, l);
        *p += l;
        JS_DefinePropertyValue(ctx, o, k, get_value(p), JS_PROP_C_W_E);
        JS_FreeAtom(ctx, k);
      }
      return o;
    }
    case V_BOX: return new_box(get_uint(p));
    case V_FUNC: {
      JSValue b = new_box(get_uint(p));
      JSValue f = JS_NewCFunctionData(ctx, js_go_func, 0, 0, 1, &b);
      JS_FreeValue(ctx, b);
      return f;
    }
    case V_REF: return JS_DupValue(ctx, refs[get_uint(p)]);
    case V_ELEMENT: { /* type, props, key */
      JSValue a[3];
      for (int i = 0; i < 3; i++) a[i] = get_value(p);
      JSValue e = JS_Call(ctx, table[0], JS_UNDEFINED, 3, a);
      for (int i = 0; i < 3; i++) JS_FreeValue(ctx, a[i]);
      return e;
    }
    case V_ERROR: { /* message, panicの値 */
      JSValue m = get_value(p), e = JS_NewError(ctx);
      JS_DefinePropertyValueStr(ctx, e, "message", m, JS_PROP_C_W_E);
      JS_DefinePropertyValueStr(ctx, e, "go", get_value(p), JS_PROP_C_W_E);
      return e;
    }
  }
  return JS_UNDEFINED;
}

/* 読んでいる途中でGCが走ると、これから参照する箱が消えることがあるので止めておく */
static JSValue read_in(void) {
  size_t t = JS_GetGCThreshold(rt);
  JS_SetGCThreshold(rt, (size_t)-1);
  const uint8_t *p = in;
  JSValue v = get_value(&p);
  JS_SetGCThreshold(rt, t);
  go_read();
  return v;
}

static uint8_t *val_grow(size_t n) {
  if (val_cap - val_len < n) {
    val_cap = val_cap * 2 + n + 1024;
    val = realloc(val, val_cap);
  }
  uint8_t *p = val + val_len;
  val_len += n;
  return p;
}
static void val_uint(uint32_t v) {
  for (; v >= 0x80; v >>= 7) *val_grow(1) = v | 0x80;
  *val_grow(1) = v;
}

static void put_value(JSValueConst v) {
  int id;
  double d;
  if (JS_IsUndefined(v)) *val_grow(1) = V_UNDEF;
  else if (JS_IsNull(v)) *val_grow(1) = V_NULL;
  else if (JS_IsBool(v)) *val_grow(1) = JS_ToBool(ctx, v) ? V_TRUE : V_FALSE;
  else if (JS_IsNumber(v)) {
    JS_ToFloat64(ctx, &d, v);
    *val_grow(1) = V_FLOAT;
    memcpy(val_grow(8), &d, 8);
  } else if (JS_IsString(v)) {
    size_t n;
    const char *s = JS_ToCStringLen(ctx, &n, v);
    *val_grow(1) = V_STR;
    val_uint(n);
    memcpy(val_grow(n), s, n);
    JS_FreeCString(ctx, s);
  } else if (JS_GetClassID(v) == box_class) {
    *val_grow(1) = V_BOX;
    val_uint((int)(intptr_t)JS_GetOpaque(v, box_class));
  } else if (JS_IsArray(v)) {
    int64_t n = 0;
    JS_GetLength(ctx, v, &n);
    *val_grow(1) = V_ARRAY;
    val_uint(n);
    for (int64_t i = 0; i < n; i++) {
      JSValue x = JS_GetPropertyInt64(ctx, v, i);
      put_value(x);
      JS_FreeValue(ctx, x);
    }
  } else {
    id = new_ref(JS_DupValue(ctx, v));
    *val_grow(1) = V_REF;
    val_uint(id);
  }
}

static JSValue call_go(JSValueConst box, int argc, JSValueConst *argv) {
  int id = (int)(intptr_t)JS_GetOpaque(box, box_class);
  val_len = 0;
  *val_grow(1) = V_ARRAY;
  val_uint(argc);
  for (int i = 0; i < argc; i++) put_value(argv[i]);
  int thrown = go_call(id, val, val_len);
  JSValue v = read_in();
  return thrown ? JS_Throw(ctx, v) : v;
}

static JSValue js_go_func(JSContext *c, JSValueConst self, int argc, JSValueConst *argv, int magic, JSValueConst *data) {
  return call_go(data[0], argc, argv);
}
/* __go(box, ...args) */
static JSValue js_go(JSContext *c, JSValueConst self, int argc, JSValueConst *argv) {
  if (argc < 1 || JS_GetClassID(argv[0]) != box_class) return JS_ThrowTypeError(c, "not a Go value");
  return call_go(argv[0], argc - 1, argv + 1);
}
/* __table([...]) */
static JSValue js_table(JSContext *c, JSValueConst self, int argc, JSValueConst *argv) {
  int64_t n = 0;
  JS_GetLength(c, argv[0], &n);
  for (int i = 0; i < n && i < 64; i++) table[i] = JS_GetPropertyInt64(c, argv[0], i);
  return JS_UNDEFINED;
}

/* Go→JSの値を書く場所。読み終わるまで他の呼び出しは挟まらない */
EXPORT("rg_in") uint8_t *rg_in(size_t n) {
  if (n > in_cap) { free(in); in = malloc(in_cap = n * 2); }
  return in;
}
/* table[fn] を rg_in の配列を引数にして呼ぶ。結果は rg_val。1なら例外で、rg_valは投げられた値 */
EXPORT("rg_call") int rg_call(int fn) {
  JSValue a = read_in(), args[8];
  int64_t n = 0;
  JS_GetLength(ctx, a, &n);
  if (n > 8) n = 8;
  for (int i = 0; i < n; i++) args[i] = JS_GetPropertyInt64(ctx, a, i);
  JS_FreeValue(ctx, a);
  JSValue r = JS_Call(ctx, table[fn], JS_UNDEFINED, n, args);
  for (int i = 0; i < n; i++) JS_FreeValue(ctx, args[i]);
  int thrown = JS_IsException(r);
  if (thrown) r = JS_GetException(ctx);
  val_len = 0;
  put_value(r);
  JS_FreeValue(ctx, r);
  return thrown;
}
EXPORT("rg_val") uint8_t *rg_val(void) { return val; }
EXPORT("rg_val_len") size_t rg_val_len(void) { return val_len; }
EXPORT("rg_unref") void rg_unref(int id) {
  JSValue v = refs[id];
  refs[id] = JS_UNDEFINED;
  refs_next[id] = refs_free;
  refs_free = id;
  JS_FreeValue(ctx, v);
}

static int fail(void) {
  JSValue e = JS_GetException(ctx);
  JSValue stack = JS_GetPropertyStr(ctx, e, "stack");
  size_t n = 0;
  const char *s = JS_ToCStringLen(ctx, &n, e), *st = JS_ToCString(ctx, stack);
  out_len = 0;
  op_count = 0;
  if (s && reserve(n + 1)) { memcpy(out, s, n); out[n] = '\n'; out_len = n + 1; }
  if (JS_IsString(stack) && st && reserve(strlen(st))) { memcpy(out + out_len, st, strlen(st)); out_len += strlen(st); }
  JS_FreeCString(ctx, s);
  JS_FreeCString(ctx, st);
  JS_FreeValue(ctx, stack);
  JS_FreeValue(ctx, e);
  return 1;
}

static JSValue call(const char *name, int argc, JSValue *argv) {
  JSValue g = JS_GetGlobalObject(ctx);
  JSValue f = JS_GetPropertyStr(ctx, g, name);
  JSValue r = JS_Call(ctx, f, g, argc, argv);
  JS_FreeValue(ctx, f);
  JS_FreeValue(ctx, g);
  return r;
}

/* microtaskとmacrotaskを流し切る */
static int settle(void) {
  for (;;) {
    JSContext *c;
    int n;
    while ((n = JS_ExecutePendingJob(rt, &c)) > 0) {}
    if (n < 0) return fail();
    JSValue r = call("__macrotask", 0, NULL);
    if (JS_IsException(r)) return fail();
    int more = JS_ToBool(ctx, r);
    JS_FreeValue(ctx, r);
    if (!more) break;
  }
  JSValue r = call("__next", 0, NULL);
  if (JS_IsException(r) || JS_ToFloat64(ctx, &next_timer, r)) return fail();
  JS_FreeValue(ctx, r);
  return 0;
}

EXPORT("rg_alloc") void *rg_alloc(size_t n) { return malloc(n ? n : 1); }
EXPORT("rg_free") void rg_free(void *p) { free(p); }
EXPORT("rg_out") uint8_t *rg_out(void) { return out; }
EXPORT("rg_out_len") size_t rg_out_len(void) { return out_len; }
EXPORT("rg_op_count") int rg_op_count(void) { return op_count; }
EXPORT("rg_next") double rg_next(void) { return next_timer; }
EXPORT("rg_prevented") int rg_prevented(void) { return prevented; }

/* 期限を過ぎた実行を止める。0なら無制限 */
static double deadline;
static double now_ms(void) {
  struct timespec t;
  clock_gettime(CLOCK_MONOTONIC, &t);
  return t.tv_sec * 1e3 + t.tv_nsec / 1e6;
}
static int on_interrupt(JSContext *c, void *opaque) { return deadline && now_ms() > deadline; }
EXPORT("rg_limit") void rg_limit(double ms) { deadline = ms > 0 ? now_ms() + ms : 0; }

/* 以下は 0: 成功, 1: 例外 (rg_outにメッセージ) */
EXPORT("rg_init") int rg_init(void) {
  rt = JS_NewRuntime();
  if (!rt) return 1;
  JS_SetMaxStackSize(rt, 1024 * 1024);
  JS_SetInterruptHandler(rt, on_interrupt, NULL);
  ctx = JS_NewContext(rt);
  if (!ctx) return 1;
  JSValue g = JS_GetGlobalObject(ctx);
  JS_SetPropertyStr(ctx, g, "__op", JS_NewCFunction(ctx, js_op, "__op", 4));
  JS_SetPropertyStr(ctx, g, "__jobs", JS_NewCFunction(ctx, js_jobs, "__jobs", 0));
  JS_SetPropertyStr(ctx, g, "__go", JS_NewCFunction(ctx, js_go, "__go", 1));
  JS_SetPropertyStr(ctx, g, "__table", JS_NewCFunction(ctx, js_table, "__table", 1));
  JS_FreeValue(ctx, g);
  JS_NewClassID(rt, &box_class);
  JS_NewClass(rt, box_class, &box_def);
  return 0;
}

/* Goがrg_callなどで変えた状態を反映する */
EXPORT("rg_settle") int rg_settle(void) {
  return settle();
}
EXPORT("rg_begin") void rg_begin(void) {
  out_len = 0;
  op_count = 0;
}

/* qjscが出力したバイトコードを実行する */
EXPORT("rg_load") int rg_load(const uint8_t *code, size_t len) {
  out_len = 0;
  op_count = 0;
  JSValue f = JS_ReadObject(ctx, code, len, JS_READ_OBJ_BYTECODE);
  if (JS_IsException(f)) return fail();
  JSValue r = JS_EvalFunction(ctx, f);
  if (JS_IsException(r)) return fail();
  JS_FreeValue(ctx, r);
  return settle();
}

EXPORT("rg_event") int rg_event(const char *json, size_t len) {
  out_len = 0;
  op_count = 0;
  JSValue a = JS_NewStringLen(ctx, json, len);
  JSValue r = call("__host", 1, &a);
  JS_FreeValue(ctx, a);
  if (JS_IsException(r)) return fail();
  prevented = JS_ToBool(ctx, r);
  JS_FreeValue(ctx, r);
  return settle();
}
