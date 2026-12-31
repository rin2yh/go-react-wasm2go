# Instructions for AI agents

## Language

Write everything in this repository in English: documents, messages, test names, commits, pull requests and review replies. Japanese is fine only as test data that checks character encoding or counting.

## Before changing code

- Read [docs/development.md](docs/development.md) for how to convert, test and lint, and for the directory layout
- Read the related [ADRs](docs/adr/README.md) before changing a design decision

## Rules

- Do not write comments in Go or JS. Write decisions in an ADR, and usage in [docs/api.md](docs/api.md)
- When adding an ADR, add a row to [docs/adr/README.md](docs/adr/README.md) too
- Do not edit `internal/engine` or `internal/enginedev` by hand. Change `dev/convert/` and rebuild both
- Write one test per function
- Run `dev/lint.sh` and the tests for what you changed before pushing
- Before opening a pull request, run the code-review skill once and fix what it finds, then run the simplify skill once
- In the Verification section of a pull request, leave out what CI already checks, such as lint and tests. Write only what you checked by other means and what remains unchecked
