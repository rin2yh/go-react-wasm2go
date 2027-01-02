# Contributing to goreact

Write pull requests, documents and messages in English. Issues can be in English or Japanese.

## Reporting a bug

Open a [bug report](https://github.com/rin2yh/goreact/issues/new?template=bug_report.yml).

## Proposing a change

Open a [feature request](https://github.com/rin2yh/goreact/issues/new?template=feature_request.yml) before a large change, such as a new API. The public API follows React: a feature keeps the name and the behavior it has in React, and calls React's own implementation instead of a new one in Go. Past decisions and their reasons are in the [ADRs](docs/adr/README.md).

## Working on the code

You need Go 1.27, and Node.js for the linters and the conversion. Changing only `react`, `tag`, `browser` or `cmd/goreact` does not need the conversion tools.

Enable the hook that runs the linters once in each clone. Disable a linter for a line only when there is no way to comply, and give the reason.

    git config core.hooksPath .githooks

`internal/engine`, `internal/enginedev` and `internal/engineserver` are generated. Change `dev/convert/` and rebuild them instead of editing them.

To find the commands, look at the files that use them:

- **Tests**: [`ci.yml`](.github/workflows/ci.yml), which also installs the browsers. `test-go` covers the packages and the `goreact` command, `e2e-apps` the steps of the first page of the documentation, the full-stack example, the example rendered on the server and the playground, and `e2e-compare` the comparison with plain React. [`site.yml`](.github/workflows/site.yml) covers the documentation site, which `dev/lint.sh` leaves out unless it is run as `dev/lint.sh site`
- **Everything else**: the scripts in `dev/`, which explain themselves at the top. To list them:

      git grep -hE '^# +dev/' dev

The documentation site is written with goreact, in `site`. Its pages are the files in `site/content`. To build it and open it in the browser:

    go -C site run .

[How the conversion works](docs/porffor.md) describes how React becomes Go.

## Sending a pull request

1. Add a test for what you changed, and run the tests that cover it
2. Update the documents if the usage changes, and add an ADR if you change a design decision

By contributing, you agree that your contributions are licensed under the [MIT License](LICENSE).
