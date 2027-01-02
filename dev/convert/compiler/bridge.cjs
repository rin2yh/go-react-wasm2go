Porffor.c`
static u32 host_top(void) { return 0; } // Only parts that begin with a function definition are placed at the top of the C file
typedef struct { u32 at, len, wide, failed; } host_result;
static jsval host_entry, host_too_deep_text, host_kept;
static host_result host_out;
static u16 *host_in;
static u32 host_in_cap;
`;
const G = [globalThis][0]; globalThis.__g = G;
const errorText = Error.prototype.toString;
Error.prototype.toString = errorText;
const discard = () => {};
G.console = { log: discard, warn: discard, error: discard };
G.process = { env: {}, versions: {}, emitWarning: discard };
const setTooDeepText = (s) => { Porffor.c`host_too_deep_text = ${s};`; };
const tooDeep = "Maximum call stack size exceeded";
setTooDeepText(tooDeep);
const take = (at, n) => {
  let s;
  Porffor.c`{
  const u32 n = (u32)porf_jv_val(${n}), p = porf_alloc(4 + n * 2, 67);
  *(u32*)(MEM + p) = n; memcpy(MEM + p + 4, host_in + (u32)porf_jv_val(${at}), n * 2);
  ${s} = (jsval){ (f64)p, 67 };
}`;
  return s;
};
const give = (s, failed) => { Porffor.c`{
  const u32 p = porf_jv_ptr(${s});
  host_out = (host_result){ (u32)(uintptr_t)(MEM + p + 4), *(u32*)(MEM + p), porf_jv_type(${s}) != 195, (u32)porf_jv_val(${failed}) };
  host_kept = ${s};
}`; };
const run = (a, b, c) => {
  try { give(String(G.__compile(take(0, a), take(a, b), take(a + b, c))), 0); }
  catch (e) { give(String(e), 1); }
};
const start = (f) => { Porffor.c`host_entry = ${f};`; };
start(run);
