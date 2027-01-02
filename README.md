# goreact

goreact is a Go library for building browser user interfaces, modeled on [React](https://react.dev).

- **Declarative**: describe what the screen looks like for each state. When the state changes, only the parts that differ are updated
- **Component-based**: write components as Go functions, keep their state with Hooks such as `UseState`, and combine them into larger UIs
- **Real React, all in Go**: Hooks and screen updates are handled by the real React 19, converted automatically to Go. What you know about React applies, and you write no JavaScript

This is a research project. The API may change without notice, and [some features are missing](#what-works-and-what-does-not-yet). It is a personal project, not affiliated with React or Meta.

```go
package main

import (
	"github.com/rin2yh/goreact/browser"
	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

var Counter = react.Component(func(c *react.Ctx) react.Node {
	n, setN := c.UseState(0)
	return tag.Button(tag.ButtonProps{OnClick: func(*react.Event) { setN.Set(n + 1) }}, "count: ", n)
})

func main() { browser.Render("root", react.CreateElement(Counter, react.Props{})) }
```

<img src="docs/todo.png" alt="A TODO app written in Go" width="450">

## Installation

All you need is Go 1.27.

1. Create a project

   ```bash
   mkdir hello && cd hello && go mod init hello
   ```

2. Save the code above as `main.go` and add the library

   ```bash
   go get github.com/rin2yh/goreact@latest
   ```

3. Run it and open <http://localhost:8080>. The first build takes one to two minutes

   ```bash
   go run github.com/rin2yh/goreact/cmd/goreact dev
   ```

When you change the code and reload the page, it is rebuilt. Mistakes in prop names, such as `onclick`, are reported in the terminal and in the browser console. `goreact vet` checks for mistakes only, including how Hooks are called. Put images and CSS in `public/`.

To create the files to deploy in `dist/`:

```bash
go run github.com/rin2yh/goreact/cmd/goreact build
```

If your editor cannot find `browser`, set the environment variables `GOOS=js GOARCH=wasm`.

## Documentation

- [Coming from React](docs/from-react.md): how to write in Go what you write in JSX
- [Writing the server in Go too](docs/fullstack.md): combine a `net/http` API and a UI in one app
- [Rendering on the server](docs/server-rendering.md): send the HTML of the first render, and take it over in the browser
- API: [`react`](https://pkg.go.dev/github.com/rin2yh/goreact/react), [`tag`](https://pkg.go.dev/github.com/rin2yh/goreact/tag), [`browser`](https://pkg.go.dev/github.com/rin2yh/goreact/browser?GOOS=js&GOARCH=wasm), [`server`](https://pkg.go.dev/github.com/rin2yh/goreact/server) and [the `goreact` command](docs/api.md)
- [Performance](docs/performance.md) and [compatibility](docs/conformance.md)
- [React Compiler converted to Go](docs/porffor.md#react-compiler), an experiment in a module of its own
- [How the conversion works](docs/porffor.md), [decision records](docs/adr/README.md) and [records of the QuickJS version](docs/quickjs/README.md), the earlier approach

## Examples

- [Short examples of the API](react/example_test.go)
- [TODO app](examples/todo). Run it from any project that uses goreact:

  ```bash
  go run github.com/rin2yh/goreact/cmd/goreact dev github.com/rin2yh/goreact/examples/todo
  ```

- [Bookshop](examples/shop), which uses Suspense, transitions, a portal and a store shared by two roots. Run it from any project that uses goreact:

  ```bash
  go run github.com/rin2yh/goreact/cmd/goreact dev github.com/rin2yh/goreact/examples/shop
  ```

- [Message board](examples/fullstack), with the server written in Go too. Run it inside this repository:

  ```bash
  go run ./examples/fullstack
  ```

- [Server rendering](examples/ssr), the TODO app rendered on the server and taken over in the browser. Run it inside this repository:

  ```bash
  go run ./examples/ssr
  ```

- [Playground](examples/playground), an editor that builds and runs the examples in the browser, with the Go compiler running there as wasm. Run it inside this repository:

  ```bash
  go run ./examples/playground
  ```

## What works and what does not yet

| Works | Not yet |
|---|---|
| state, reducer, effect, memo, ref, context, `UseID`, external stores | Streaming from the server |
| Events, controlled inputs, error boundaries, portals | Using React components written in JS from Go |
| Suspense, `Use`, transitions, deferred values | `useActionState`, `useOptimistic` |
| Rendering on the server and taking over in the browser | |
| Updates from goroutines, several roots on one page | |

Things to know before using it:

- **Size**: the wasm sent to the browser is about 6.6 MB gzipped
- **Speed**: slower than plain React. Creating a list of 1,000 rows takes about 0.6 seconds. If you render only the visible part, every operation finishes within 50 ms ([measurements](docs/performance.md))
- **Tested browsers**: Chromium, Firefox and the Linux build of WebKit. On an iPhone, only Japanese input and media events were checked, in a browser view inside an app. Safari itself and Android phones are not tested ([results](docs/conformance.md#checking-with-apps))
- **CSP**: it does not run on pages that forbid `unsafe-eval`

## Contributing

Bug reports and pull requests are welcome. Read the [contributing guide](CONTRIBUTING.md) first.

## License

[MIT License](LICENSE). This repository includes files generated from React, Porffor and other software ([THIRD_PARTY.md](THIRD_PARTY.md)).
