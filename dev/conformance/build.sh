#!/bin/sh
# React本体のテストを、JS -> C -> wasm（-> Go -> ブラウザ用のwasm）にする。メモリは約12GB必要。先に dev/convert/setup.sh と dev/conformance/pack.mjs を済ませておく
#   dev/conformance/build.sh              すべてを1つのwasmにする。Goにはしない。4コアで約3分
#   dev/conformance/build.sh go [組...]   4組に分けて、Goにする。1組に約20分
set -eu
cd "$(dirname "$0")/.."; T=$PWD/convert/tools; O=convert/o
export NODE="${NODE:-$T/node_modules/.bin/node}" PORF_SRC="${PORF_SRC:-$T/porffor}" ZIG="${ZIG:-$T/zig/zig}" ARENA=30 OPT="${OPT:--Os}"
DIST=$(realpath "${DIST:-conformance/dist}"); export DIST; P=$DIST/porffor; mkdir -p $O "$P"
go build -o bin/ ./convert/porffor; go -C convert/bundle build -o ../../bin/ .
convert/raw.sh "$P/host.js"
MODE=${1:-raw}; [ $# -eq 0 ] || shift
if [ "$MODE" = raw ]; then
  bin/bundle split $O/all "${TESTS:-}"
  OPT=-O1 convert/c.sh $O/all $O/all.wasm
  cp $O/all.wasm "$P/all.raw.wasm"; cp $O/all.txt "$P/"
  exit
fi
for i in ${*:-1 2 3 4}; do
  GROUP=$i/4 bin/bundle split "$O/g$i" "${TESTS:-}"
  convert/c.sh "$O/g$i" "$O/g$i.wasm"
  GOGC=40 GOFLAGS=-p=3 convert/go.sh "$O/g$i.wasm" "$P/g$i.go.wasm" conformance
  cp "$O/g$i.txt" "$P/"
done
