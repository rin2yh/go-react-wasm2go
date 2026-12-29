// Porfforで変換するテストと、外のブラウザとの橋渡し。QuickJS版（wasm2go-spa/go/browser/window.go）と同じ規則で見せる。
Porffor.c`
static u32 host_top(void) { return 0; } // 関数の定義で始まるものだけが、Cの先頭に置かれる
#define HOST_MAX 32
typedef struct { u32 tag, len; f64 v; } host_slot;
enum { H_UNDEF, H_NULL, H_BOOL, H_NUM, H_LATIN1, H_UTF16, H_OBJ, H_FN, H_GUEST, H_THROW, H_ARRAY, H_BIGINT };
extern void host_op(u32 op, u32 n) __attribute__((import_module("host"), import_name("op")));
static host_slot host_buf[HOST_MAX];
static jsval host_dispatch, host_too_deep_text;
static u32 host_depth;
__attribute__((export_name("buf"))) void *guest_buf(void) { return host_buf; }
__attribute__((export_name("alloc"))) void *guest_alloc(u32 n) { return malloc(n); }
`;
const G = [globalThis][0]; globalThis.__g = G;
const GET = 1, SET = 2, HAS = 3, DELETE = 4, CALL = 5, NEW = 6, OBJECT = 8, ARRAY = 9, INSTANCE = 10, ERROR = 11;
// テストがMap.prototype.setを差し替えても、橋渡しの中の表には影響させない
const mapSet = Map.prototype.set, mapGet = Map.prototype.get, mapHas = Map.prototype.has;
const table = () => { const m = new Map(); m.set = mapSet; m.get = mapGet; m.has = mapHas; return m; };
const made = table(), ids = table(), guests = [], guestIds = table();
const H = Symbol("host");

const putString = (i, v) => { Porffor.c`{
  const u32 p = porf_jv_ptr(${v});
  host_buf[(u32)porf_jv_val(${i})] = (host_slot){ porf_jv_type(${v}) == 195 ? H_LATIN1 : H_UTF16, *(u32*)(MEM + p), (f64)(uintptr_t)(MEM + p + 4) };
}`; };
const putNumber = (i, tag, v) => { Porffor.c`host_buf[(u32)porf_jv_val(${i})] = (host_slot){ (u32)porf_jv_val(${tag}), 0, porf_jv_val(${v}) };`; };
const op = (code, n) => { Porffor.c`host_op((u32)porf_jv_val(${code}), (u32)porf_jv_val(${n}));`; };
const number = () => { let n = 0; Porffor.c`${n} = host_buf[0].v;`; return n; };

// putは、readyを通した値だけを受け取る。
const put = (i, v) => {
  const t = typeof v;
  if (t === "string") putString(i, v);
  else if (t === "number") putNumber(i, 3, v);
  else if (t === "boolean") putNumber(i, 2, v ? 1 : 0);
  else if (t === "bigint") { putString(i, String(v)); Porffor.c`host_buf[(u32)porf_jv_val(${i})].tag = H_BIGINT;`; }
  else if (v === undefined || t === "symbol") putNumber(i, 0, 0);
  else if (v === null) putNumber(i, 1, 0);
  else {
    const id = v === G ? 0 : ids.get(v);
    if (id !== undefined) putNumber(i, 6, id);
    else {
      let g = guestIds.get(v);
      if (g === undefined) { g = guests.length; guests.push(v); guestIds.set(v, g); }
      putNumber(i, 8, g);
    }
  }
};
// 関数とエラーは同じものを、そのほかのオブジェクトは写しを渡す。戻ってきたら元のオブジェクトにする。
class Copy { constructor(id) { this.id = id; } }
let copying = null;
const copy = (v) => {
  if (v instanceof Error) {
    const name = String(v.name), message = String(v.message), stack = String(v.stack);
    putString(0, name); putString(1, message); putString(2, stack); op(ERROR, 3);
    const id = number(); made.set(id, v); ids.set(v, id);
    return id;
  }
  const outer = copying; copying ??= table();
  try {
    const seen = copying.get(v);
    if (seen !== undefined) return seen;
    op(Array.isArray(v) ? ARRAY : OBJECT, 0);
    const id = number(); made.set(id, v); copying.set(v, id);
    if (Array.isArray(v)) for (let i = 0; i < v.length; i++) set(id, String(i), v[i]);
    else {
      for (const k of Object.getOwnPropertyNames(v)) set(id, k, v[k]);
      const p = Object.getPrototypeOf(v);
      if (p !== Object.prototype && p !== null) for (const k of ["toString", "then"]) if (typeof v[k] === "function") set(id, k, v[k]);
    }
    return id;
  } finally { copying = outer; }
};
const ready = (v) => (v !== null && typeof v === "object" && v !== G && !ids.has(v) ? new Copy(copy(v)) : v);
const place = (i, v) => { if (v !== null && typeof v === "object" && v !== G && !ids.has(v)) putNumber(i, 6, v.id); else put(i, v); }; // instanceofは原型を外に尋ねるので使わない
const set = (id, k, v) => { v = ready(v); putNumber(0, 6, id); putString(1, k); place(2, v); op(SET, 3); take(0); };
const get = (id, k) => { putNumber(0, 6, id); putString(1, k); op(GET, 2); return take(0); };

