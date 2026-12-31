#!/bin/sh
# Turn React's own tests from JS -> C -> wasm (-> Go -> wasm for the browser). Needs about 12 GB of memory. Run dev/convert/setup.sh and dev/conformance/pack.mjs first. pack.mjs --base rebuilds only the environment and the harness
#   dev/conformance/build.sh              Build a single wasm, without converting to Go. About 3 minutes on 4 cores
#   dev/conformance/build.sh go [group...]   Split into 4 groups and convert to Go. About 20 minutes per group. Run them with dev/bin/conformance -go -j 3
# TESTS=ReactDOMInput,ReactHooks builds only the tests whose names contain one of these, and MODULES does the same for the modules
set -eu
cd "$(dirname "$0")/.."; T=$PWD/convert/tools; O=convert/o
export NODE="${NODE:-$PWD/node_modules/.bin/node}" PORF_SRC="${PORF_SRC:-$T/porffor}" ZIG="${ZIG:-$T/zig/zig}" ARENA=30 OPT="${OPT:--Os}"
DIST=$(realpath "${DIST:-conformance/dist}"); export DIST; P=$DIST/porffor; mkdir -p $O "$P"
go build -o bin/ ./convert/porffor
convert/raw.sh "$P/host.js"
MODE=${1:-raw}; [ $# -eq 0 ] || shift
if [ "$MODE" = raw ]; then
  "$NODE" conformance/split.mjs $O/all "${TESTS:-}"
  OPT=-O1 convert/c.sh $O/all $O/all.wasm
  cp $O/all.wasm "$P/all.raw.wasm"; cp $O/all.txt "$P/"
  exit
fi
for i in ${*:-1 2 3 4}; do
  GROUP=$i/4 "$NODE" conformance/split.mjs "$O/g$i" "${TESTS:-}"
  convert/c.sh "$O/g$i" "$O/g$i.wasm"
  GOGC=40 GOFLAGS=-p=3 convert/go.sh "$O/g$i.wasm" "$P/g$i.go.wasm" conformance
  cp "$O/g$i.txt" "$P/"
done
