#!/bin/sh
# porffor/raw.sh 出力.js   Goにする前のwasmを動かすJSを作る
D=$(dirname "$0"); { printf 'weak = '; cat "$D/../../browser/weak.js" "$D/raw.js"; } > "$1"
