#!/bin/sh
# dev/bench/build.sh [React checkout]   Build the benchmark pages. With a checkout, include React's own scripts/bench too
set -eu
[ $# -eq 0 ] || set -- "$(realpath "$1")"
cd "$(dirname "$0")/.."; D=bench/dist
node bench/build.mjs "$@"
convert/build.sh $D/main.js $D/bench.wasm
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o $D/go.wasm ./bench
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" $D/
