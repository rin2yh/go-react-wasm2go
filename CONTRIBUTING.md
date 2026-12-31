# Contributing to goreact

Write pull requests, documents and messages in English. Issues can be in English or Japanese.

## Reporting a bug

Open an [issue](https://github.com/rin2yh/goreact/issues) with:

- The smallest `main.go` that shows the problem
- What you expected, and what happened instead. Include the messages in the terminal and in the browser console
- The version of goreact, Go and the browser

goreact runs the real React, so it helps to know whether the same component written in JSX behaves differently in plain React. Before reporting, check [what does not work yet](README.md#what-works-and-what-does-not-yet).

## Proposing a change

Open an issue before a large change, such as a new API. The public API follows React: a feature keeps the name and the behavior it has in React, and calls React's own implementation instead of a new one in Go. Past decisions and their reasons are in the [ADRs](docs/adr/README.md).

## Sending a pull request

1. Follow [Changing this repository](docs/development.md) to set up the tools. Changing only `react`, `tag`, `browser` or `cmd/goreact` does not need the conversion tools
2. Add a test for what you changed
3. Run `dev/lint.sh` and the tests for what you changed
4. Update the documents if the usage changes, and add an ADR if you change a design decision

By contributing, you agree that your contributions are licensed under the [MIT License](LICENSE).
