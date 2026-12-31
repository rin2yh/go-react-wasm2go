#!/bin/sh
# dev/bench/build.sh [React checkout]   Build the benchmark pages. With a checkout, include React's own scripts/bench too
# Run dev/convert/setup.sh first. Then dev/bin/bench measures everything, and dev/bin/bench rows rows-go only these. The test-go job in .github/workflows/ci.yml shows how to build dev/bin and install the browser
# rows shows the whole list and window only the visible part. -go is written in Go, and the others in JSX
set -eu
[ $# -eq 0 ] || set -- "$(realpath "$1")"
cd "$(dirname "$0")/.."; D=bench/dist
node bench/build.mjs "$@"
convert/build.sh $D/main.js $D/bench.wasm
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o $D/go.wasm ./bench
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" $D/
