#!/bin/sh
# 必要: Node.js、Python 3、Go。wasm2go-spa/setup.sh を先に済ませておく（wasm2goとReactを使う）
set -eu
cd "$(dirname "$0")"
npm install --prefix tools --no-save node@26
python3 -m venv tools/venv && tools/venv/bin/pip install -q ziglang==0.17.1
# コンパイラはソースから呼ぶ（porf.mjs）
[ -d tools/porffor/src ] || { git init -q tools/porffor/src && git -C tools/porffor/src fetch -q --depth 1 https://github.com/CanadaHonk/porffor ec1cba0c96b9730305f972ad7dff80225a51fd3b && git -C tools/porffor/src checkout -q FETCH_HEAD; }
