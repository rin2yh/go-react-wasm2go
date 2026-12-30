// Porfforで変換するJSと、外のブラウザやGoとの橋渡し。
Porffor.c`
static u32 host_top(void) { return 0; } // 関数の定義で始まるものだけが、Cの先頭に置かれる
#define HOST_MAX 32
typedef struct { u32 tag, len; f64 v; } host_slot;
enum { H_UNDEF, H_NULL, H_BOOL, H_NUM, H_LATIN1, H_UTF16, H_OBJ, H_FN, H_GUEST, H_THROW, H_ARRAY, H_BIGINT };
enum { GO_ARRAY = 12, GO_OBJECT, GO_ELEMENT, GO_HELD, GO_BOX, GO_FUNC, GO_ERROR }; // Goとの間だけで使う種類。go/react/value.goと揃える
extern void host_op(u32 op, u32 n) __attribute__((import_module("host"), import_name("op")));
static host_slot host_buf[HOST_MAX];
static jsval host_dispatch, host_too_deep_text, host_keep;
static u32 host_depth;
__attribute__((export_name("buf"))) void *guest_buf(void) { return host_buf; }
__attribute__((export_name("alloc"))) void *guest_alloc(u32 n) { return malloc(n); }
// 番号の表。GCの対象にならない場所に置き、何を残すかはentry.cが決める
enum { HOST_PIN = 1, HOST_COPY = 2, HOST_SENT = 4 }; // PINは、JSの中にだけある情報（_で始まるプロパティ）を持つもの
static jsbits *host_made, *host_guest; // ブラウザの値の番号 -> JSの値、ブラウザに渡した関数の番号 -> 関数
static u8 *host_flag;
static i32 host_proxy_type = -1;
static u32 *host_owned, *host_free, host_own[2], host_ids, host_guests, host_frees, host_guest_cap, host_swept, host_deep;
static i32 *host_owner, host_this = -1; // ownerは、その関数をリスナーにしているただ1つの要素。ほかでも使うなら-1
static void host_room(u32 id) {
  if (id < host_ids) return;
  const u32 n = id * 2 + 1024;
  host_made = realloc(host_made, n * 8); host_flag = realloc(host_flag, n); host_owned = realloc(host_owned, n * 4);
  memset(host_made + host_ids, 0, (n - host_ids) * 8); memset(host_flag + host_ids, 0, n - host_ids); memset(host_owned + host_ids, 0, (n - host_ids) * 4);
  host_ids = n;
}
static void host_put(u32 id, jsval v, u8 flag) { host_room(id); host_made[id] = porf_pack(v); host_flag[id] = flag; }
static void host_forget(u32 id) {
  host_made[id] = 0; host_flag[id] = 0;
  if (host_owned[id]) { for (u32 g = 0; g < host_guests; g++) if (host_owner[g] == (i32)id) host_owner[g] = -1; host_owned[id] = 0; }
}
static u32 host_add(jsval f) {
  u32 g;
  if (host_frees) g = host_free[--host_frees];
  else {
    if (host_guests == host_guest_cap) { host_guest_cap = host_guest_cap * 2 + 256; host_guest = realloc(host_guest, host_guest_cap * 8); host_owner = realloc(host_owner, host_guest_cap * 4); host_free = realloc(host_free, host_guest_cap * 4); }
    g = host_guests++;
  }
  host_guest[g] = porf_pack(f); host_owner[g] = host_this;
  if (host_this > 0) { host_room(host_this); host_owned[host_this]++; }
  return g;
}
// Goのコンポーネントとの受け渡し（go/react）。値を前から順に並べ、配列やオブジェクトは、数のあとに中身を続ける
static host_slot *go_in, *go_out; // Goから、Goへ
static char* go_text; // go_inの文字列の置き場所
static u32 go_in_cap, go_out_cap, go_at, go_len;
static jsbits *go_box, *go_held; // Goの値を見せた箱や関数（GCで消えたら知らせる）、Goが持っているJSの値（Goが手放すまで残す）
static u32 go_boxes, go_helds, go_held_frees, *go_held_free;
static host_slot* go_push(u32 tag, u32 len, f64 v) {
  if (go_len == go_out_cap) { go_out_cap = go_out_cap * 2 + 64; go_out = realloc(go_out, go_out_cap * sizeof *go_out); }
  go_out[go_len] = (host_slot){ tag, len, v };
  return go_out + go_len++;
}
static void go_hold(jsval v) {
  u32 i;
  if (go_held_frees) i = go_held_free[--go_held_frees];
  else {
    if (!(go_helds & (go_helds - 1)) || !go_helds) { const u32 n = go_helds ? go_helds * 2 : 1; go_held = realloc(go_held, n * 8); go_held_free = realloc(go_held_free, n * 4); }
    i = go_helds++;
  }
  go_held[i] = porf_pack(v); go_push(GO_HELD, 0, i);
}
static void go_show(u32 i, jsval v) {
  if (i >= go_boxes) { const u32 n = i * 2 + 64; go_box = realloc(go_box, n * 8); memset(go_box + go_boxes, 0, (n - go_boxes) * 8); go_boxes = n; }
  go_box[i] = porf_pack(v);
}
static void host_use(u32 g) { if (host_owner[g] != host_this && host_owner[g] > 0) { host_owned[host_owner[g]]--; host_owner[g] = -1; } }
`;
const G = [globalThis][0]; globalThis.__g = G;
const GET = 1, SET = 2, HAS = 3, DELETE = 4, CALL = 5, NEW = 6, OBJECT = 8, ARRAY = 9, INSTANCE = 10, ERROR = 11, FREE = 16, GO = 18;
// テストがWeakMap.prototype.setを差し替えても、橋渡しの中の表には影響させない
const mapSet = WeakMap.prototype.set, mapGet = WeakMap.prototype.get, mapHas = WeakMap.prototype.has;
const table = () => { const m = new WeakMap(); m.set = mapSet; m.get = mapGet; m.has = mapHas; return m; };
const ids = table(), guestIds = table(), wrapped = table();
let errors = table(); // ブラウザに渡したエラー -> 番号。GCのたびに忘れる
Porffor.c`host_own[0] = (u32)porf_jv_val(${ids}); host_own[1] = (u32)porf_jv_val(${wrapped});`;
const made = (id) => { let v; Porffor.c`{ const u32 i = (u32)porf_jv_val(${id}); if (i < host_ids && host_made[i]) ${v} = porf_unpack(host_made[i]); }`; return v; };
const keep = (id, v, flag) => { Porffor.c`host_put((u32)porf_jv_val(${id}), ${v}, (u8)porf_jv_val(${flag}));`; };
const COPY = 2;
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
      if (g === undefined || guest(g) !== v) { Porffor.c`${g} = porf_box_num(host_add(${v}));`; guestIds.set(v, g); }
      else { Porffor.c`host_use((u32)porf_jv_val(${g}));`; }
      putNumber(i, 8, g);
    }
  }
};
const guest = (g) => { let v; Porffor.c`{ const u32 i = (u32)porf_jv_val(${g}); if (i < host_guests && host_guest[i]) ${v} = porf_unpack(host_guest[i]); }`; return v; };
// 関数とエラーは同じものを、そのほかのオブジェクトは写しを渡す。戻ってきたら元のオブジェクトにする。
class Copy { constructor(id) { this.id = id; } }
let copying = null;
const copy = (v) => {
  if (v instanceof Error) {
    const sent = errors.get(v);
    if (sent !== undefined) return sent;
    const name = String(v.name), message = String(v.message), stack = String(v.stack);
    putString(0, name); putString(1, message); putString(2, stack); op(ERROR, 3);
    const id = number(); keep(id, v, COPY); errors.set(v, id);
    return id;
  }
  const outer = copying; copying ??= table();
  try {
    const seen = copying.get(v);
    if (seen !== undefined) return seen;
    op(Array.isArray(v) ? ARRAY : OBJECT, 0);
    const id = number(); keep(id, v, COPY); copying.set(v, id);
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
  if (tag === 8) return guest(n);
  if (tag === 9) throw value(n, false);
  if (tag === 10) { // 配列は写しを受け取る
    const mine = made(n);
    if (mine !== undefined) return mine;
    const a = [], l = get(n, "length");
    for (let j = 0; j < l; j++) a.push(get(n, String(j)));
    release(n);
    return a;
  }
  return value(n, tag === 7);
};
const value = (id, isFunction) => (id === 0 ? G : made(id) ?? wrap(id, isFunction));
const release = (id) => { putNumber(0, 6, id); op(FREE, 1); }; // JSの中に残さない番号

const shared = { _p: true, _reactRetry: true, __reactViewTransition: true };
const W = Symbol("window");
const isWindow = (t) => {
  let w = t[W];
  if (w === undefined) { w = t[H] !== 0 && String(tagOf(wrap(t[H], false))).startsWith("[object Window"); t[W] = w; }
  return w;
};
const pin = (t) => { const id = t[H]; Porffor.c`host_flag[(u32)porf_jv_val(${id})] |= HOST_PIN;`; };
const unpin = (t) => { const id = t[H]; if (!Object.keys(t).some((k) => k[0] === "_")) { Porffor.c`host_flag[(u32)porf_jv_val(${id})] &= ~HOST_PIN;`; } };
const local = (t, k) => typeof k === "string" && k[0] === "_" && shared[k] !== true && (typeof t === "function" || !isWindow(t));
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
    if (typeof k === "symbol" || local(t, k)) { if (r === G) define(G, k, v); else { t[k] = v; if (typeof k === "string") pin(t); } return true; }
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
  deleteProperty(t, k) { if (typeof k === "symbol") delete t[k]; else if (local(t, k)) { delete t[k]; unpin(t); } else { putNumber(0, 6, t[H]); putString(1, k); op(DELETE, 2); take(0); } return true; },
  apply(t, self, args) { return call(CALL, t[H], self, args); },
  construct(t, args) { return call(NEW, t[H], undefined, args); },
  getPrototypeOf(t) { return hostProto(wrap(t[H], typeof t === "function")); },
  ownKeys(t) { return [...hostKeys(wrap(t[H], typeof t === "function")), ...Object.keys(t).filter((k) => k[0] === "_")]; },
  getOwnPropertyDescriptor(t, k) {
    if (typeof k === "symbol" || local(t, k)) return k === H || k === W ? undefined : Object.getOwnPropertyDescriptor(t, k);
    const d = hostDescribe(wrap(t[H], typeof t === "function"), k);
    if (!d) return undefined;
    const r = { configurable: d[0], enumerable: d[1] };
    if (d[2]) { r.get = callable(d[3]); r.set = callable(d[4]); } else { r.value = d[3]; r.writable = d[4]; }
    return r;
  },
  defineProperty(t, k, d) {
    if (typeof k === "symbol" || local(t, k)) { Object.defineProperty(t, k, d); if (typeof k === "string") pin(t); return true; }
    const c = {};
    for (const n of ["configurable", "enumerable", "writable", "value", "get", "set"]) if (n in d) c[n] = d[n];
    hostDefine(wrap(t[H], typeof t === "function"), k, c);
    return true;
  },
};
// Porfforは、getterやSymbol.iteratorにProxyを受け付けない。普通の関数で包む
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
    keep(list, a, COPY); // 番号は、次のGCのあとに手放す
    for (let i = 0; i < a.length; i++) { putNumber(0, 6, list); putString(1, String(i)); place(2, a[i]); op(SET, 3); take(0); }
    putNumber(0, 6, ids.get(hostSpread)); put(1, undefined); putNumber(2, 6, f); place(3, self); putNumber(4, 6, list); put(5, code === NEW); op(CALL, 6);
    return take(0);
  }
  putNumber(0, 6, f); place(1, self);
  const listening = f === listen || f === unlisten; // リスナーは、付けた要素と一緒に手放せる
  if (listening) { Porffor.c`host_this = host_buf[1].tag == H_OBJ && host_buf[1].v ? (i32)host_buf[1].v : -1;`; }
  for (let i = 0; i < a.length; i++) place(i + 2, a[i]);
  if (listening) { Porffor.c`host_this = -1;`; }
  op(code, a.length + 2);
  return take(0);
};
const wrap = (id, isFunction) => {
  let p = made(id);
  if (p !== undefined) return p;
  const t = isFunction ? function () {} : {};
  t[H] = id;
  p = new Proxy(t, handler);
  keep(id, p, 0); ids.set(p, id);
  return p;
};

