# Instructions for AI agents

## Language

Write everything in this repository in English: documents, messages, test names, commits, pull requests and review replies. Japanese is fine only as test data that checks character encoding or counting.

## While working

- Run `git config core.hooksPath .githooks` once in a new clone. The hook runs the linters on every commit
- Read [docs/development.md](docs/development.md) for how to convert and test, and for the directory layout
- Before changing a design decision, and when recording one, follow the [adr skill](.claude/skills/adr/SKILL.md)
- When usage changes, update the doc comments of `react`, `tag` and `browser`, or [docs/api.md](docs/api.md) for the `goreact` command
- Before pushing, follow the [check skill](.claude/skills/check/SKILL.md)
- When creating or updating a pull request, follow the [pr skill](.claude/skills/pr/SKILL.md)
