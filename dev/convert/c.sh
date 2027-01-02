#!/bin/sh
# c.sh js-directory output.wasm   Recompile only the files that changed. ARENA=30 limits JS memory to 1 GB (the default, 27, is 128 MB). ENTRY is the C appended to the bridge (the default is entry.c)
set -eu
H=$(cd "$(dirname "$0")" && pwd); JS=$(realpath "$1"); OUT=$(realpath -m "$2"); D=${OUT%.wasm}.c.d; N=$D.new
rm -rf "$N"; mkdir -p "$D"; OPT=${OPT:--O1}
"${NODE:-node}" --experimental-import-text --disable-warning=ExperimentalWarning --stack-size=7000 --max-old-space-size=12000 "$H/porf.mjs" "$JS/main.mjs" "$N/"
export H OPT ARENA="${ARENA:-27}" ENTRY="${ENTRY:-$H/entry.c}"
"$H/../bin/porffor" patch "$N" "$D"
rm -rf "$N"; cd "$D"
CC="${ZIG:-zig} cc -target wasm32-wasi -w -DPORF_IGNORE_UNHANDLED_REJECTIONS -mllvm -wasm-enable-sjlj -mexception-handling"
export CC
for f in *.c; do [ -e "$f.o" ] || echo "$f"; done | xargs -r -P 4 -n 1 sh -c '$CC $OPT -c -include "$H/wasi.h" -D_WASI_EMULATED_SIGNAL -D_WASI_EMULATED_MMAN -D_WASI_EMULATED_PROCESS_CLOCKS -D_WASI_EMULATED_GETPID "$0" -o "$0.o" || exit 255'
ls *.o > objects
$CC -mexec-model=reactor -s @objects "$H/longjmp.s" -o "$OUT" -Wl,-z,stack-size=33554432 -Wl,--gc-sections -lsetjmp -lwasi-emulated-signal -lwasi-emulated-mman -lwasi-emulated-process-clocks -lwasi-emulated-getpid