// --- Goのコンポーネントとの受け渡し ---
class Box { constructor(n) { this.n = n; } } // Goの値。JSからは中身が見えない
const give = (v) => {
  const t = typeof v;
  if (t === "string") { Porffor.c`{ const u32 p = porf_jv_ptr(${v}); go_push(porf_jv_type(${v}) == 195 ? H_LATIN1 : H_UTF16, *(u32*)(MEM + p), (f64)(uintptr_t)(MEM + p + 4)); }`; return; }
  if (t === "number") { Porffor.c`go_push(H_NUM, 0, porf_jv_val(${v}));`; return; }
  if (t === "boolean") { const n = v ? 1 : 0; Porffor.c`go_push(H_BOOL, 0, porf_jv_val(${n}));`; return; }
  if (v === undefined) { Porffor.c`go_push(H_UNDEF, 0, 0);`; return; }
  if (v === null) { Porffor.c`go_push(H_NULL, 0, 0);`; return; }
  let host = false;
  Porffor.c`${host} = porf_box((f64)(porf_jv_type(${v}) == host_proxy_type), 2);`;
  if (t === "object" && !host) {
    if (Array.isArray(v)) { const n = v.length; Porffor.c`go_push(GO_ARRAY, 0, porf_jv_val(${n}));`; for (let i = 0; i < n; i++) give(v[i]); return; }
    if (v instanceof Box) { const n = v.n; Porffor.c`go_push(GO_BOX, 0, porf_jv_val(${n}));`; return; }
  }
  Porffor.c`go_hold(${v});`;
};
const next = () => {
  let tag = 0, n = 0, s;
  Porffor.c`{
  const host_slot h = go_in[go_at++];
  ${tag} = h.tag; ${n} = h.v;
  if (h.tag == H_LATIN1) ${s} = porf_bstr_of(go_text + (u32)h.v, h.len);
  if (h.tag == H_UTF16) { const u32 p = porf_alloc(4 + h.len * 2, 67); *(u32*)(MEM + p) = h.len; memcpy(MEM + p + 4, go_text + (u32)h.v, h.len * 2); ${s} = (jsval){ (f64)p, 67 }; }
  if (h.tag == GO_HELD) ${s} = porf_unpack(go_held[(u32)h.v]);
  if ((h.tag == GO_BOX || h.tag == GO_FUNC) && (u32)h.v < go_boxes && go_box[(u32)h.v]) ${s} = porf_unpack(go_box[(u32)h.v]);
}`;
  if (tag === 3) return n;
  if (tag === 4 || tag === 5 || tag === 15) return s;
  if (tag === 16 || tag === 17) {
    if (s === undefined) { s = tag === 16 ? new Box(n) : bind(n); Porffor.c`go_show((u32)${n}, ${s});`; }
    return s;
  }
  if (tag === 14) { const key = next(), type = next(); return G.__element(type, next(), key); }
  if (tag === 13) { const o = {}; for (let i = 0; i < n; i++) { const k = next(); o[k] = next(); } return o; }
  if (tag === 12) { const a = []; for (let i = 0; i < n; i++) a.push(next()); return a; }
  if (tag === 2) return n !== 0;
  if (tag === 1) return null;
  if (tag === 18) { const e = new Error(next()); e.go = next(); return e; }
  return undefined;
};
const bind = (n) => (...a) => goCall(n, a);
const goCall = (n, a) => {
  Porffor.c`go_len = 0;`;
  give(a);
  putNumber(0, 3, n); op(GO, 1);
  Porffor.c`go_at = 0;`;
  const thrown = next(), r = next();
  if (thrown) throw r;
  return r;
};
// Goが、runtime.jsの関数を呼ぶ。並びは、関数の番号、引数の配列
const called = () => {
  let r, thrown = false;
  Porffor.c`go_at = 0;`;
  const f = next(), a = next();
  try { r = G.__table[f](...a); } catch (e) { r = e; thrown = true; }
  Porffor.c`go_len = 0;`;
  give(thrown); give(r);
};

