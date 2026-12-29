#!/bin/sh
# 使い方: ./build.sh [engine]
#   引数なし  アプリ: JS -> QuickJSバイトコード -> ブラウザ用wasm
#   engine    エンジン: QuickJS-NG -> wasm -> Go。QuickJSの版や、internal/js で使う関数を変えたときだけ必要
set -eu
cd "$(dirname "$0")"
if [ "${1:-}" = engine ]; then
  # internal/js が m.JSCall のように呼んでいるものだけを、C側の名前（JS_Call）で公開する
  exports=$(cat internal/js/js.go internal/js/host.go | grep -oE '\bm\.(JS[A-Za-z0-9]+|Malloc|Free|JsMalloc)\(' |
    sed -E 's/^m\.//; s/\($//; s/^JS/JS_/; s/^JsMalloc$/js_malloc/; s/^Malloc$/malloc/; s/^Free$/free/; s/^/-Wl,--export=/' | sort -u)
  python3 -m ziglang cc -target wasm32-wasi -mexec-model=reactor -O2 -w -D_GNU_SOURCE \
    -Iqjs qjs/quickjs.c qjs/libregexp.c qjs/libunicode.c qjs/dtoa.c \
    -Wl,-z,stack-size=2097152 -Wl,--strip-all $exports -o quickjs.wasm
  bin/wasm2go -pure -i quickjs.wasm -o internal/quickjs/quickjs.go -pkg quickjs -import github.com/rin2yh/react-go/internal/quickjs 2> wasm2go.log || { cat wasm2go.log; exit 1; }
fi
pack() { # <入口> <出力>
  npx esbuild "$1" --bundle --minify --format=iife --jsx=automatic --define:process.env.NODE_ENV='"production"' --outfile=bundle.js --log-level=warning
  bin/qjsc -b -C -P -s -s -o "$2" bundle.js
}
pack web/main.jsx internal/cmd/web/app.qjsbc      # JSXで書いたアプリ
pack web/go/runtime.js react/react.qjsbc # Goで書いたアプリが使うReact。アプリを変えても作り直さない
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" site/
export GOOS=js GOARCH=wasm
go build -trimpath -ldflags='-s -w' -o site/app.wasm ./internal/cmd/web
go build -trimpath -ldflags='-s -w' -o site/go-app.wasm ./internal/cmd/goapp
