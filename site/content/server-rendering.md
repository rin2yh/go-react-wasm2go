# Render on the server

The wasm takes a moment to download and start. The [server rendering example](../../examples/ssr) sends the HTML of the first render from the server, so the page is readable before that, and the browser takes over the same elements. Run this command inside this repository.

```bash
go run ./examples/ssr
```

1. Put `<!--goreact-->` directly inside the element to render into, in `public/index.html` of the UI

   ```html
   <div id="root"><!--goreact--></div>
   <script src="app.js"></script>
   ```

2. In the browser, call `browser.Hydrate` instead of `browser.Render`

   ```go
   func main() { browser.Hydrate("root", react.CreateElement(app.Page, react.Props{})) }
   ```

3. On the server, pass the built `index.html` and the same component to `server.Handler`

   ```go
   mux.Handle("/{$}", server.Handler(page, func(*http.Request) react.Node {
   	return react.CreateElement(app.Page, react.Props{})
   }))
   ```

Keep the components in a package without `syscall/js`, so that both sides can import it.

Things to know:

- Hooks return their first values on the server, and effects do not run. Data that the first render needs must be passed as props on both sides
- `Suspense` waits on the server until its promises are ready, and the page is sent after that. Such a render keeps its place among those running side by side, so give slow requests a timeout
- Portals do not work on the server
- The server renders as many pages side by side as there are CPUs, about 0.4 ms each for the page of the example
- Input made before the wasm starts is not passed to the components
- Importing `server` adds about 28 MB to the server's binary

The rules are in the [documentation of `server`](https://pkg.go.dev/github.com/rin2yh/goreact/server), and the reasons in the [decision record](../../docs/adr/20261231140239-server-rendering.md).
