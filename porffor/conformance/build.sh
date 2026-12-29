#!/bin/sh
# ./build.sh [組の番号...]   React本体のテストを4組に分けて、JS -> C -> wasm -> Go -> ブラウザ用のwasm にする。
# 1組に約20分、メモリは約12GB必要。先に ../setup.sh と、wasm2go-spa/conformance/pack.mjs を済ませておく
set -eu
cd "$(dirname "$0")"; T=$PWD/../tools
export NODE="${NODE:-$T/node_modules/.bin/node}" PORF_SRC="${PORF_SRC:-$T/porffor}" ZIG="${ZIG:-$T/venv/bin/python -m ziglang}" OPT=-Os
DIST=$(realpath "${DIST:-../../wasm2go-spa/conformance/dist}"); export DIST
GO=../go; mkdir -p o "$DIST/porffor"; cp ../raw.js "$DIST/porffor/host.js"
for i in ${*:-1 2 3 4}; do
  GROUP=$i/4 "$NODE" pack.mjs "o/g$i" "${TESTS:-}"
  ARENA=30 ../c.sh "o/g$i" "o/g$i.wasm"
  rm -rf $GO/engine
  GOGC=50 ${WASM2GO:-../../wasm2go-spa/bin/wasm2go} -pure -i "o/g$i.wasm" -out-dir $GO/engine -pkg engine -import github.com/rin2yh/go-react-wasm2go/porffor/go/engine > "o/g$i.log" 2>&1
  (cd $GO && GOGC=40 GOOS=js GOARCH=wasm go build -p 3 -trimpath -ldflags='-s -w' -o "$DIST/porffor/g$i.go.wasm" ./cmd/conformance)
  cp "o/g$i.wasm" "$DIST/porffor/g$i.raw.wasm"; cp "o/g$i.txt" "$DIST/porffor/"
done
