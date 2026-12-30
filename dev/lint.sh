#!/bin/sh
# go-rinlintとoxlintで、書き方を調べる。必要: Go 1.27、Node.js、git
set -eu
cd "$(dirname "$0")"
lint=$PWD/bin/golangci-lint-custom
if [ ! -x "$lint" ] || [ .custom-gcl.yml -nt "$lint" ]; then
  CGO_ENABLED=0 go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 custom
fi
[ -x node_modules/.bin/oxlint ] || npm ci
# 関数名の動詞は、go-rinlintの一覧と.golangci.ymlのverbsを、JSでも使う
rinlint=github.com/rin2yh/go-rinlint@$(go version -m "$lint" | awk '$2 == "github.com/rin2yh/go-rinlint" { print $3 }')
go mod download "$rinlint"
{
  cat "$(go list -m -f '{{.Dir}}' "$rinlint")/funcname/verbs.txt"
  sed -n 's/^ *verbs: \[\(.*\)\]$/\1/p' ../.golangci.yml | tr , ' '
} > bin/verbs.txt
status=0
cd ..
dev/node_modules/.bin/oxlint -c dev/.oxlintrc.json || status=1
(cd dev/e2e && "$lint" run ./...) || status=1
"$lint" run ./cmd/goreact ./dev/convert/porffor || status=1
# ブラウザで動くもの
GOOS=js GOARCH=wasm "$lint" run ./react ./browser ./internal/page ./examples/... ./dev/... || status=1
go run ./cmd/goreact vet ./examples/... || status=1
exit $status
