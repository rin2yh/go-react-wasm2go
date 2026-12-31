#!/bin/bash
# Change the code of react, tag and browser on purpose to see whether the tests notice. Each change takes a few seconds. Arguments are passed to gomu run
# dev/e2e/gomu.sh --changed-lines         Only the lines changed from main
# dev/e2e/gomu.sh --incremental=false --shard 1/4   The first of four parts of the whole. Then dev/bin/gomu survivors lists what the tests did not notice
set -eu
cd "$(dirname "$0")/../.."
# Tests that run in a browser need a version later than v0.3.0
GOBIN=$PWD/dev/bin go install github.com/sivchari/gomu/cmd/gomu@v0.3.1-0.20261229132443-3b380b86f124
go -C dev/e2e build -o ../bin/go_js_wasm_exec ./cmd/gotest # With this name on PATH, gomu uses it to run the tests
PATH=$PWD/dev/bin:$PATH GOOS=js GOARCH=wasm gomu run ./react ./tag ./browser "$@" -- -short -failfast
