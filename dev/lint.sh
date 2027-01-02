#!/bin/sh
# dev/lint.sh                             Check the code with go vet, go-rinlint and oxlint. Requires Go 1.27, Node.js and git. The first run builds golangci-lint, which takes one to two minutes
# dev/lint.sh site                        Check only the documentation site, a module of its own. Requires Go 1.27
set -eu
cd "$(dirname "$0")"
lint=$PWD/bin/golangci-lint-custom
if [ ! -x "$lint" ] || [ .custom-gcl.yml -nt "$lint" ]; then
  CGO_ENABLED=0 go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 custom
fi
if [ "${1:-}" = site ]; then
  cd ../site
  go vet ./...
  GOOS=js GOARCH=wasm go vet ./...
  "$lint" run ./...
  GOOS=js GOARCH=wasm "$lint" run ./...
  go run github.com/rin2yh/goreact/cmd/goreact vet ./...
  exit
fi
[ -x node_modules/.bin/oxlint ] || npm ci
# For verbs in function names, JS also uses go-rinlint's list and verbs in .golangci.yml
rinlint=github.com/rin2yh/go-rinlint@$(go version -m "$lint" | awk '$2 == "github.com/rin2yh/go-rinlint" { print $3 }')
go mod download "$rinlint"
{
  cat "$(go list -m -f '{{.Dir}}' "$rinlint")/funcname/verbs.txt"
  sed -n 's/^ *verbs: \[\(.*\)\]$/\1/p' ../.golangci.yml | tr , ' '
} > bin/verbs.txt
status=0
cd ..
dev/node_modules/.bin/oxlint -c dev/.oxlintrc.json || status=1
go vet ./cmd/goreact ./dev/convert/porffor ./react ./server ./internal/served ./internal/wire ./examples/fullstack/... ./examples/ssr/... ./examples/playground/... || status=1
(cd dev/e2e && go vet ./...) || status=1
GOOS=js GOARCH=wasm go vet ./react ./tag ./browser ./examples/... ./dev/... || status=1
(cd dev/e2e && "$lint" run ./...) || status=1
"$lint" run ./cmd/goreact ./dev/convert/porffor ./react ./server ./internal/served ./internal/wire ./examples/ssr ./examples/playground/... || status=1
# Code that runs in the browser
GOOS=js GOARCH=wasm "$lint" run ./react ./tag ./browser ./internal/page ./examples/... ./dev/... || status=1
go run ./cmd/goreact vet ./examples/... || status=1
exit $status
