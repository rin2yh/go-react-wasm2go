#!/bin/sh
# QuickJS版と同じアプリ（wasm2go-spa/e2e）を操作し、素のReactと結果が一致することと、使い終えたものが残らないことを確かめる。必要: playwright
set -eu
cd "$(dirname "$0")"
D=../wasm2go-spa/e2e/dist
node ../wasm2go-spa/e2e/build.mjs
./build.sh e2e.jsx $D/porffor.wasm; cp o/e2e.wasm $D/porffor-raw.wasm
./build.sh leak.jsx $D/leak.wasm; cp o/leak.wasm $D/leak-raw.wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" $D/; ./raw.sh $D/raw.js
for p in porffor-raw porffor; do (cd ../wasm2go-spa && python3 e2e/test.py $p); done
python3 leak.py plain raw go
