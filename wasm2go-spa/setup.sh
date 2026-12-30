#!/bin/sh
# 変換に使う道具をそろえる。必要: Node.js、Python 3、Go 1.27
set -eu
cd "$(dirname "$0")"
[ -d node_modules ] || npm ci
GOBIN="$PWD/bin" go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6eb76e
npm install --prefix tools --no-save node@26
[ -d tools/venv ] || python3 -m venv tools/venv
tools/venv/bin/pip install -q ziglang==0.17.1
# コンパイラはソースから呼ぶ（porffor/porf.mjs）
[ -d tools/porffor/src ] || { git init -q tools/porffor/src && git -C tools/porffor/src fetch -q --depth 1 https://github.com/CanadaHonk/porffor ec1cba0c96b9730305f972ad7dff80225a51fd3b && git -C tools/porffor/src checkout -q FETCH_HEAD; }
