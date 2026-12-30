#!/bin/sh
# 同じアプリを素のReactとGo版で操作して比べ、使い終えたものが残らないことも確かめる。必要: ./build.sh で作った site/、playwright
set -eu
cd "$(dirname "$0")/.."; D=e2e/dist
node e2e/build.mjs
./build.sh e2e/main.jsx $D/app.wasm; cp o/e2e-main.wasm $D/app-raw.wasm
./build.sh e2e/leak.jsx $D/leak.wasm; cp o/e2e-leak.wasm $D/leak-raw.wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" $D/; porffor/raw.sh $D/raw.js
python3 e2e/test.py raw go todo
python3 e2e/leak.py plain raw go
