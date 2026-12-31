#!/bin/bash
# gomu: change the code on purpose to see whether the tests notice. Arguments are passed to gomu run.
set -eu
cd "$(dirname "$0")/../.."
# Tests that run in a browser need a version later than v0.3.0
GOBIN=$PWD/dev/bin go install github.com/sivchari/gomu/cmd/gomu@v0.3.1-0.20261229132443-3b380b86f124
go -C dev/e2e build -o ../bin/go_js_wasm_exec ./cmd/gotest # With this name on PATH, gomu uses it to run the tests
PATH=$PWD/dev/bin:$PATH GOOS=js GOARCH=wasm gomu run ./react ./tag ./browser "$@" -- -short -failfast
