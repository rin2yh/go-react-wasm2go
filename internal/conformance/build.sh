#!/bin/sh
# React本体のテストを、JS -> C -> wasm（-> Go -> ブラウザ用のwasm）にする。メモリは約12GB必要。先に internal/setup.sh と internal/conformance/pack.mjs を済ませておく
#   internal/conformance/build.sh              すべてを1つのwasmにする。Goにはしない。4コアで約3分
#   internal/conformance/build.sh go [組...]   4組に分けて、Goにする。1組に約20分
set -eu
cd "$(dirname "$0")/.."; T=$PWD/tools
export NODE="${NODE:-$T/node_modules/.bin/node}" PORF_SRC="${PORF_SRC:-$T/porffor}" ZIG="${ZIG:-$T/zig/zig}" ARENA=30 OPT="${OPT:--Os}"
DIST=$(realpath "${DIST:-conformance/dist}"); export DIST; P=$DIST/porffor; mkdir -p o "$P"
go build -o bin/ ./cmd/porffor
porffor/raw.sh "$P/host.js"
MODE=${1:-raw}; [ $# -eq 0 ] || shift
if [ "$MODE" = raw ]; then
  "$NODE" conformance/split.mjs o/all "${TESTS:-}"
  OPT=-O1 porffor/c.sh o/all o/all.wasm
  cp o/all.wasm "$P/all.raw.wasm"; cp o/all.txt "$P/"
  exit
fi
for i in ${*:-1 2 3 4}; do
  GROUP=$i/4 "$NODE" conformance/split.mjs "o/g$i" "${TESTS:-}"
  porffor/c.sh "o/g$i" "o/g$i.wasm"
  GOGC=40 GOFLAGS=-p=3 porffor/go.sh "o/g$i.wasm" "$P/g$i.go.wasm" cmd/conformance
  cp "o/g$i.txt" "$P/"
done
