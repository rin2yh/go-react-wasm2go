#include <stdlib.h>
#include <string.h>
#include "quickjs.h"
#include "bundle.h"
#define EXPORT(n) __attribute__((export_name(n)))

static JSRuntime *rt;
static JSContext *ctx;
static char *out;
static size_t out_len;

static void set_out(JSValueConst v) {
  size_t n = 0;
  const char *s = JS_ToCStringLen(ctx, &n, v);
  free(out);
  out = NULL;
  out_len = 0;
  if (!s) return;
  out = malloc(n ? n : 1);
  if (out) { memcpy(out, s, n); out_len = n; }
  JS_FreeCString(ctx, s);
}

static int fail(void) {
  JSValue e = JS_GetException(ctx);
  set_out(e);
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

/* microtaskとmacrotaskを流し切り、溜まったDOM操作をrg_outに置く */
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
  JSValue r = call("__flush", 0, NULL);
  if (JS_IsException(r)) return fail();
  set_out(r);
  JS_FreeValue(ctx, r);
  return 0;
}

EXPORT("rg_alloc") void *rg_alloc(size_t n) { return malloc(n ? n : 1); }
EXPORT("rg_free") void rg_free(void *p) { free(p); }
EXPORT("rg_out") char *rg_out(void) { return out; }
EXPORT("rg_out_len") size_t rg_out_len(void) { return out_len; }

/* 0: 成功, 1: 例外 (rg_outにメッセージ) */
EXPORT("rg_init") int rg_init(void) {
  rt = JS_NewRuntime();
  if (!rt) return 1;
  JS_SetMaxStackSize(rt, 1024 * 1024);
  ctx = JS_NewContext(rt);
  if (!ctx) return 1;
  JSValue f = JS_ReadObject(ctx, react_bundle, react_bundle_size, JS_READ_OBJ_BYTECODE);
  if (JS_IsException(f)) return fail();
  JSValue r = JS_EvalFunction(ctx, f);
  if (JS_IsException(r)) return fail();
  JS_FreeValue(ctx, r);
  return settle();
}

EXPORT("rg_event") int rg_event(const char *json, size_t len) {
  JSValue a = JS_NewStringLen(ctx, json, len);
  JSValue r = call("__host", 1, &a);
  JS_FreeValue(ctx, a);
  if (JS_IsException(r)) return fail();
  JS_FreeValue(ctx, r);
  return settle();
}
