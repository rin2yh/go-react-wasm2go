---
paths:
  - "internal/engine/**"
  - "internal/enginedev/**"
  - "tag/types.go"
  - "cmd/goreact/react.json"
  - "cmd/goreact/fields.json"
  - "dev/convert/**"
---

# Generated code

Do not edit these by hand. Change `dev/convert/` and rebuild them, and commit the result together with the change. CI rebuilds them and fails if they differ.

- `internal/engine`: `dev/convert/build.sh engine`
- `internal/enginedev` and `cmd/goreact/react.json`: `dev/convert/build.sh enginedev`. Always rebuild it together with `engine`
- `tag/types.go` and `cmd/goreact/fields.json`: `dev/convert/build.sh types`
