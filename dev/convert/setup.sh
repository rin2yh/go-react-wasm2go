#!/bin/sh
# dev/convert/setup.sh                    Install the tools used for the conversion. Requires Go 1.27 and Node.js
set -eu
cd "$(dirname "$0")/.."
[ node_modules/.package-lock.json -nt package-lock.json ] || npm ci
GOBIN="$PWD/bin" go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6eb76e
[ -d convert/tools/zig ] || go run ./convert/porffor zig convert/tools/zig
# The compiler is called from its source (porf.mjs)
[ -d convert/tools/porffor/src ] || { git init -q convert/tools/porffor/src && git -C convert/tools/porffor/src fetch -q --depth 1 https://github.com/CanadaHonk/porffor ec1cba0c96b9730305f972ad7dff80225a51fd3b && git -C convert/tools/porffor/src checkout -q FETCH_HEAD; }
