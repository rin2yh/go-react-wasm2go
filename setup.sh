#!/bin/sh
set -eu
cd "$(dirname "$0")"
[ -d qjs ] || git clone --depth 1 --branch v0.19.0 https://github.com/quickjs-ng/quickjs qjs
mkdir -p bin
(cd qjs && clang -O1 -D_GNU_SOURCE -w qjsc.c quickjs.c libregexp.c libunicode.c dtoa.c quickjs-libc.c -lm -lpthread -ldl -o ../bin/qjsc)
GOBIN="$PWD/bin" go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6eb76e
