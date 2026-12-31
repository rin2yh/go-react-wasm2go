# Render on the server and take over in the browser

2026-12-31 / Accepted

## Background

The wasm is about 6.6 MB (gzipped) and takes about 0.5 seconds to start, not counting the download. Until then the page is empty ([#6](https://github.com/rin2yh/goreact/issues/6)). If the server sends the HTML of the first render, the content is visible during that time.

Hooks take no context argument, so the running root is kept in a package variable ([Go components](20261229161218-go-components.md)). That is fine in the browser, where wasm is single-threaded, but a server handles requests in many goroutines.

## Decision

- Convert `react-dom/server` to Go in the same way as `react-dom/client`, as a third package, `internal/engineserver`. It is made from the file with `renderToReadableStream`, not the one with `renderToString`, so that `Suspense` ([#9](https://github.com/rin2yh/goreact/issues/9)) can be added later without replacing the engine. The browser's wasm does not contain it
- `dev/convert/web.js` stands in for what that file asks of a browser: `setTimeout`, `MessageChannel`, `TextEncoder`, `ReadableStream` and `AbortController`. It is written in JS and converted together with React. Go starts the render and then runs it in steps, because promise continuations run when Go leaves the converted React. `RenderToString` waits until the whole page is ready, so the HTML has no fallbacks and no scripts
- `server.RenderToString` renders Go components to HTML, and `server.Handler` puts that HTML where the page has `<!--goreact-->`
- `browser.Hydrate` takes over the HTML with `hydrateRoot`. When the element is empty, it renders as `browser.Render` does, so the same wasm works with `goreact dev`, which has no server
- **The server renders one page at a time.** `RenderToString` holds a lock for the whole render, and there is one converted React per process. Requests are still accepted concurrently, and wait their turn only for the render
- When a render stops inside the converted React, for example on a tree nested several thousand levels deep or a page too large for its memory, `RenderToString` returns an error, releases that React and starts a new one for the next render, in about 1.5 ms. Left as it was, every later render in the process failed too
- On the server there is no browser. The bridge is unchanged, and `server/host.go` answers it with plain objects that have nothing in them, apart from a `console` that discards what React reports. A panic in a component comes back as the error of `RenderToString`
- The numbered functions shared with Go move to `dev/convert/table.js`. `runtime.js` (browser) and `server.js` (server) add their own

## Alternatives considered

- **One converted React per goroutine, with the running root found by goroutine**: Go has no goroutine-local storage. Reading the goroutine id from `runtime.Stack` took about 4 ms per call, because the stack of the converted code is deep, and made a 100-row page take 370 ms instead of 3 ms
- **Several converted Reacts, with a lock only while a Go component runs**: Go components and the hooks they call are about 40% of a render, and the waiting for the lock used up the rest. With 4 goroutines on 4 cores, 400 renders took 1.3 seconds instead of 1.1
- **Pass a context to every hook**: the API would no longer look like React's, and existing components would have to change
- **`renderToString` now, and `renderToReadableStream` when `Suspense` is added**: answers in one call and needs nothing from its host, and a list of 100 components renders 15 to 19% faster (4 cores, 8 runs each). The engine would be replaced later, under the servers that use it by then
- **Convert both files**: pages without `Suspense` would keep the faster path. About 290 KB more of JS to convert, a larger server binary and two engines to keep in step
- **Provide the browser features from Go, in `server/host.go`**: the host would need real streams, byte arrays and a task queue across the bridge. In JS they are about 50 lines, and nothing crosses the bridge until the HTML is ready
- **Add server rendering to `examples/fullstack`**: its `main.go` would import the generated code and drop out of CodeQL ([CodeQL](20261231080519-codeql.md)). `examples/ssr` is a separate example

## Results

- The page of `examples/ssr` (the TODO app and a form) renders in about 0.4 ms on one core, about 2,500 pages per second per process. A page of 100 components takes about 3 ms. More cores do not make it faster
- `useId` gives the same ids on the server and in the browser, and the elements from the server are kept (`TestMountHydrated` in `browser`, `TestE2ESSR`)
- The browser's wasm grows by about 2 KB (gzipped). A server that imports `server` grows by about 28 MB, and the repository by 28 MB of generated code
- Effects do not run on the server, and `react.ErrorBoundary` does not catch there. Data that the first render needs must be passed as props on both sides
- Input made before the wasm starts is not replayed. The browser keeps what was typed, but the component does not see it until the next change
- Do not call `RenderToString` from inside a component that it is rendering. It would wait for itself forever
- Not checked: `Suspense` inside the converted engine. No Go component can write one yet
- `_reactRetry`, which React puts on a Suspense boundary whose content has not arrived, is released with its boundary. `leak.jsx` takes over 20 such boundaries and removes them, 270 times, and the number of elements stays in the same range as before
