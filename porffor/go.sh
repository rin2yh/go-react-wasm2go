#!/bin/sh
# porffor/go.sh 入力.wasm 出力.wasm パッケージ   wasm -> Go -> ブラウザ用のwasm。internal/engineには触れず、作ったGoを代わりに読ませる
set -eu
IN=$(realpath "$1"); OUT=$(realpath -m "$2"); cd "$(dirname "$0")/.."; D=${IN%.wasm}.go; rm -rf "$D"; export GOGC=${GOGC:-60}
bin/wasm2go -pure -i "$IN" -out-dir "$D" -pkg engine -import github.com/rin2yh/go-react-wasm2go/internal/engine > "$D.log" 2>&1 || { cat "$D.log"; exit 1; }
bin/porffor overlay "$D" "$PWD/internal/engine" > "$D.json"
GOOS=js GOARCH=wasm go build -overlay "$D.json" -trimpath -ldflags='-s -w' -o "$OUT" "./internal/$3"