const take = (i) => {
  let tag = 0, n = 0, s;
  Porffor.c`{
  const host_slot h = host_buf[(u32)porf_jv_val(${i})];
  ${tag} = h.tag; ${n} = h.v;
  if (h.tag == H_LATIN1) { ${s} = porf_bstr_of((const char*)(uintptr_t)h.v, h.len); free((void*)(uintptr_t)h.v); }
  if (h.tag == H_UTF16) {
    const u32 p = porf_alloc(4 + h.len * 2, 67);
    *(u32*)(MEM + p) = h.len; memcpy(MEM + p + 4, (void*)(uintptr_t)h.v, h.len * 2); free((void*)(uintptr_t)h.v);
    ${s} = (jsval){ (f64)p, 67 };
  }
}`;
  if (tag === 3) return n;
  if (tag === 4 || tag === 5) return s;
  if (tag === 0) return undefined;
  if (tag === 1) return null;
  if (tag === 2) return n !== 0;
  if (tag === 8) return guests[n];
  if (tag === 9) throw value(n, false);
  if (tag === 10) { // 配列は写しを受け取る
    if (made.has(n)) return made.get(n);
    const a = [], l = get(n, "length");
    for (let j = 0; j < l; j++) a.push(get(n, String(j)));
    return a;
  }
  return value(n, tag === 7);
};
const value = (id, isFunction) => (id === 0 ? G : made.get(id) ?? wrap(id, isFunction));

const shared = { _p: true, _reactRetry: true, __reactViewTransition: true };
const windows = table();
const isWindow = (id) => {
  let w = windows.get(id);
  if (w === undefined) { w = id !== 0 && String(tagOf(wrap(id, false))).startsWith("[object Window"); windows.set(id, w); }
  return w;
};
const local = (t, k) => typeof k === "string" && k[0] === "_" && shared[k] !== true && (typeof t === "function" || !isWindow(t[H]));
const own = (t, k) => Object.prototype.hasOwnProperty.call(t, k);
const named = (k) => (typeof k === "symbol" ? wellKnown.get(k) : k); // ブラウザに通じるsymbolだけを渡す
const settable = { location: true, name: true, status: true, opener: true };
const plainTarget = (k) => k === H || k === "prototype" || k === "length" || k === "name";

