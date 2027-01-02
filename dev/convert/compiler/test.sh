#!/bin/sh
# dev/convert/compiler/test.sh            Test the compiler module, and compare it with babel-plugin-react-compiler in Node on React Compiler's own test inputs. Run dev/convert/setup.sh first. About 2 minutes, mostly the Go build
set -eu
cd "$(dirname "$0")/../.."; R=$PWD/convert/tools/react-compiler; F=compiler/packages/babel-plugin-react-compiler/src/__tests__/fixtures
# The commit that babel-plugin-react-compiler 1.0.0 was published from (gitHead in the npm registry)
[ -d "$R/$F" ] || { git init -q "$R" && git -C "$R" sparse-checkout set "$F" && git -C "$R" fetch -q --depth 1 --filter=blob:none https://github.com/facebook/react 5c15c1cd3442f28044217703b5625f98c40042ee && git -C "$R" checkout -q FETCH_HEAD; }
mkdir -p convert/o
"${NODE:-$PWD/node_modules/.bin/node}" convert/compiler/cases.mjs "$R/$F" convert/o/compiler-cases.jsonl
GOREACT_COMPILER_CASES=$PWD/convert/o/compiler-cases.jsonl GOGC=${GOGC:-60} go -C ../compiler test -count=1 .
