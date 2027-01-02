# Write the server in Go too

The [message board example](../../examples/fullstack) combines a `net/http` API and a UI in one app. Run this command inside this repository to build the UI and start the server.

```bash
go run ./examples/fullstack
```

You can structure your own app the same way.

| Path | Role |
|---|---|
| [`message/`](../../examples/fullstack/message/message.go) | Types and validation shared by the server and the UI |
| [`api/`](../../examples/fullstack/api/api.go) | The `net/http` API |
| [`web/`](../../examples/fullstack/web) | The UI. `web/main.go` is the entry point, and [`web/app/client.go`](../../examples/fullstack/web/app/client.go) talks to the server |
| [`main.go`](../../examples/fullstack/main.go) | A server that builds the UI with `goreact build` and serves it along with the API |

1. Copy these four into your project, and change the import paths and the path to `web` in `main.go` to match your module
2. Write types and validation in `message/`, and call them from both `api/` and `web/app/`
3. Load data in a goroutine inside `UseEffect`, and pass the result to a `Setter`. Cancel the `context` in the cleanup function, so that the request stops when the input changes or the component leaves the screen. Let writes run to completion ([why](../../docs/adr/20261230162614-fullstack.md))
4. Run it with `go run .`. Restart it after changing the UI code

For deployment, build the UI in advance so that the target machine does not need Go.

```bash
go run github.com/rin2yh/goreact/cmd/goreact build -o dist ./web
go build -o server . && ./server -dist dist
```

Using `net/http` in the UI adds about 2.1 MB (gzipped) to the wasm sent to the browser. Do the compression in a server or CDN placed in front.
