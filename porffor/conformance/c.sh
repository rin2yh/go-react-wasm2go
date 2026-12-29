#!/bin/sh
# c.sh JSのディレクトリ 出力.wasm   変わったファイルだけをコンパイルし直す
set -eu
H=$(cd "$(dirname "$0")" && pwd); JS=$(realpath "$1"); OUT=$(realpath -m "$2"); D=${OUT%.wasm}.c.d; N=$D.new
rm -rf "$N"; mkdir -p "$D"
"${NODE:-node}" --experimental-import-text --disable-warning=ExperimentalWarning --stack-size=7000 --max-old-space-size=12000 "$H/porf.mjs" "$JS/main.mjs" "$N/"
python3 - "$N" "$D" "$H/entry.c" <<'P'
import pathlib, sys
new, old = map(pathlib.Path, sys.argv[1:3])
def sub(name, a, b):
    hit = [p for p in new.glob(name) if a in p.read_text(errors="surrogateescape")]
    assert hit, (name, a)
    for p in hit: p.write_text(p.read_text(errors="surrogateescape").replace(a, b), errors="surrogateescape")
sub("porf_runtime*.c", "void porf_gc_collect(int minor) {\n", "int host_gc_due, host_gc_open;\nvoid porf_gc_collect(int minor) {\n  if (!host_gc_open) { host_gc_due = 1; return; }\n")
sub("porf_main*.c", "int main(int argc, char** argv) {", "int porf_guest_main(int argc, char** argv) {")
sub("porf*", "#define PORF_ARENA_RESERVE (1ull << 26)", "#define PORF_ARENA_RESERVE (1ull << 30)")
# 深すぎる再帰は、V8と同じくRangeErrorにする。Reactはこれを捕まえて続ける。関数の呼び出しとメモリの確保のときに調べる
guard = "extern uintptr_t host_stack_end;\nvoid host_too_deep(void);\n"
check = "  if ((uintptr_t)__builtin_frame_address(0) < host_stack_end) host_too_deep();\n"
for f in ("jsval porf_call_dynamic(jsval fn, jsval thisv, jsval newtv, i32 argc, jsbits* argv) {", "PORF_NOINLINE u32 porf_alloc_cls(u32 ci, u32 typeId) {"): sub("porf_*.c", "\n" + f, "\n" + guard + f + "\n" + check)
b = next(new.glob("*bridge.cjs*.c")); b.write_text(b.read_text() + pathlib.Path(sys.argv[3]).read_text())
same = lambda p, q: q.exists() and p.read_bytes() == q.read_bytes()
fresh = same(new / "porf.h", old / "porf.h")
for q in old.iterdir():
    if q.suffix == ".o" and (not fresh or not (new / q.stem).exists()) or q.suffix == ".c" and not (new / q.name).exists(): q.unlink()
for p in new.iterdir():
    q = old / p.name
    if not same(p, q): p.replace(q); (old / (p.name + ".o")).unlink(missing_ok=True)
P
rm -rf "$N"; cd "$D"
CC="${ZIG:-python3 -m ziglang} cc -target wasm32-wasi -w -DPORF_IGNORE_UNHANDLED_REJECTIONS -mllvm -wasm-enable-sjlj -mexception-handling"
export CC H; OPT=${OPT:--O1}; export OPT
for f in *.c; do [ -e "$f.o" ] || echo "$f"; done | xargs -r -P 4 -n 1 sh -c '$CC $OPT -c -include "$H/../wasi.h" -D_WASI_EMULATED_SIGNAL -D_WASI_EMULATED_MMAN -D_WASI_EMULATED_PROCESS_CLOCKS -D_WASI_EMULATED_GETPID "$0" -o "$0.o" || exit 255'
ls *.o > objects
$CC -mexec-model=reactor -s @objects "$H/../longjmp.s" -o "$OUT" -Wl,-z,stack-size=16777216 -Wl,--gc-sections -lsetjmp -lwasi-emulated-signal -lwasi-emulated-mman -lwasi-emulated-process-clocks -lwasi-emulated-getpid
