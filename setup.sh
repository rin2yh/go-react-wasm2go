#!/bin/sh
# 変換に使う道具をそろえる。必要: Go 1.27、Node.js
set -eu
cd "$(dirname "$0")"
[ -d node_modules ] || npm ci
GOBIN="$PWD/bin" go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6eb76e
npm install --prefix tools --no-save node@26
[ -d tools/zig ] || go run ./internal/cmd/porffor zig tools/zig
# コンパイラはソースから呼ぶ（porffor/porf.mjs）
[ -d tools/porffor/src ] || { git init -q tools/porffor/src && git -C tools/porffor/src fetch -q --depth 1 https://github.com/CanadaHonk/porffor ec1cba0c96b9730305f972ad7dff80225a51fd3b && git -C tools/porffor/src checkout -q FETCH_HEAD; }
