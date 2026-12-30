#!/bin/bash
# gomu: コードをわざと変えて、テストが気づくかを調べる。引数は gomu run に渡す。
set -eu
cd "$(dirname "$0")/../.."
# ブラウザの中で動くテストを扱えるのは、v0.3.0よりあとの版
GOBIN=$PWD/internal/bin go install github.com/sivchari/gomu/cmd/gomu@v0.3.1-0.20261229132443-3b380b86f124
go -C internal/e2e build -o ../bin/go_js_wasm_exec ./cmd/gotest # この名前でPATHにあると、gomuがテストの実行に使う
PATH=$PWD/internal/bin:$PATH GOOS=js GOARCH=wasm gomu run ./react ./browser "$@" -- -short -failfast
