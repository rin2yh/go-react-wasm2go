---
name: check
description: Choose and run the linters and tests for what changed in this repository. Use before every push, and when the user asks to test, lint or check a change.
---

# Check a change

The commands and the one-time setup are in `docs/development.md`, under Tests and Linters. Look at `git diff --name-only origin/main` and run what matches.

| Changed | Run |
|---|---|
| Only Markdown | Nothing. Check that the links you wrote resolve |
| Any Go or JS | `dev/lint.sh` |
| `react`, `tag`, `browser`, `internal/page` | The tests of Go components, then again with `-tags goreact_dev` |
| `cmd/goreact` | `go test ./cmd/goreact`, and the `Start` test |
| The installation steps in `README.md` | The `Start` test |
| `examples/fullstack` | `go test ./examples/fullstack/...`, and the `Fullstack` test |
| `react`, `tag`, `browser`, `dev/e2e`, `examples/todo` | `dev/e2e/test.sh` |
| `dev/convert` | Rebuild the generated code, then all of the above |

- React's own tests (`docs/conformance.md`) take long. CI runs them when a change affects them, so run them by hand only to investigate a failure
- If a linter reports a problem, fix the code. Use `//nolint` or `oxlint-disable` only when there is no way to comply, and give the reason
- If something cannot run here, say so instead of leaving it out
