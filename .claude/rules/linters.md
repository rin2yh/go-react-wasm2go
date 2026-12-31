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
- To allow another verb at the start of function names, add it to `verbs` in `.golangci.yml`. The JS linter uses the same list
- `.githooks/pre-commit` lists the files that make it run the linters. Add new settings files there
