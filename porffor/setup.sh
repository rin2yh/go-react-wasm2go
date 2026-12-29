#!/bin/sh
# 必要: Node.js、Python 3、Go。wasm2go-spa/setup.sh を先に済ませておく（wasm2goとReactを使う）
set -eu
cd "$(dirname "$0")"
npm install --prefix tools --no-save porffor@0.0.0-alpha.30
python3 -m venv tools/venv && tools/venv/bin/pip install -q ziglang==0.17.1
