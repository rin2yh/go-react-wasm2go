---
paths:
  - ".golangci.yml"
  - "dev/.custom-gcl.yml"
  - "dev/.oxlintrc.json"
  - "dev/oxlint/**"
  - "dev/lint.sh"
  - ".githooks/**"
---

# Linters

- List a Go linter in both `dev/.custom-gcl.yml` and `.golangci.yml`
- `.githooks/pre-commit` lists the files that make it run the linters. Add new settings files there
