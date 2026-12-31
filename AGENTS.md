# Instructions for AI agents

## Language

Write everything in this repository in English: documents, messages, test names, commits, pull requests and review replies. Japanese is fine only as test data that checks character encoding or counting.

## While working

- Run `git config core.hooksPath .githooks` once in a new clone. The hook runs the linters on every commit
- Read [docs/development.md](docs/development.md) for how to convert and test, and for the directory layout
- When usage changes, update the doc comments of `react`, `tag` and `browser`, or [docs/api.md](docs/api.md) for the `goreact` command
