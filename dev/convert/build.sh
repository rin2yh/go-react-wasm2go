#!/bin/sh
# dev/convert/build.sh engine              internal/engine（Goで書いたアプリが使うReact）を作り直す。dev/convert/ を変えたとき。約1分
# dev/convert/build.sh enginedev           internal/enginedev（goreact dev が使う、Reactの開発版）と cmd/goreact/names.json を作り直す。約1分半
# dev/convert/build.sh 入力.jsx 出力.wasm   JSXで書いたアプリを作る。JSX -> C -> wasm -> Go -> ブラウザ用のwasm。約1分
set -eu
[ $# -ne 2 ] || { IN=$(realpath "$1"); OUT=$(realpath -m "$2"); }
cd "$(dirname "$0")/.."; T=$PWD/convert/tools
export NODE="${NODE:-$PWD/node_modules/.bin/node}" PORF_SRC="${PORF_SRC:-$T/porffor}" ZIG="${ZIG:-$T/zig/zig}" OPT="${OPT:--O2}"
go build -o bin/ ./convert/porffor
wasm() { # JSを、Goにする前のwasmにする。dev/e2e/main.jsx なら dev/convert/o/e2e-main.wasm
  N=${1#"$PWD"/}; N=convert/o/$(echo "${N%.*}" | tr / -)${REACT:+-$REACT}; mkdir -p convert/o
  "$NODE" convert/pack.mjs "$1" "$N"
  convert/c.sh "$N" "$N.wasm"
}
react() { # 変換したReactを internal/ の下に置く
  wasm convert/runtime.js; rm -rf "../internal/$1"
  bin/wasm2go -pure -i "$N.wasm" -out-dir "../internal/$1" -pkg engine -import "github.com/rin2yh/go-react-wasm2go/internal/$1" > "$N.log" 2>&1 || { cat "$N.log"; exit 1; }
}
case $#${1:-} in
1engine) react engine ;;
1enginedev) export REACT=development; react enginedev; "$NODE" convert/names.mjs ;;
2*) wasm "$IN"; convert/go.sh "$N.wasm" "$OUT" convert/app ;;
*) sed -n 2,4p convert/build.sh; exit 2 ;;
esac
