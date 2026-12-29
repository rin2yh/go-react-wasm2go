#!/bin/sh
# QuickJS版と同じアプリ（wasm2go-spa/e2e）を操作し、素のReactと結果が一致することを確かめる。必要: playwright
set -eu
cd "$(dirname "$0")"
D=../wasm2go-spa/e2e/dist
node ../wasm2go-spa/e2e/build.mjs
./build.sh e2e.jsx $D/porffor.wasm
cp o/e2e.wasm $D/porffor-raw.wasm; cp raw.js "$(go env GOROOT)/lib/wasm/wasm_exec.js" $D/
cd ../wasm2go-spa && python3 e2e/test.py porffor-raw && python3 e2e/test.py porffor
