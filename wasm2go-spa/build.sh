#!/bin/sh
# 使い方: ./build.sh [engine]
#   引数なし  アプリ: JS -> QuickJSバイトコード -> ブラウザ用wasm
#   engine    エンジン: QuickJS-NG -> wasm -> Go。QuickJSの版や、go/js で使う関数を変えたときだけ必要
set -eu
cd "$(dirname "$0")"
if [ "${1:-}" = engine ]; then
  # go/js が m.X関数名 で呼んでいるものだけを公開する
  exports=$(grep -ohE 'm\.X(JS_[A-Za-z0-9_]+|malloc|free|js_malloc)\(' go/js/js.go go/js/host.go | sed 's/^.*m\.X/-Wl,--export=/; s/($//' | sort -u)
  python3 -m ziglang cc -target wasm32-wasi -mexec-model=reactor -O2 -w -D_GNU_SOURCE \
    -Iqjs qjs/quickjs.c qjs/libregexp.c qjs/libunicode.c qjs/dtoa.c \
    -Wl,-z,stack-size=2097152 -Wl,--strip-all $exports -o quickjs.wasm
  bin/wasm2go -unsafe -pkg quickjs -o go/quickjs/quickjs.go quickjs.wasm
fi
pack() { # <入口> <出力>
  npx esbuild "$1" --bundle --minify --format=iife --jsx=automatic --define:process.env.NODE_ENV='"production"' --outfile=bundle.js --log-level=warning
  bin/qjsc -b -C -P -s -s -o "$2" bundle.js
}
pack web/main.jsx go/cmd/web/app.qjsbc      # JSXで書いたアプリ
pack web/go/runtime.js go/react/react.qjsbc # Goで書いたアプリが使うReact。アプリを変えても作り直さない
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" site/
(cd go && GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o ../site/app.wasm ./cmd/web && GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o ../site/go-app.wasm ./cmd/goapp)