const handler = {
  get(t, k, r) {
    if (k === H) return t[H];
    if (typeof k === "symbol") {
      if (k === Symbol.hasInstance) return (v) => { const id = v === G ? 0 : ids.get(v); if (id === undefined) return false; putNumber(0, 6, id); putNumber(1, 6, t[H]); op(INSTANCE, 2); return take(0); };
      const n = wellKnown.get(k);
      if (n === undefined) return t[k];
      const f = hostSymbol(wrap(t[H], typeof t === "function"), n);
      return n === "iterator" && typeof f === "function" ? function () { return iterator(Reflect.apply(f, this, [])); } : callable(f);
    }
    if (local(t, k)) return t[k];
    if (typeof t === "function") {
      if (k === "call" || k === "apply") return Function.prototype[k];
      if (k === "bind") return function (self, ...a) { const f = this; return (...b) => Reflect.apply(f, self, [...a, ...b]); };
    }
    const v = get(t[H], k);
    return k === "toString" || k === "valueOf" || k === "then" ? callable(v) : v; // 言語の仕組みが直接呼ぶもの
  },
  set(t, k, v, r) {
    if (typeof k === "symbol" || local(t, k)) { if (r === G) define(G, k, v); else t[k] = v; return true; }
    const id = r === G ? 0 : ids.get(r);
    if (id === undefined || (r === G && !settable[k] && !k.startsWith("on"))) { define(r, k, v); return true; } // 新しいグローバル変数や、ブラウザのオブジェクトを原型に持つもの
    set(id, k, v);
    return true;
  },
  has(t, k) {
    if (typeof k === "symbol") return k in t;
    if (local(t, k)) return own(t, k);
    putNumber(0, 6, t[H]); putString(1, k); op(HAS, 2); return take(0);
  },
  deleteProperty(t, k) { if (typeof k === "symbol" || local(t, k)) delete t[k]; else { putNumber(0, 6, t[H]); putString(1, k); op(DELETE, 2); take(0); } return true; },
  apply(t, self, args) { return call(CALL, t[H], self, args); },
  construct(t, args) { return call(NEW, t[H], undefined, args); },
  getPrototypeOf(t) { return hostProto(wrap(t[H], typeof t === "function")); },
  ownKeys(t) { return [...hostKeys(wrap(t[H], typeof t === "function")), ...Object.keys(t).filter((k) => k[0] === "_")]; },
  getOwnPropertyDescriptor(t, k) {
    if (typeof k === "symbol" || local(t, k)) return k === H ? undefined : Object.getOwnPropertyDescriptor(t, k);
    const d = hostDescribe(wrap(t[H], typeof t === "function"), k);
    if (!d) return undefined;
    const r = { configurable: d[0], enumerable: d[1] };
    if (d[2]) { r.get = callable(d[3]); r.set = callable(d[4]); } else { r.value = d[3]; r.writable = d[4]; }
    return r;
  },
  defineProperty(t, k, d) {
    if (typeof k === "symbol" || local(t, k)) { Object.defineProperty(t, k, d); return true; }
    const c = {};
    for (const n of ["configurable", "enumerable", "writable", "value", "get", "set"]) if (n in d) c[n] = d[n];
    hostDefine(wrap(t[H], typeof t === "function"), k, c);
    return true;
  },
};
// Porfforは、getterやSymbol.iteratorにProxyを受け付けない。普通の関数で包む
const wrapped = table();
const callable = (f) => {
  if (typeof f !== "function" || !ids.has(f)) return f;
  let w = wrapped.get(f);
  if (w === undefined) { w = function (...a) { return Reflect.apply(f, this, a); }; wrapped.set(f, w); ids.set(w, ids.get(f)); }
  return w;
};
// Promiseのthenも、Proxyを渡すと黙って無視する
for (const k of ["then", "catch", "finally"]) {
  const real = Promise.prototype[k];
  Object.defineProperty(Promise.prototype, k, { value: function (...a) { return Reflect.apply(real, this, a.map(callable)); }, writable: true, enumerable: false, configurable: true });
}
const iterator = (it) => ({ next() { const r = it.next(); return { value: r.value, done: r.done }; }, [Symbol.iterator]() { return this; } });
const define = (o, k, v) => { const d = Object.getOwnPropertyDescriptor(o, k); if (d) d.value = v; Object.defineProperty(o, k, d ?? { value: v, writable: true, enumerable: true, configurable: true }); };
const call = (code, f, self, args) => {
  const a = [];
  for (let i = 0; i < args.length; i++) a.push(ready(args[i]));
  self = ready(self);
  if (a.length > 28) { // 入れ物は1つだけなので、長い引数は配列にして渡す
    op(ARRAY, 0);
    const list = number();
    for (let i = 0; i < a.length; i++) { putNumber(0, 6, list); putString(1, String(i)); place(2, a[i]); op(SET, 3); take(0); }
    putNumber(0, 6, ids.get(hostSpread)); put(1, undefined); putNumber(2, 6, f); place(3, self); putNumber(4, 6, list); put(5, code === NEW); op(CALL, 6);
    return take(0);
  }
  putNumber(0, 6, f); place(1, self);
  for (let i = 0; i < a.length; i++) place(i + 2, a[i]);
  op(code, a.length + 2);
  return take(0);
};
const wrap = (id, isFunction) => {
  let p = made.get(id);
  if (p !== undefined) return p;
  const t = isFunction ? function () {} : {};
  t[H] = id;
  p = new Proxy(t, handler);
  made.set(id, p); ids.set(p, id);
  return p;
};

