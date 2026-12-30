#!/bin/sh
# dev/bench/build.sh [reactのチェックアウト]   ベンチマークのページを作る。渡すと、React本体のscripts/benchも入れる
set -eu
[ $# -eq 0 ] || set -- "$(realpath "$1")"
cd "$(dirname "$0")/.."; D=bench/dist
go -C convert/bundle build -o ../../bin/ . && bin/bundle bench "$@"
convert/build.sh $D/main.js $D/bench.wasm
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o $D/go.wasm ./bench
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" $D/