// 外から関数を呼ぶ入口。slotには this と引数が並び、結果は0番に返す。
const dispatch = (g, n) => {
  if (g === -2) { called(); return; }
  if (g === -1) { G.__start(); put(0, undefined); return; }
  let swept = 0;
  Porffor.c`${swept} = host_swept; host_swept = 0;`;
  if (swept) errors = table();
  const a = [];
  for (let i = 0; i < n; i++) a.push(take(i));
  let r;
  try { r = ready(Reflect.apply(guest(g), a[0], a.slice(1))); }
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
Porffor.c`host_proxy_type = porf_jv_type(${host});`;
let listen = -1, unlisten = -1;
const js = (...a) => new host.Function(...a);
// thisが付かないように、1つずつ変数に置く
const hostSymbol = js("o", "n", "return o[Symbol[n]]");
const hostProto = js("o", "return Object.getPrototypeOf(o)");
const hostKeys = js("o", "return Object.getOwnPropertyNames(o)");
const hostDescribe = js("o", "k", "const d = Object.getOwnPropertyDescriptor(o, k); return d && ('value' in d ? [d.configurable, d.enumerable, false, d.value, d.writable] : [d.configurable, d.enumerable, true, d.get, d.set])");
const hostDefine = js("o", "k", "d", "Object.defineProperty(o, k, d)");
const hostSpread = js("f", "self", "a", "make", "return make ? new f(...a) : f.apply(self, a)");
const tagOf = js("o", "return Object.prototype.toString.call(o)");
keep(ids.get(host.Object.prototype), Object.prototype, COPY);
listen = ids.get(host.EventTarget.prototype.addEventListener); unlisten = ids.get(host.EventTarget.prototype.removeEventListener);
const listeners = [host.EventTarget.prototype.addEventListener, host.EventTarget.prototype.removeEventListener]; // 番号が変わらないように持っておく
Porffor.c`host_keep = ${listeners};`;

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
