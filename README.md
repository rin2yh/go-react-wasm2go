# goreact

A library for writing browser UIs entirely in Go. Go functions become components, while hooks such as `UseState` and screen updates are handled by the real React 19, converted automatically to Go.

```go
package main

import (
	"github.com/rin2yh/goreact/browser"
	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

func Counter() react.Node {
	n, setN := react.UseState(0)
	return tag.Button(tag.ButtonProps{OnClick: func(*react.Event) { setN.Set(n + 1) }}, "count: ", n)
}

func main() { browser.Render("root", react.CreateElement(Counter, react.Props{})) }
```

<img src="docs/todo.png" alt="A TODO app written in Go" width="450">

This is a research project. The API may change without notice. It is a personal project, not affiliated with React or Meta.

## Try it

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

For examples, see [`react`](react/example_test.go) and the [TODO app](examples/todo). Run the TODO app with:

```bash
go run github.com/rin2yh/goreact/cmd/goreact dev github.com/rin2yh/goreact/examples/todo
```

If your editor cannot find `browser`, set the environment variables `GOOS=js GOARCH=wasm`.

## Write the server in Go too

The [message board example](examples/fullstack) combines a `net/http` API and a UI in one app. Run this command inside this repository to build the UI and start the server.

```bash
go run ./examples/fullstack
```

You can structure your own app the same way.

## Render on the server

The wasm takes a moment to download and start. [`examples/ssr`](examples/ssr) sends the HTML of the first render from the server, so the page is readable before that, and the browser takes over the same elements.

```bash
go run ./examples/ssr
```

On the server, [`server.Handler`](docs/api.md#server) renders the same Go components that the browser passes to `browser.Hydrate`.

```go
mux.Handle("/{$}", server.Handler(page, func(*http.Request) react.Node {
	return react.CreateElement(app.Page, react.Props{})
}))
```

`page` is the `index.html` of the UI, with `<!--goreact-->` inside the element to render into.

| Path | Role |
|---|---|
| [`message/`](examples/fullstack/message/message.go) | Types and validation shared by the server and the UI |
| [`api/`](examples/fullstack/api/api.go) | The `net/http` API |
| [`web/`](examples/fullstack/web) | The UI. `web/main.go` is the entry point, and [`web/app/client.go`](examples/fullstack/web/app/client.go) talks to the server |
| [`main.go`](examples/fullstack/main.go) | A server that builds the UI with `goreact build` and serves it along with the API |

1. Copy these four into your project, and change the import paths and the path to `web` in `main.go` to match your module
2. Write types and validation in `message/`, and call them from both `api/` and `web/app/`
3. Load data in a goroutine inside `UseEffect`, and pass the result to a `Setter`. Cancel the `context` in the cleanup function, so that the request stops when the input changes or the component leaves the screen. Let writes run to completion ([why](docs/adr/20261230162614-fullstack.md))
4. Run it with `go run .`. Restart it after changing the UI code

For deployment, build the UI in advance so that the target machine does not need Go.

```bash
go run github.com/rin2yh/goreact/cmd/goreact build -o dist ./web
go build -o server . && ./server -dist dist
```

Using `net/http` in the UI adds about 2.1 MB (gzipped) to the wasm sent to the browser. Do the compression in a server or CDN placed in front.

## What works and what does not yet

| Works | Not yet |
|---|---|
| state, reducer, effect, memo, ref, context, `UseID` | Portals, Suspense, `use`, transitions, `useSyncExternalStore` ([#9](https://github.com/rin2yh/goreact/issues/9)) |
| Events, controlled inputs, error boundaries | Streaming from the server |
| Rendering on the server and taking over in the browser | |
| Updates from goroutines | Using React components written in JS from Go |

Things to know before using it:

- **Size**: the wasm sent to the browser is about 6.6 MB gzipped
- **Speed**: slower than plain React. Creating a list of 1,000 rows takes about 0.6 seconds. If you render only the visible part, every operation finishes within 50 ms ([measurements](docs/performance.md))
- **Tested browsers**: Chromium only ([#10](https://github.com/rin2yh/goreact/issues/10))
- **CSP**: it does not run on pages that forbid `unsafe-eval`

## Documentation

- [`tag`](docs/api.md#tag): functions for writing HTML elements briefly, such as `tag.Div(...)`
- [API rules](docs/api.md): rules that the names alone do not tell you
- [Changing this repository](docs/development.md): conversion, tests and directories
- [How the conversion works](docs/porffor.md), [decision records](docs/adr/README.md)
- [Performance](docs/performance.md), [compatibility](docs/conformance.md)
- [Records of the QuickJS version](docs/quickjs/README.md): the earlier approach, which converted a JS engine to Go

## License

[MIT License](LICENSE). This repository includes files generated from React, Porffor and other software ([THIRD_PARTY.md](THIRD_PARTY.md)).
