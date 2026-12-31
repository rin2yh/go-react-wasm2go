---
name: check
description: Choose and run the tests for what changed in this repository. Use before every push, and when the user asks to test or check a change.
---

# Check a change

The commands and the one-time setup are in `docs/development.md`, under Tests. The pre-commit hook runs the linters. Look at `git diff --name-only origin/main` and run what matches.

| Changed | Run |
|---|---|
| Only Markdown | Nothing. Check that the links you wrote resolve |
| `react`, `tag`, `browser`, `internal/page` | The tests of Go components, then again with `-tags goreact_dev` |
| `cmd/goreact` | `go test ./cmd/goreact`, and the `Start` test |
| The installation steps in `README.md` | The `Start` test |
| `examples/fullstack` | `go test ./examples/fullstack/...`, and the `Fullstack` test |
| `react`, `tag`, `browser`, `dev/e2e`, `examples/todo` | `dev/e2e/test.sh` |
| `dev/convert` | Rebuild the generated code, then all of the above |

- React's own tests (`docs/conformance.md`) take long. CI runs them when a change affects them, so run them by hand only to investigate a failure
- If something cannot run here, say so instead of leaving it out
