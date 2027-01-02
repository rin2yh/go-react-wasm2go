---
paths:
  - "internal/engine/**"
  - "internal/enginedev/**"
  - "compiler/internal/engine/**"
  - "tag/tag.go"
  - "tag/types.go"
  - "cmd/goreact/react.json"
  - "cmd/goreact/fields.json"
  - "dev/convert/**"
  - "dev/package.json"
---

# Generated code

`internal/engine`, `internal/enginedev`, `compiler/internal/engine`, `tag/types.go`, `cmd/goreact/react.json` and `cmd/goreact/fields.json` are generated. Do not edit them by hand. Change `dev/convert/`, rebuild them, and commit the result together with the change. CI rebuilds them and fails if they differ.

- The top of `dev/convert/build.sh` says which command rebuilds what. Always rebuild `engine` and `enginedev` together
- After adding a tag to `tag/tag.go` or updating `@types/react`, rebuild the types. Keep `@types/react` on the same minor version as `react`
- After changing `dev/convert/compiler/`, or the versions of Babel or `babel-plugin-react-compiler`, rebuild `compiler` and run `dev/convert/compiler/test.sh`
