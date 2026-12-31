# Performance

Measured on 2026-12-30 with React 19.3.1, Go 1.27.5, 4 cores and headless Chromium. The values are medians in milliseconds from the click to the DOM update, and do not include layout or painting. One measurement run.

| List of 1,000 rows | Plain React | Written in JSX | Written in Go |
|---|---:|---:|---:|
| Counter +1 | 0.3 | 3.0 | 3.3 |
| Append 1,000 rows to an existing `ul` | 5 | 657 | 752 |
| Recreate the `ul` and show 1,000 rows | 3 | 559 | 648 |
| Update 100 rows | 1.1 | 39 | 47 |
| Select 1 row | 0.7 | 14 | 17 |
| Remove all rows | 4.3 | 62 | 63 |

If only the visible part is rendered (30 rows plus 5 above and below), every operation finishes within 50 ms.

| Visible part only | Plain React | Written in JSX | Written in Go |
|---|---:|---:|---:|
| Append | 0.6 | 24 | 28 |
| Recreate and show | 0.6 | 25 | 29 |
| Update | 0.4 | 4.7 | 5.2 |
| Select | 0.3 | 3.9 | 4.6 |
| Scroll by 3 rows | 0.5 | 6.3 | 7.8 |
| Jump by 500 rows | 1.4 | 29 | 33 |

| React's own `scripts/bench` | Plain React: show / update / remove | Converted: show / update / remove |
|---|---:|---:|
| pe-functional-components | 6.7 / 1.0 / 1.8 | 218 / 58 / 23 |
| pe-class-components | 7.7 / 1.4 / 2.1 | 238 / 76 / 22 |
| pe-no-components | 7.4 / 0.8 / 1.9 | 177 / 41 / 14 |
| hacker-news | 2.2 / 0.8 / 1.2 | 183 / 42 / 17 |

Startup, from opening the page to the first render with almost no network time, takes about 0.5 seconds. The wasm is 6.6 MB gzipped.

The values of the QuickJS version are in the [records](quickjs/performance.md).

## How to measure

- "Append" adds rows to an existing `ul`, and "Recreate and show" recreates the whole `ul`. The rows use `memo` (`dev/bench/rows.jsx`)
- The version that renders only the visible part puts 20px rows in a frame 600px high (`dev/bench/window.jsx`)
- React's own `scripts/bench` uses `ReactDOM.render`, so it is connected to `createRoot` and `flushSync` (`dev/bench/official.js`)

    git clone --depth 1 --branch v19.3.1 https://github.com/react/react ../react
    dev/bench/build.sh ../react
    dev/bin/bench                   # Built, like the browser setup, as in the test-go job of ci.yml
    dev/bin/bench rows rows-go      # Filter. -go is written in Go. window renders only the visible part
