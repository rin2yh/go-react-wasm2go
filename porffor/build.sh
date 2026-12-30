#!/bin/sh
# ./build.sh 入力.jsx 出力.wasm   JSX -> C -> wasm -> Go -> ブラウザ用のwasm。約2分
set -eu
IN=$(realpath "$1"); OUT=$(realpath -m "$2"); cd "$(dirname "$0")"; T=$PWD/tools
export NODE="${NODE:-$T/node_modules/.bin/node}" PORF_SRC="${PORF_SRC:-$T/porffor}" ZIG="${ZIG:-$T/venv/bin/python -m ziglang}" OPT="${OPT:--O2}"
N=o/$(basename "$1" .jsx); mkdir -p o
"$NODE" pack.mjs "$IN" "$N"
./c.sh "$N" "$N.wasm"
rm -rf go/engine
${WASM2GO:-../wasm2go-spa/bin/wasm2go} -pure -i "$N.wasm" -out-dir go/engine -pkg engine -import github.com/rin2yh/go-react-wasm2go/porffor/go/engine > "$N.log" 2>&1
cd go && GOGC=60 GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o "$OUT" ./cmd/app
