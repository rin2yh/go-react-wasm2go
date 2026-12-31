#!/bin/sh
# dev/bench/build.sh [React checkout]   Build the benchmark pages. With a checkout, include React's own scripts/bench too
# Run dev/convert/setup.sh first. ci.yml shows how to clone React (conformance, without yarn install), and how to build dev/bin and install the browser (test-go)
# dev/bin/bench [name...]               Measure. The names, such as rows and rows-go, are in dev/e2e/cmd/bench/main.go. -go is written in Go, and the others in JSX
set -eu
[ $# -eq 0 ] || set -- "$(realpath "$1")"
cd "$(dirname "$0")/.."; D=bench/dist
node bench/build.mjs "$@"
convert/build.sh $D/main.js $D/bench.wasm
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o $D/go.wasm ./bench
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" $D/