// 外から関数を呼ぶ入口。slotには this と引数が並び、結果は0番に返す。
const dispatch = (g, n) => {
  if (g === -1) { G.__start(); put(0, undefined); return; }
  const a = [];
  for (let i = 0; i < n; i++) a.push(take(i));
  let r;
  try { r = ready(Reflect.apply(guests[g], a[0], a.slice(1))); }
  catch (e) { r = undefined; report(e); }
  place(0, r);
};
const report = (e) => {
  const f = G.__uncaught ?? G.reportError; // __uncaughtは、Nodeの環境だけにある
  try { f(e); } catch (x) { host.reportError(e); }
};
const start = (f) => { Porffor.c`host_dispatch = ${f};`; };
start(dispatch);
const deep = (s) => { Porffor.c`host_too_deep_text = ${s};`; };
deep("Maximum call stack size exceeded"); // Reactはこの文面で見分ける

const wellKnown = new Map([[Symbol.iterator, "iterator"], [Symbol.asyncIterator, "asyncIterator"], [Symbol.toStringTag, "toStringTag"], [Symbol.toPrimitive, "toPrimitive"]]);
const host = wrap(0, false);
const js = (...a) => new host.Function(...a);
// thisが付かないように、1つずつ変数に置く
const hostSymbol = js("o", "n", "return o[Symbol[n]]");
const hostProto = js("o", "return Object.getPrototypeOf(o)");
const hostKeys = js("o", "return Object.getOwnPropertyNames(o)");
const hostDescribe = js("o", "k", "const d = Object.getOwnPropertyDescriptor(o, k); return d && ('value' in d ? [d.configurable, d.enumerable, false, d.value, d.writable] : [d.configurable, d.enumerable, true, d.get, d.set])");
const hostDefine = js("o", "k", "d", "Object.defineProperty(o, k, d)");
const hostSpread = js("f", "self", "a", "make", "return make ? new f(...a) : f.apply(self, a)");
const tagOf = js("o", "return Object.prototype.toString.call(o)");
made.set(ids.get(host.Object.prototype), Object.prototype);

// Porfforが自分で持つconsoleやsetTimeoutは外し、ブラウザのものを使う。書き換えはpack.mjsが行う
const language = /^(globalThis|undefined|NaN|Infinity|eval|is(NaN|Finite)|parse(Int|Float)|(en|de)codeURI(Component)?|(un)?escape|__g|Object|Function|Array|String|Number|Boolean|Symbol|BigInt|Math|JSON|Date|RegExp|Promise|Proxy|Reflect|Atomics|DataView|Iterator|Map|Set|Weak(Map|Set|Ref)|FinalizationRegistry|(Shared)?ArrayBuffer|\w*Error|(Big)?(Ui|I)nt\w*Array|Float\d+Array|Generator\w*|Async\w*)$/;
G.Math = Math; G.Date = Date; G.Error = Error; G.AggregateError = AggregateError; // テストが差し替えるもの
for (const k of Object.getOwnPropertyNames(G)) if (!language.test(k)) delete G[k];
Object.setPrototypeOf(G, host);
G.window = G; G.self = G;
G.queueMicrotask = (f) => { Promise.resolve().then(f); };
Error.captureStackTrace = () => {};

G.__page = (k, v) => (v === undefined ? host[k] : void set(0, k, v));
G.__send = host.send;
// f が起こすイベントをユーザー操作と同じ扱いにする。リスナーを1つ呼ぶたびにmicrotaskを流す。
G.__asUser = (f) => {
  let depth = 0;
  Porffor.c`${depth} = host_depth; host_depth = 0;`;
  try { return f(); } finally { Porffor.c`host_depth = (u32)${depth};`; }
};
if (host.nodeEnv) G.__node = true;
