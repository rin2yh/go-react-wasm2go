#!/bin/sh
# c.sh 入力.jsx 出力.wasm   JS -> 1つのJS -> C -> wasm
set -eu
H=$(cd "$(dirname "$0")" && pwd); IN=$(realpath "$1"); OUT=$(realpath -m "$2"); T=${OUT%.wasm}
NODE_PATH=$H/../wasm2go-spa/node_modules "$H/../wasm2go-spa/node_modules/.bin/esbuild" "$IN" --bundle --format=esm --platform=browser --jsx=automatic --charset=utf8 \
  --define:process.env.NODE_ENV='"production"' --define:process=undefined --inject:"$H/host.js" --outfile="$T.js" --log-level=warning
# "resize" という文字列があると、PorfforはNodeの端末の処理を取り込む
sed -i 's/\([" ]\)resize\([" ]\)/\1resi\\u007ae\2/g' "$T.js"
${PORF:-porf} c --module "$T.js" -o "$T.c" --quiet
# GCは、外から入る直前にだけ動かす
python3 - "$T.c" "$H/entry.c" <<'P'
import sys
s = open(sys.argv[1]).read()
def sub(a, b):
    global s
    assert s.count(a) == 1, (s.count(a), a)
    s = s.replace(a, b)
sub("static void porf_gc_collect(int minor) {\n", "int host_gc_due, host_gc_open;\nstatic void porf_gc_collect(int minor) {\n  if (!host_gc_open) { host_gc_due = 1; return; }\n")
sub("int main(int argc, char** argv) {", "static int porf_guest_main(int argc, char** argv) {")
sub("#define PORF_ARENA_RESERVE (1ull << 26)", "#define PORF_ARENA_RESERVE (1ull << 27)")
open(sys.argv[1], "w").write(s + open(sys.argv[2]).read())
P
${ZIG:-python3 -m ziglang} cc -target wasm32-wasi -mexec-model=reactor ${OPT:--O2} ${STRIP--s} -w -include "$H/wasi.h" -mllvm -wasm-enable-sjlj -mexception-handling \
  -D_WASI_EMULATED_SIGNAL -D_WASI_EMULATED_MMAN -D_WASI_EMULATED_PROCESS_CLOCKS -D_WASI_EMULATED_GETPID \
  "$T.c" "$H/longjmp.s" -o "$OUT" -Wl,-z,stack-size=4194304 -lsetjmp -lwasi-emulated-signal -lwasi-emulated-mman -lwasi-emulated-process-clocks -lwasi-emulated-getpid
