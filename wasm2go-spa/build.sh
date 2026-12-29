#!/bin/sh
# React (JSX) -> JS -> QuickJSバイトコード -> wasm -> Go
set -eu
cd "$(dirname "$0")"
npx esbuild web/main.jsx --bundle --minify --format=iife --jsx=automatic --define:process.env.NODE_ENV='"production"' --outfile=c/bundle.js --log-level=warning
bin/qjsc -C -P -s -s -N react_bundle -o c/bundle.h c/bundle.js
python3 -m ziglang cc -target wasm32-wasi -mexec-model=reactor -O2 -w -D_GNU_SOURCE \
  -Iqjs -Ic c/bridge.c qjs/quickjs.c qjs/libregexp.c qjs/libunicode.c qjs/dtoa.c \
  -Wl,-z,stack-size=2097152 -Wl,--strip-all -o react.wasm
mkdir -p go/reactvm
bin/wasm2go -pkg reactvm -o go/reactvm/reactvm.go react.wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" site/
(cd go && GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o ../site/app.wasm ./cmd/web)
