// Porfforで変換するJSと、外（Go）との橋渡し。esbuildの--injectで、見つからない変数の代わりに読み込まれる。
//
// ブラウザのオブジェクトは番号で受け取り、Proxyで見せる。読み書きと呼び出しは、すべて外に頼む。
// 名前が _ で始まるプロパティは中に置く（Reactが要素に付ける目印）。
Porffor.c`
static u32 host_top(void) { return 0; } // 関数の定義で始まるものだけが、Cの先頭に置かれる
#define HOST_MAX 32
typedef struct { u32 tag, len; f64 v; } host_slot; // vは数、番号、または文字列の場所
enum { H_UNDEF, H_NULL, H_BOOL, H_NUM, H_LATIN1, H_UTF16, H_OBJ, H_FN, H_GUEST, H_THROW };
extern void host_op(u32 op, u32 n) __attribute__((import_module("host"), import_name("op")));
static host_slot host_buf[HOST_MAX];
static jsval host_dispatch;
static u32 host_depth;
__attribute__((export_name("buf"))) void *guest_buf(void) { return host_buf; }
__attribute__((export_name("alloc"))) void *guest_alloc(u32 n) { return malloc(n); }
`;

const GET = 1, SET = 2, HAS = 3, DELETE = 4, CALL = 5, NEW = 6, PROTO = 7, OBJECT = 8, ARRAY = 9, INSTANCE = 10, ERROR = 11, KEYS = 12;
const made = new Map(), ids = new Map(), guests = [], guestIds = new Map();

const putString = (i, v) => { Porffor.c`{
  const u32 p = porf_jv_ptr(${v});
  host_buf[(u32)porf_jv_val(${i})] = (host_slot){ porf_jv_type(${v}) == 195 ? H_LATIN1 : H_UTF16, *(u32*)(MEM + p), (f64)(uintptr_t)(MEM + p + 4) };
}`; };
const putNumber = (i, tag, v) => { Porffor.c`host_buf[(u32)porf_jv_val(${i})] = (host_slot){ (u32)porf_jv_val(${tag}), 0, porf_jv_val(${v}) };`; };
const op = (code, n) => { Porffor.c`host_op((u32)porf_jv_val(${code}), (u32)porf_jv_val(${n}));`; };

const put = (i, v) => {
  const t = typeof v;
  if (t === "string") putString(i, v);
  else if (t === "number") putNumber(i, 3, v);
  else if (t === "boolean") putNumber(i, 2, v ? 1 : 0);
  else if (v === undefined || t === "symbol" || t === "bigint") putNumber(i, 0, 0);
  else if (v === null) putNumber(i, 1, 0);
  else {
    const id = ids.get(v);
    if (id !== undefined) putNumber(i, 6, id);
    else if (t === "function") {
      let g = guestIds.get(v);
      if (g === undefined) { g = guests.length; guests.push(v); guestIds.set(v, g); }
      putNumber(i, 8, g);
    } else putNumber(i, 6, copy(v));
  }
};
// 中のオブジェクトは写しを渡す。引数を並べる前に作る（host_bufは1つだけ）。
const copy = (v) => {
  if (v instanceof Error) { putString(0, String(v.name)); putString(1, String(v.message)); putString(2, String(v.stack)); op(ERROR, 3); return number(); }
  op(Array.isArray(v) ? ARRAY : OBJECT, 0);
  const id = number();
  for (const k of Object.keys(v)) set(id, k, v[k]);
  return id;
};
const ready = (v) => (v !== null && typeof v === "object" && !ids.has(v) ? wrap(copy(v), false) : v);
const number = () => { let n = 0; Porffor.c`${n} = host_buf[0].v;`; return n; };
const set = (id, k, v) => { v = ready(v); putNumber(0, 6, id); putString(1, k); put(2, v); op(SET, 3); take(0); };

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
  if (tag === 9) { putNumber(0, 6, n); putString(1, "message"); op(GET, 2); throw new Error(String(take(0))); }
  return wrap(n, tag === 7);
};

const local = (k) => k[0] === "_";
const known = new Map(); // メソッドはプロトタイプごとではなく、値の番号で同じものになる
const handler = {
  get(t, k) {
    if (typeof k === "symbol") return k === Symbol.hasInstance ? (v) => { if (!ids.has(v)) return false; putNumber(0, 6, ids.get(v)); putNumber(1, 6, t.host); op(INSTANCE, 2); return take(0); } : undefined;
    if (local(k)) return t[k];
    if (k === "hasOwnProperty") return (n) => false;
    putNumber(0, 6, t.host); putString(1, k); op(GET, 2);
    return take(0);
  },
  set(t, k, v) { if (typeof k === "symbol" || local(k)) t[k] = v; else set(t.host, k, v); return true; },
  has(t, k) { if (typeof k === "symbol" || local(k)) return k in t; putNumber(0, 6, t.host); putString(1, k); op(HAS, 2); return take(0); },
  deleteProperty(t, k) { if (typeof k === "symbol" || local(k)) delete t[k]; else { putNumber(0, 6, t.host); putString(1, k); op(DELETE, 2); take(0); } return true; },
  apply(t, self, args) { return call(CALL, t.host, self, args); },
  construct(t, args) { return call(NEW, t.host, undefined, args); },
};
const call = (code, f, self, args) => {
  const a = args.map(ready);
  putNumber(0, 6, f); put(1, self);
  for (let i = 0; i < a.length; i++) put(i + 2, a[i]);
  op(code, a.length + 2);
  return take(0);
};
const wrap = (id, isFunction) => {
  let p = made.get(id);
  if (p !== undefined) return p;
  const t = isFunction ? function () {} : {};
  t.host = id;
  p = new Proxy(t, handler);
  made.set(id, p); ids.set(p, id);
  return p;
};

// 外から関数を呼ぶ入口。slotには this と引数が並び、結果は0番に返す。
const dispatch = (g, n) => {
  const a = [];
  for (let i = 0; i < n; i++) a.push(take(i));
  let r;
  try { r = guests[g].apply(a[0], a.slice(1)); }
  catch (e) { reportError(e); }
  put(0, ready(r));
};
const start = (f) => { Porffor.c`host_dispatch = ${f};`; };
start(dispatch);

export const window = wrap(0, false);
export const document = window.document, navigator = window.navigator, performance = window.performance;
export const setTimeout = window.setTimeout, clearTimeout = window.clearTimeout;
export const setInterval = window.setInterval, clearInterval = window.clearInterval;
export const MessageChannel = window.MessageChannel, console = window.console;
export const reportError = (e) => { window.reportError(e); };
export const setImmediate = undefined, navigation = undefined;
export const FormData = window.FormData, AbortController = window.AbortController, AbortSignal = window.AbortSignal, URL = window.URL;
export const queueMicrotask = (f) => { Promise.resolve().then(f); };
