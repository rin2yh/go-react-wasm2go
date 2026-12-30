#!/bin/sh
# internal/build.sh                     internal/site/ のアプリを2つ作る。JSXで書いたもの（internal/web/main.jsx）と、Goで書いたもの（internal/todo、internal/rows）。約2分
# internal/build.sh 入力.jsx 出力.wasm   JSXで書いたアプリを作る。JSX -> C -> wasm -> Go -> ブラウザ用のwasm。約1分
# internal/build.sh engine              internal/engine/（Goで書いたアプリが使うReact）を作り直す。internal/porffor/ や internal/web/runtime.js を変えたとき。約1分
set -eu
[ $# -ne 2 ] || { IN=$(realpath "$1"); OUT=$(realpath -m "$2"); }
cd "$(dirname "$0")"; T=$PWD/tools
export NODE="${NODE:-$T/node_modules/.bin/node}" PORF_SRC="${PORF_SRC:-$T/porffor}" ZIG="${ZIG:-$T/zig/zig}" OPT="${OPT:--O2}"
go build -o bin/ ./cmd/porffor
wasm() { # JSを、Goにする前のwasmにする。web/main.jsx なら o/web-main.wasm
  N=${1#"$PWD"/}; N=o/$(echo "${N%.*}" | tr / -); mkdir -p o
  "$NODE" porffor/pack.mjs "$1" "$N"
  porffor/c.sh "$N" "$N.wasm"
}
app() { wasm "$1"; porffor/go.sh "$N.wasm" "$2" cmd/app; }
engine() {
  wasm web/runtime.js; rm -rf engine
  bin/wasm2go -pure -i "$N.wasm" -out-dir engine -pkg engine -import github.com/rin2yh/go-react-wasm2go/internal/engine > "$N.log" 2>&1 || { cat "$N.log"; exit 1; }
}
case ${1:-} in
"") app web/main.jsx site/app.wasm
  cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" site/
  GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o site/go-app.wasm ./cmd/goapp ;;
engine) engine ;;
*) app "$IN" "$OUT" ;;
esac
