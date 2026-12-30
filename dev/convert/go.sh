#!/bin/sh
# go.sh input.wasm output.wasm package   wasm -> Go -> wasm for the browser. Leaves internal/engine alone and has the generated Go read in its place
set -eu
IN=$(realpath "$1"); OUT=$(realpath -m "$2"); cd "$(dirname "$0")/.."; D=${IN%.wasm}.go; rm -rf "$D"; export GOGC=${GOGC:-60}
bin/wasm2go -pure -i "$IN" -out-dir "$D" -pkg engine -import github.com/rin2yh/go-react-wasm2go/internal/engine > "$D.log" 2>&1 || { cat "$D.log"; exit 1; }
bin/porffor overlay "$D" "$(realpath ../internal/engine)" > "$D.json"
GOOS=js GOARCH=wasm go build -overlay "$D.json" -trimpath -ldflags='-s -w' -o "$OUT" "./$3"
