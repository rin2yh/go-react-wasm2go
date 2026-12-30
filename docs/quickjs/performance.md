# Performance

> A record of the QuickJS version. See the [README](README.md) for the code and how to run it.

Measured on 2026-12-29 with React 19.3.1, Go 1.27.5, an Intel Xeon 2.10GHz (2 cores) and headless Chromium.

The values are medians in milliseconds from the click to the DOM update, and do not include layout or painting. They vary by about 10 to 20% between runs.

## Goals

- Operations on the part visible on the screen: within 50 ms
- Scrolling little by little: within 16 ms (one frame at 60 fps)

A list of 1,000 rows meets them when [only the visible part is rendered](#rendering-only-the-visible-part). When all rows are rendered, appending, recreating, updating and removing miss them. Almost all the time is spent running the JS engine, and it grows with the number of rows ([breakdown](#where-the-time-goes)).

## Current values

| List of 1,000 rows | Plain React | Written in JSX | Written in Go |
|---|---:|---:|---:|
| Counter +1 | 0.2 | 2.6 | 4.2 |
| Append 1,000 rows to an existing `ul` | 4.6 | 710 | 738 |
| Recreate the `ul` and show 1,000 rows | 3.4 | 372 | 432 |
| Update 100 rows | 1.2 | 62 | 68 |
| Select 1 row | 0.5 | 31 | 37 |
| Remove all rows | 4.1 | 48 | 55 |

| React's own `scripts/bench` | Plain React: show / update / remove | Go version: show / update / remove |
|---|---:|---:|
| pe-functional-components | 10.6 / 1.3 / 2.6 | 126 / 62 / 15 |
| pe-class-components | 11.2 / 2.2 / 2.8 | 144 / 69 / 16 |
| pe-no-components | 10.0 / 0.9 / 2.6 | 101 / 41 / 9.0 |
| hacker-news | 2.7 / 1.2 / 1.3 | 140 / 72 / 16 |

Startup, from opening the page to the first render with almost no network time, takes about 0.4 to 0.5 seconds. The wasm is 3.1 MB (JSX version) and 3.2 MB (Go version) gzipped.

### Rendering only the visible part

Virtual scrolling. Of 1,000 rows, only the 30 visible ones plus 5 above and below are rendered (`bench/window.jsx`, `go/rows/window.go`). The values are ranges over 3 measurements.

Measured on an Intel Xeon 2.60GHz (4 cores). This is a different machine from the tables above, and the values for rendering all rows are about 30 to 40% larger, so compare values only within this table.

| Operation | All rows (JSX) | Visible part (JSX) | Visible part (Go) | Visible part with plain React |
|---|---:|---:|---:|---:|
| Counter +1 | 3.0–3.2 | 2.7–2.9 | 3.2–3.3 | 0.2–0.3 |
| Append | 885–931 | 26 | 27 | 0.7–0.8 |
| Recreate and show | 500–519 | 25–26 | 26–28 | 0.7–0.8 |
| Update | 79–82 | 6.6–6.7 | 6.8–7.4 | 0.3–0.5 |
| Select | 42–43 | 4.8–4.9 | 5.4–5.7 | 0.3 |
| Remove | 63–66 | 5.4 | 5.7–6.0 | 0.6 |
| Scroll by 3 rows | | 6.5–7.5 | 7.2–7.5 | 0.4–0.5 |
| Jump by 500 rows | | 29–30 | 32–35 | 1.2–1.6 |

Scrolling is measured from the scroll event to the DOM update. The times shrink because fewer rows are rendered. The speed of the engine is the same.

### Switching to goccy/wasm2go

Only the converter was changed ([goccy/wasm2go](../adr/20261229203733-goccy-wasm2go.md)). The values are ranges over 3 alternating measurements of each, for the list of 1,000 rows written in JSX.

| Operation | ncruces/wasm2go | goccy/wasm2go |
|---|---:|---:|
| Counter +1 | 2.8–2.9 | 2.4–2.7 |
| Append | 675–818 | 627–668 |
| Recreate and show | 417–419 | 361–385 |
| Update | 64–76 | 58–62 |
| Select | 39–40 | 30–33 |
| Remove | 52–55 | 47–50 |
| wasm (gzip) | 3.8 MB | 3.1 MB |

React's own tests went from 818 seconds to 551 seconds on 2 cores.

### Switching to the real DOM

Ranges over 3 alternating measurements before and after dropping our own DOM ([the real DOM](../adr/20261229190053-real-dom.md)), for the list of 1,000 rows written in JSX.

| Operation | Our own DOM | Real DOM |
|---|---:|---:|
| Counter +1 | 4.0–4.6 | 3.5–3.7 |
| Append | 968–991 | 815–828 |
| Recreate and show | 522–608 | 408–455 |
| Update | 76–90 | 74–77 |
| Select | 41–50 | 41–43 |
| Remove | 55–64 | 56–60 |

"Update" and "Select" are unchanged because almost all the time is React's own computation, with few DOM operations.

### What we learned

- A single crossing of the boundary (Go → browser) is cheap. A prototype counted about 24,000 crossings when appending 1,000 rows, yet this is faster than running our own DOM on QuickJS
- Methods are remembered per kind and reused. Fetching them every time increases the number of crossings
- React `delete`s its marks each time it removes an element. This used to discard the remembered methods, in case one had been replaced, which made removal 20 to 30% slower. Excluding names that start with `_` fixed it
- Listeners are cleaned up per element. Doing it per listener took React's own event tests from 36 seconds to 240 seconds

## History of improvements

The list of 1,000 rows, in the browser.

| Stage | Append | Update | Select | Remove |
|---|---:|---:|---:|---:|
| First implementation | 2303 | 168 | 95 | 291 |
| Made the operations binary and the DOM lighter | 1791 | 165 | 98 | 142 |
| Added DOM features for React's tests | 2050 | 169 | 99 | 143 |
| Added `-unsafe` | 952 | 82 | 41 | 57 |
| Moved the bridge from C to Go ([bridge in Go](../adr/20261229164228-no-c-bridge.md)) | 892–943 | 75–86 | 40–41 | 54–61 |
| Switched to the real DOM ([the real DOM](../adr/20261229190053-real-dom.md)) | 815–828 | 74–77 | 41–43 | 56–60 |
| Changed to goccy/wasm2go ([goccy/wasm2go](../adr/20261229203733-goccy-wasm2go.md)) | 627–668 | 58–62 | 30–33 | 47–50 |

## Where the time goes

Breakdown of appending 1,000 rows with the first implementation (in the browser, 2227 ms in total).

| Step | Time |
|---|---:|
| React (running QuickJS, including `dom.js`) | 2024 |
| Writing JSON | 55 |
| Reading JSON | 54 |
| Updating the real DOM, and logging | 66 |

More than 90% is running JS, so improving how values are passed can shrink only the rest. Update and select hardly changed for the same reason: they involve few operations.

By JS function, 70% of the samples when appending 1,000 rows were in React's `getHostSibling`. When many children are added at once to an existing parent, it looks through the following siblings to find where to insert, so the time grows with the square of the number of rows.

An app can avoid this by changing the `key` to recreate the parent too. This is the difference between "Append" and "Recreate and show" in the tables above. With many rows, [rendering only the visible part](#rendering-only-the-visible-part) is faster still.

As of adding `-unsafe`, no particularly heavy spot has been found in the interpreter. Changing the engine is the candidate for a large reduction.

### Static Hermes

We tried turning React into C with Static Hermes and converting it to Go. Compared with the QuickJS version from when it used our own DOM, append went from 957 ms to 477 ms, and select from 42 ms to 18 ms. In exchange, startup went from about 0.6 to about 1.6 seconds, and the gzipped size from 4.4 MB to 10.9 MB. The code and details are in `hermes/` on the `experiment/static-hermes` branch.

## How to measure

    git clone --depth 1 --branch v19.3.1 https://github.com/react/react ../../react
    node bench/build.mjs ../../react
    ./build.sh
    python3 bench/browser.py                   # Needs playwright
    python3 bench/browser.py rows rows-go      # Filter. -go is written in Go. window renders only the visible part

To show function names in profiles, remove `--strip-all` from `build.sh` and rebuild the engine.
