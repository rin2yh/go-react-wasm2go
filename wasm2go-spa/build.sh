#!/bin/sh
# 使い方: ./build.sh [engine]
#   引数なし  アプリ: web/ のJSX -> JS -> QuickJSバイトコード -> ブラウザ用wasm
#   engine    エンジン: QuickJS-NG -> wasm -> Go。c/ を変えたときだけ必要
set -eu
cd "$(dirname "$0")"
if [ "${1:-}" = engine ]; then
  python3 -m ziglang cc -target wasm32-wasi -mexec-model=reactor -O2 -w -D_GNU_SOURCE \
    -Iqjs c/bridge.c qjs/quickjs.c qjs/libregexp.c qjs/libunicode.c qjs/dtoa.c \
    -Wl,-z,stack-size=2097152 -Wl,--strip-all -o quickjs.wasm
  mkdir -p go/quickjs
  bin/wasm2go -unsafe -pkg quickjs -o go/quickjs/quickjs.go quickjs.wasm
fi
npx esbuild web/main.jsx --bundle --minify --format=iife --jsx=automatic --define:process.env.NODE_ENV='"production"' --outfile=c/bundle.js --log-level=warning
bin/qjsc -b -C -P -s -s -o go/spa/app.qjsbc c/bundle.js
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" site/
(cd go && GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o ../site/app.wasm ./cmd/web)
