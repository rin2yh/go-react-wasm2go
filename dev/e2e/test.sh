#!/bin/sh
# 同じアプリを素のReactとGo版で操作して比べ、使い終えたものが残らないことも確かめる。先に dev/convert/setup.sh を済ませ、Chromiumを入れておく（docs/development.md）
set -eu
cd "$(dirname "$0")/.."; D=e2e/dist
go -C convert/bundle build -o ../../bin/ . && bin/bundle e2e
for n in main:app leak:leak; do
  convert/build.sh e2e/${n%:*}.jsx $D/${n#*:}.wasm; cp convert/o/e2e-${n%:*}.wasm $D/${n#*:}-raw.wasm
done
convert/build.sh e2e/todo.jsx $D/todo-jsx.wasm
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o $D/todo-go.wasm ../examples/todo
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" $D/; convert/raw.sh $D/raw.js
go -C e2e test -count=1 -v -run 'Compare|Leak' .
