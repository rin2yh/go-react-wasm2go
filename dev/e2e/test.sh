#!/bin/sh
# dev/e2e/test.sh                         Operate the same apps on plain React and the Go version and compare them, and check that nothing is left behind after use
# Run dev/convert/setup.sh and install Chromium, Firefox and WebKit first, as the e2e-compare job in .github/workflows/ci.yml does. CHROMIUM=path uses another Chromium
set -eu
cd "$(dirname "$0")/.."; D=e2e/dist
node e2e/build.mjs
for n in main:app leak:leak; do
  convert/build.sh e2e/${n%:*}.jsx $D/${n#*:}.wasm; cp convert/o/e2e-${n%:*}.wasm $D/${n#*:}-raw.wasm
done
convert/build.sh e2e/todo.jsx $D/todo-jsx.wasm
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o $D/todo-go.wasm ../examples/todo
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o $D/features-go.wasm ./features
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" $D/; convert/raw.sh $D/raw.js
go -C e2e test -count=1 -v -run 'Compare|Leak' .
for e in firefox webkit; do ENGINE=$e go -C e2e test -count=1 -v -run Compare .; done
