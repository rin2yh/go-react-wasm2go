#!/bin/sh
# c.sh JSのディレクトリ 出力.wasm   変わったファイルだけをコンパイルし直す。ARENA=30 なら、JSのメモリの上限が1GB（既定の27は128MB）
set -eu
H=$(cd "$(dirname "$0")" && pwd); JS=$(realpath "$1"); OUT=$(realpath -m "$2"); D=${OUT%.wasm}.c.d; N=$D.new
rm -rf "$N"; mkdir -p "$D"; OPT=${OPT:--O1}
"${NODE:-node}" --experimental-import-text --disable-warning=ExperimentalWarning --stack-size=7000 --max-old-space-size=12000 "$H/porf.mjs" "$JS/main.mjs" "$N/"
python3 - "$N" "$D" "$H/entry.c" "${ARENA:-27}" "$OPT" <<'P'
import pathlib, sys
new, old = map(pathlib.Path, sys.argv[1:3])
def sub(name, a, b):
    hit = [p for p in new.glob(name) if a in p.read_text(errors="surrogateescape")]
    assert hit, (name, a)
    for p in hit: p.write_text(p.read_text(errors="surrogateescape").replace(a, b), errors="surrogateescape")
sub("porf_runtime*.c", "void porf_gc_collect(int minor) {\n", "int host_gc_due, host_gc_open;\nvoid host_gc_mark(void);\nvoid host_gc_sweep(void);\nvoid porf_gc_collect(int minor) {\n  if (!host_gc_open) { host_gc_due = 1; return; }\n")
sub("porf_runtime*.c", "  porf_gc_mark_global_raw_roots();\n  porf_gc_drain_mark_queue();\n  porf_gc_process_weakmaps();\n  porf_gc_drain_mark_queue();\n",
    "  porf_gc_mark_global_raw_roots();\n  host_gc_mark();\n  porf_gc_process_weakmaps();\n  porf_gc_drain_mark_queue();\n  host_gc_sweep();\n")
sub("porf_runtime*.c", "      if ((mw[PORF_GC_B_MARK] & bit) != 0ull) {\n", "      if ((mw[PORF_GC_B_MARK] & bit) != 0ull) {\n        host_reach(body, type, 1);\n")
sub("porf_runtime*.c", "      mw[PORF_GC_B_MARK] |= bit;\n", "      mw[PORF_GC_B_MARK] |= bit;\n      host_reach(body, type, 0);\n")
sub("porf_runtime*.c", "  if (!porf_gc_mark_static(body, type)) return;\n", "  const int fresh = porf_gc_mark_static(body, type);\n  host_reach(body, type, !fresh);\n  if (!fresh) return;\n")
sub("porf_runtime*.c", "      porf_gc_mark_js_now(val.val, val.type);\n", "      host_reach_through(porf_unpack(key_bits), body, val);\n")
sub("porf_runtime*.c", "      porf_gc_mark_js_now((f64)(u32)underlying, 7);\n", "      host_reach_through(original, 0, porf_box((f64)(u32)underlying, 7));\n")
sub("porf_runtime*.c", "\nvoid porf_gc_mark_js_now(f64 value, i32 type) {\n", "\nvoid host_reach(u32 body, i32 type, int again);\nvoid host_reach_through(jsval key, u32 map, jsval v);\nvoid porf_gc_mark_js_now(f64 value, i32 type) {\n")
# 何も動いていないときにだけ集めるので、Cのスタックに生きた値はない。古い値を参照と見誤らないように、見ない
sub("porf_runtime*.c", "  if (_setjmp(regs) == 0) {\n    porf_gc_cons_scan_range(", "  if (0) {\n    porf_gc_cons_scan_range(")
sub("porf_runtime*.c", "  if (lo < hi) porf_gc_cons_scan_range(lo, hi);\n", "")
sub("porf_main*.c", "int main(int argc, char** argv) {", "int porf_guest_main(int argc, char** argv) {")
sub("porf*", "#define PORF_ARENA_RESERVE (1ull << 26)", f"#define PORF_ARENA_RESERVE (1ull << {sys.argv[4]})")
# 深すぎる再帰は、V8と同じくRangeErrorにする。Reactはこれを捕まえて続ける。関数の呼び出しとメモリの確保のときに調べる
guard = "extern uintptr_t host_stack_end;\nvoid host_too_deep(void);\n"
check = "  if ((uintptr_t)__builtin_frame_address(0) < host_stack_end) host_too_deep();\n"
for f in ("jsval porf_call_dynamic(jsval fn, jsval thisv, jsval newtv, i32 argc, jsbits* argv) {", "PORF_NOINLINE u32 porf_alloc_cls(u32 ci, u32 typeId) {"): sub("porf_*.c", "\n" + f, "\n" + guard + f + "\n" + check)
b = next(new.glob("*bridge.cjs*.c")); b.write_text(b.read_text() + pathlib.Path(sys.argv[3]).read_text())
same = lambda p, q: q.exists() and p.read_bytes() == q.read_bytes()
# すべてのファイルに効くものが変わったら、全部コンパイルし直す
(new / "flags.h").write_text("// " + sys.argv[5] + "\n" + pathlib.Path(sys.argv[3]).with_name("wasi.h").read_text())
fresh = all(same(new / f, old / f) for f in ("porf.h", "flags.h"))
for q in old.iterdir():
    if q.suffix == ".o" and (not fresh or not (new / q.stem).exists()) or q.suffix == ".c" and not (new / q.name).exists(): q.unlink()
for p in new.iterdir():
    q = old / p.name
    if not same(p, q): p.replace(q); (old / (p.name + ".o")).unlink(missing_ok=True)
P
rm -rf "$N"; cd "$D"
CC="${ZIG:-python3 -m ziglang} cc -target wasm32-wasi -w -DPORF_IGNORE_UNHANDLED_REJECTIONS -mllvm -wasm-enable-sjlj -mexception-handling"
export CC H OPT
for f in *.c; do [ -e "$f.o" ] || echo "$f"; done | xargs -r -P 4 -n 1 sh -c '$CC $OPT -c -include "$H/wasi.h" -D_WASI_EMULATED_SIGNAL -D_WASI_EMULATED_MMAN -D_WASI_EMULATED_PROCESS_CLOCKS -D_WASI_EMULATED_GETPID "$0" -o "$0.o" || exit 255'
ls *.o > objects
$CC -mexec-model=reactor -s @objects "$H/longjmp.s" -o "$OUT" -Wl,-z,stack-size=16777216 -Wl,--gc-sections -lsetjmp -lwasi-emulated-signal -lwasi-emulated-mman -lwasi-emulated-process-clocks -lwasi-emulated-getpid
