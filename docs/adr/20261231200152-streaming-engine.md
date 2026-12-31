# Convert the streaming build of react-dom/server

2026-12-31 / Accepted. Changes part of [server rendering](20261231140239-server-rendering.md)

## Background

`react-dom/server` is two files inside React. One has `renderToString` and the other has `renderToReadableStream`. [Server rendering](20261231140239-server-rendering.md) converted only the first, because it answers in one call and needs nothing from its host.

Only the second can wait for data under `Suspense` and send that part later. `Suspense` is planned for Go components ([#9](https://github.com/rin2yh/goreact/issues/9)), so the server would have to move to the second file then, and a server that is used in the meantime would change engines under its users.

## Decision

- `internal/engineserver` is converted from the file with `renderToReadableStream`. The file with `renderToString` is no longer converted
- `dev/convert/web.js` stands in for what that file asks of a browser: `setTimeout`, `MessageChannel`, `TextEncoder`, `ReadableStream` and `AbortController`. It is written in JS and converted together with React, so `server/host.go` is unchanged. Tasks that React schedules are kept in a list
- Go drives the render in steps. `Runtime.Start` begins it, and each `Runtime.Pump` runs the scheduled tasks and returns the HTML made so far. Promise continuations run when Go leaves the converted React, so each step is its own `Enter`
- `server.RenderToString` and `server.Handler` are unchanged for their callers. They wait until the whole page is ready, so the HTML has no fallbacks and no scripts
- `Suspense`, `Use` and a handler that sends parts as they become ready are left to [#9](https://github.com/rin2yh/goreact/issues/9)

## Alternatives considered

- **Keep `renderToString` until `Suspense` is added.** Less to convert now, and faster by the amount below. The engine would be replaced later anyway
- **Convert both files.** Pages without `Suspense` would keep the faster path. About 290 KB more of JS to convert, a larger server binary and two engines to keep in step
- **Provide the browser features from Go, in `server/host.go`.** The host would need real streams, byte arrays and a task queue across the bridge. In JS they are about 50 lines, and nothing crosses the bridge until the HTML is ready

## Results

- Measured on 4 cores, 8 runs each, for a list of 100 components: 2.33 ms to 2.78 ms per render on one core (+19%), and 0.96 ms to 1.10 ms at full load on four (+15%)
- The HTML is the same as before for every case in the tests of `server`, including the id from `UseID`
- A render that waits with no task left ends with an error. Nothing can make one wait until `Use` exists
- Not checked: `Suspense` inside the converted engine. No Go component can write one yet
