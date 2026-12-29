#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include "quickjs.h"
#define EXPORT(n) __attribute__((export_name(n)))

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
  JS_FreeValue(ctx, g);
  return 0;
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
