# Contributing to goreact

Write pull requests, documents and messages in English. Issues can be in English or Japanese.

## Reporting a bug

Open a [bug report](https://github.com/rin2yh/goreact/issues/new?template=bug_report.yml).

## Proposing a change

Open a [feature request](https://github.com/rin2yh/goreact/issues/new?template=feature_request.yml) before a large change, such as a new API. The public API follows React: a feature keeps the name and the behavior it has in React, and calls React's own implementation instead of a new one in Go. Past decisions and their reasons are in the [ADRs](docs/adr/README.md).

## Sending a pull request

1. Follow [Changing this repository](docs/development.md) to set up the tools. Changing only `react`, `tag`, `browser` or `cmd/goreact` does not need the conversion tools
2. Add a test for what you changed
3. Run the tests for what you changed. The linters run on every commit once you enable the [git hook](docs/development.md#linters)
4. Update the documents if the usage changes, and add an ADR if you change a design decision

By contributing, you agree that your contributions are licensed under the [MIT License](LICENSE).
