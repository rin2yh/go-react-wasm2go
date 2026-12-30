#!/bin/sh
# go-rinlintで、書き方を調べる。必要: Go 1.27、git
set -eu
cd "$(dirname "$0")"
lint=$PWD/bin/golangci-lint-custom
if [ ! -x "$lint" ] || [ .custom-gcl.yml -nt "$lint" ]; then
  CGO_ENABLED=0 go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 custom
fi
status=0
"$lint" run ./cmd/goreact ./internal/cmd/porffor || status=1
(cd e2e && "$lint" run ./...) || status=1
# ブラウザで動くもの。生成物のinternal/engineは調べない
GOOS=js GOARCH=wasm "$lint" run ./react ./browser ./internal/page ./internal/rows ./internal/todo ./internal/cmd/... || status=1
exit $status
