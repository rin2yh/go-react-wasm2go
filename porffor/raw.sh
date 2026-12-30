#!/bin/sh
# ./raw.sh 出力.js   Goにする前のwasmを動かすJSを作る
cd "$(dirname "$0")" && { printf 'weak = '; cat go/browser/weak.js raw.js; } > "$1"
