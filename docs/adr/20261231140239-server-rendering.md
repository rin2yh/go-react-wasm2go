# Render on the server and take over in the browser

2026-12-31 / Accepted

## Background

The wasm is about 6.6 MB (gzipped) and takes about 0.5 seconds to start, not counting the download. Until then the page is empty ([#6](https://github.com/rin2yh/goreact/issues/6)). If the server sends the HTML of the first render, the content is visible during that time.

A server handles requests in many goroutines. Hooks take the render as an argument ([hook context](20261231172300-hook-context.md)), so nothing is shared between two renders except the converted React itself.

## Decision

- Convert `react-dom/server` to Go in the same way as `react-dom/client`, as a third package, `internal/engineserver`. It is made from the file with `renderToReadableStream`, not the one with `renderToString`, so that `Suspense` ([#9](https://github.com/rin2yh/goreact/issues/9)) can be added later without replacing the engine. The browser's wasm does not contain it
- `dev/convert/web.js` stands in for what that file asks of a browser: `setTimeout`, `MessageChannel`, `TextEncoder`, `ReadableStream` and `AbortController`. It is written in JS and converted together with React. Go starts the render and then runs it in steps, because promise continuations run when Go leaves the converted React. `RenderToString` waits until the whole page is ready, so the HTML has no fallbacks and no scripts
- `server.RenderToString` renders Go components to HTML, and `server.Handler` puts that HTML where the page has `<!--goreact-->`
- `browser.Hydrate` takes over the HTML with `hydrateRoot`. When the element is empty, it renders as `browser.Render` does, so the same wasm works with `goreact dev`, which has no server
- `server` keeps up to `GOMAXPROCS` converted Reacts and renders that many pages side by side. The rest wait their turn. A React is started when a render finds none idle, and the one used last is used first, so a quiet server holds one
- When a render stops inside the converted React, for example on a tree nested several thousand levels deep or a page too large for its memory, `RenderToString` returns an error, releases that React and starts a new one for the next render, in about 1.5 ms. Left as it was, every later render in the process failed too
- On the server there is no browser. The bridge is unchanged, and `server/host.go` answers it with plain objects that have nothing in them, apart from a `console` that discards what React reports. A panic in a component comes back as the error of `RenderToString`
- The numbered functions shared with Go move to `dev/convert/table.js`. `runtime.js` (browser) and `server.js` (server) add their own

## Alternatives considered

- **One converted React behind a lock**: simpler, but more cores do not make it faster. The measurements are in [hook context](20261231172300-hook-context.md)
- **`renderToString` now, and `renderToReadableStream` when `Suspense` is added**: answers in one call and needs nothing from its host, and a list of 100 components renders 15 to 19% faster (4 cores, 8 runs each). The engine would be replaced later, under the servers that use it by then
- **Convert both files**: pages without `Suspense` would keep the faster path. About 290 KB more of JS to convert, a larger server binary and two engines to keep in step
- **Provide the browser features from Go, in `server/host.go`**: the host would need real streams, byte arrays and a task queue across the bridge. In JS they are about 50 lines, and nothing crosses the bridge until the HTML is ready
- **Add server rendering to `examples/fullstack`**: its `main.go` would import the generated code and drop out of CodeQL ([CodeQL](20261231080519-codeql.md)). `examples/ssr` is a separate example

## Results

- A list of 100 components that each call two hooks renders in about 2.8 ms on one core, and in about 1.1 ms per render at full load on four (8 runs each)
- Each additional converted React reserves 224 MB of address space and used about 4 MB of memory in the measurement
- `useId` gives the same ids on the server and in the browser, and the elements from the server are kept (`TestMountHydrated` in `browser`, on the HTML that the test of `server` checks, in `internal/served`). `TestE2ESSR` checks only that the example shows the page before the wasm starts and responds after
- The browser's wasm grows by about 2 KB (gzipped). A server that imports `server` grows by about 28 MB, and the repository by 28 MB of generated code
- Effects do not run on the server, and `react.ErrorBoundary` does not catch there. Data that the first render needs must be passed as props on both sides
- Input made before the wasm starts is not replayed. The browser keeps what was typed, but the component does not see it until the next change
- `RenderToString` called from inside a component that it is rendering takes another converted React, and waits forever when all of them are in use
- Not checked: `Suspense` inside the converted engine. No Go component can write one yet
- `_reactRetry`, which React puts on a Suspense boundary whose content has not arrived, is released with its boundary. `leak.jsx` takes over 20 such boundaries and removes them, 270 times, and the number of elements stays in the same range as before
