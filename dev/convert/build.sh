#!/bin/sh
# dev/convert/build.sh engine              Rebuild internal/engine (the React used by apps written in Go) after changing dev/convert/. About 1 minute
# dev/convert/build.sh enginedev           Rebuild internal/enginedev (the development build of React used by goreact dev) and cmd/goreact/react.json, then what types rebuilds. About a minute and a half
# dev/convert/build.sh server              Rebuild internal/engineserver (react-dom/server, used by the server package). Do this together with engine
# dev/convert/build.sh compiler            Rebuild compiler/internal/engine (React Compiler with Babel, used by the compiler module). About 2 minutes
# dev/convert/build.sh types               Rebuild tag/types.go (the props of each tag) and cmd/goreact/fields.json from @types/react. A few seconds
# dev/convert/build.sh input.jsx output.wasm   Build an app written in JSX. JSX -> C -> wasm -> Go -> wasm for the browser. About 1 minute
set -eu
[ $# -ne 2 ] || { IN=$(realpath "$1"); OUT=$(realpath -m "$2"); }
cd "$(dirname "$0")/.."; T=$PWD/convert/tools
export NODE="${NODE:-$PWD/node_modules/.bin/node}" PORF_SRC="${PORF_SRC:-$T/porffor}" ZIG="${ZIG:-$T/zig/zig}" OPT="${OPT:--O2}"
go build -o bin/ ./convert/porffor
wasm() { # Turn JS into the wasm before conversion to Go. dev/e2e/main.jsx becomes dev/convert/o/e2e-main.wasm
  N=${1#"$PWD"/}; N=convert/o/$(echo "${N%.*}" | tr / -)${REACT:+-$REACT}; mkdir -p convert/o
  "$NODE" convert/pack.mjs "$1" "$N"
  convert/c.sh "$N" "$N.wasm"
}
react() { # Place the converted React under internal/
  wasm "convert/${2:-runtime}.js"; rm -rf "../internal/$1"
  bin/wasm2go -pure -i "$N.wasm" -out-dir "../internal/$1" -pkg engine -import "github.com/rin2yh/goreact/internal/$1" > "$N.log" 2>&1 || { cat "$N.log"; exit 1; }
}
compiler() { # Place the converted React Compiler in the compiler module
  N=$PWD/convert/o/compiler; mkdir -p convert/o
  "$NODE" convert/compiler/pack.mjs "$N"
  ENTRY=$PWD/convert/compiler/entry.c ARENA=30 OPT=-Oz convert/c.sh "$N" "$N.wasm"; rm -rf ../compiler/internal/engine
  bin/wasm2go -pure -i "$N.wasm" -out-dir ../compiler/internal/engine -pkg engine -import github.com/rin2yh/goreact/compiler/internal/engine > "$N.log" 2>&1 || { cat "$N.log"; exit 1; }
}
case $#${1:-} in
1engine) react engine ;;
1enginedev) export REACT=development; react enginedev; "$NODE" convert/rules.mjs; "$NODE" convert/types.mjs ;;
1server) react engineserver server ;;
1compiler) compiler ;;
1types) "$NODE" convert/types.mjs ;;
2*) wasm "$IN"; convert/go.sh "$N.wasm" "$OUT" convert/app ;;
*) sed -n 2,7p convert/build.sh; exit 2 ;;
esac
