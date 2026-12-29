#!/bin/sh
# ./build.sh 入力.jsx 出力.wasm   React -> C -> wasm -> Go -> ブラウザ用のwasm。約4分
set -eu
IN=$(realpath "$1"); OUT=$(realpath -m "$2"); cd "$(dirname "$0")"
export PORF="${PORF:-$PWD/tools/node_modules/.bin/porf}" ZIG="${ZIG:-$PWD/tools/venv/bin/python -m ziglang}"
mkdir -p o
./c.sh "$IN" o/react.wasm
rm -rf go/engine
${WASM2GO:-../wasm2go-spa/bin/wasm2go} -pure -i o/react.wasm -out-dir go/engine -pkg engine -import github.com/rin2yh/react-go/porffor/go/engine > o/wasm2go.log 2>&1
cd go && GOGC=60 GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o "$OUT" ./cmd/app
