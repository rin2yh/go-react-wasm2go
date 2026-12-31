# Changing this repository

React (JS) is converted to Go code in the following steps. All the converters are existing tools. See [porffor.md](porffor.md) for how it works, and the [ADRs](adr/README.md) for the decisions so far.

    React (JS) -> Porffor -> C -> zig cc -> wasm -> goccy/wasm2go -> Go -> wasm for the browser

Write documents, messages, commits and pull requests in English.

## Convert

You need Go 1.27 and Node.js. You can also write an app in JSX and convert it to Go together with React.

    dev/convert/setup.sh                      # Install the conversion tools (first time only)
    dev/convert/build.sh engine               # Rebuild internal/engine after changing dev/convert/. About 1 minute
    dev/convert/build.sh enginedev            # Rebuild internal/enginedev (the development build of React) and cmd/goreact/react.json. Do this together with engine
    dev/convert/build.sh input.jsx output.wasm    # Build an app written in JSX. About 1 minute

`goreact dev` adds the build tag `goreact_dev` to use the development build. `internal/guest` decides which one is used. To test with the development build, add `-tags goreact_dev` to `go test`.

## Update dependencies

Use only versions that were released at least 7 days ago. For npm, Go modules and GitHub Actions, Dependabot waits 7 days before proposing an update. For tools whose versions are written in `setup.sh`, `gomu.sh` and `dev/convert/porffor/zig.go`, check the release date when updating them by hand.

GitHub Actions are pinned to commits in `.github/workflows/actions.lock`. Write tags in `uses:`, and after adding or changing one, update the lock with [gh actions-lock](https://github.com/github/gh-actions-lock). Dependabot updates the lock in its own proposals. If they are out of sync, `verify-lockfile` fails in CI.

    gh extension install github/gh-actions-lock    # First time only
    gh actions-lock

## Release

[tagpr](https://github.com/Songmu/tagpr) creates a release pull request that collects the changes to `main`, and updates it whenever `main` moves. Merging it creates a tag (such as `v0.1.0`) and a GitHub release, and `@latest` in `go get` then resolves to that version.

By default the last number of the version goes up. To raise the middle number, add the `tagpr:minor` label to the release pull request (create the label the first time). The list of changes goes into `CHANGELOG.md`. The settings are in `.tagpr` and `.github/release.yml`.

For this to work, enable "Allow GitHub Actions to create and approve pull requests" under Settings > Actions > General in the repository.

## Tests

Tests run inside a real browser (Chromium).

    go -C dev/e2e run github.com/mxschmitt/playwright-go/cmd/playwright install --with-deps chromium
    go -C dev/e2e build -o ../bin/ ./cmd/...
    GOOS=js GOARCH=wasm go test -exec "$PWD/dev/bin/gotest" ./react ./tag ./browser   # Go components
    go -C dev/e2e test -v -run Start .                                 # Follow the README steps as an external project
    go test ./cmd/goreact                                              # goreact fmt
    go test ./examples/fullstack/...                                   # API and validation of the example with a server
    go -C dev/e2e test -v -run Fullstack .                             # Operate the example with a server in the browser
    dev/e2e/test.sh                                                    # Compare with plain React under the same operations, and check for memory leaks

Set the environment variable `CHROMIUM` to an executable to use your own Chromium.

[gomu](https://github.com/sivchari/gomu) deliberately breaks the code of `react` and `browser` to see whether the tests notice. It runs the browser for each change, so each one takes a few seconds. For pull requests, CI checks only the changed lines and posts the result in a comment and in the job summary.

    dev/e2e/gomu.sh --changed-lines                    # Only lines changed from main
    dev/e2e/gomu.sh --incremental=false --shard 1/4    # The first of four parts of the whole
    dev/bin/gomu survivors                             # List the changes the tests did not notice

The "does not keep growing" case in `Test_host_sweep` takes 15 seconds per run, so gomu skips it.

## Linters

[go-rinlint](https://github.com/rin2yh/go-rinlint) runs as part of golangci-lint. The first run builds a golangci-lint that includes it in `dev/bin/`, which takes one to two minutes.

    dev/lint.sh

JS is checked by [oxlint](https://oxc.rs) with the rules in `dev/oxlint/`. The same `dev/lint.sh` runs it ([ADR](adr/20261230162041-oxlint.md)).

List the linters to use in both `dev/.custom-gcl.yml` and `.golangci.yml`. To allow another verb at the start of function names, add it to `verbs` in `.golangci.yml`. JS uses the same list. Do not write comments in Go or JS code: write decisions in the [ADRs](adr/README.md) and usage in the [API rules](api.md) ([go-rinlint](adr/20261230144602-go-rinlint.md)). To disable a JS rule, give the reason.

    // oxlint-disable-next-line rule-name -- reason

## Other tests

For React's own tests, see [compatibility](conformance.md). For benchmarks, see [performance](performance.md).

## Layout

For users:

- `react`: write components in Go
- `tag`: one function per HTML tag. A layer that only calls `react.CreateElement`
- `browser`: show them in the browser
- `cmd/goreact`: builds apps, runs a development server and checks for mistakes. `react.json` is generated from the development build of React
- `examples/todo`: a TODO app written in Go
- `examples/fullstack`: a message board with the server and the UI written in Go

Internal Go code (`internal/`):

- `internal/engine`: the converted React (generated)
- `internal/enginedev`: the converted development build of React (generated)
- `internal/guest`: selects which of the two to use
- `internal/page`: helpers for operating the page, used by the tests of `react` and `browser`

For people changing this repository (`dev/`):

- `dev/convert`: everything used for the conversion, including `setup.sh` to install the tools, `build.sh` to convert, and the JS side of the bridge
- `dev/e2e`: tests and tools that run a browser. They use Playwright, so they are a separate Go module to keep the library's dependencies small
  - `build.mjs`: builds the pages and the JS for plain React. `test.sh` builds the wasm of the Go version. Pages with `-raw` run the wasm directly, before it is converted to Go
  - `App.jsx`: the app that the operation tests (`compare_test.go`) run on both plain React and the Go version. `bridge.jsx` checks how values are passed to and from the browser (`operateBridge` in `compare.go`)
  - `leak.jsx`: the test that nothing is left behind after use (`leak_test.go`). It removes elements while deliberately leaving their listeners attached. It also checks that information about elements on the screen is kept, and that listeners on images that are not on the screen still run
  - `todo.jsx`: the same app as `examples/todo`, written in JSX
- `dev/conformance`: React's own tests
- `dev/bench`: benchmarks
- `dev/oxlint`: rules for the JS linter
- `dev/quote.mjs`: turns a value into a literal that is safe to put in generated JS
