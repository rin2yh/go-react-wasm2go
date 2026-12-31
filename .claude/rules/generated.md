---
paths:
  - "internal/engine/**"
  - "internal/enginedev/**"
  - "tag/tag.go"
  - "tag/types.go"
  - "cmd/goreact/react.json"
  - "cmd/goreact/fields.json"
  - "dev/convert/**"
  - "dev/package.json"
---

# Generated code

`internal/engine`, `internal/enginedev`, `tag/types.go`, `cmd/goreact/react.json` and `cmd/goreact/fields.json` are generated. Do not edit them by hand. Change `dev/convert/`, rebuild them, and commit the result together with the change. CI rebuilds them and fails if they differ.

- The top of `dev/convert/build.sh` says which command rebuilds what. Always rebuild `engine` and `enginedev` together
- `internal/enginedev` is the development build of React, used with the build tag `goreact_dev`. `internal/guest` selects one of the two
- After adding a tag to `tag/tag.go` or updating `@types/react`, rebuild the types. Keep `@types/react` on the same minor version as `react`
