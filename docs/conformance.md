# Compatibility

Results of running the tests of React v19.3.1 (261 files) with the converted React on the real DOM of Chromium. Both React and the tests are converted with Porffor. The settings match a production build (`NODE_ENV=production`, stable channel).

| | Passed | Failed | Out of scope |
|---|---:|---:|---:|
| wasm before conversion to Go (2026-12-30) | 5717 | 122 | 22 |
| Converted to Go (2026-12-30) | 5717 | 122 | 22 |
| QuickJS version (2026-12-29) | 5747 | 92 | 22 |

Most of the 92 tests that failed in the QuickJS version also fail with plain React in Chromium ([records](quickjs/conformance.md)).

## The 30 tests that pass only in the QuickJS version

All of them need changes in Porffor itself ([#21](https://github.com/rin2yh/goreact/issues/21)).

| Tests | Reason |
|---:|---|
| 28 | `Error.stack` in Porffor has no list of calling functions, so React cannot add which component an error came from |
| 1 | `toString()` of a function returns `[native code]` |
| 1 | A string created at run time cannot be run as code (`Function(string)`) |

## Recursion that is too deep

Functions generated from JS check the stack depth at the start, and throw a `RangeError` beyond the limit, as V8 does (`dev/convert/entry.c`). React's server rendering catches it and starts again from a shallower point.

In Go, each C function becomes one Go function. With `GOOS=js`, Go turns function calls into wasm calls, so the browser's own stack overflows after several thousand levels. Go cannot catch that, and the whole program stops. To avoid this, the Go side unwinds the browser's stack every time 128 KB of stack is used (`Unwind` in `browser.go`). When a `panic` is `recover`ed, Go returns from all the wasm calls before it continues. The reasons and the alternatives are in the [ADR](adr/20261230174104-deep-recursion.md).

How deep can calls go? Measured in Chromium (2026-12-30). The left value is a depth that worked, and the right value is a depth that threw a `RangeError`.

| | Plain React (V8) | Converted |
|---|---:|---:|
| A function with 5 parameters calls itself | 11000 / 13000 | 6000 / 7000 |
| Calls itself in the callback of an array's `map` | 3000 / 4000 | 2000 / 3000 |
| Nests components and `div`s alternately, shows them and removes them | 1500 / 2000 | 800 / 900 |

- Each function uses at least 2 KB of stack. The limit is 16 MB, so even small functions throw a `RangeError` at about 8,000 levels
- After throwing, an extra 8 MB of stack is allowed until the catching side (`catch`) finishes cleaning up. If the error is caught just below the limit, a second `RangeError` during the cleanup would keep React from fully restoring its state
- Built-in functions such as `JSON.stringify` do not check at the start. They are called so often that checking would make rendering about 5% slower. Recursion of several thousand levels made only of built-in functions still stops the whole program, for example turning an array nested 5,000 deep into a string. 2,000 levels work
- This check made rendering a list of 1,000 rows about 3% slower (511 ms to 527 ms, medians of 3 alternating runs on the same machine)
- If a `RangeError` occurs while the screen is being updated (the commit), later renders fail, as in plain React
- The wasm before conversion to Go cannot unwind the browser's stack. It overflows at a depth of about 6 to 8 MB depending on the shape, so its limit is lowered to 4 MB. It throws a `RangeError` at about a quarter of the depths in the table above

## Test environment

- `expect`, mocks and fake timers come from the jest packages unchanged. The transforms also use React's jest settings
- jest-mock creates named mocks with `new Function`. Converted code cannot run that, so an equivalent function is returned (`dev/conformance/harness.js`)
- esbuild renames functions and classes that share a name with an outer one, for example to `Foo2`. For the test files, it is told to restore the original names (`keepNames`)
- `simulateEventDispatch`, which imitates user actions, depends on the internals of jsdom, so it is replaced with one that uses `__asUser` in `bridge.cjs` ([how the conversion works](porffor.md#passing-values-to-and-from-the-browser))
- Tests that call `new JSDOM(...)` use a real `<iframe>` ([ADR: jsdom and iframes](adr/20261230075402-jsdom-iframe.md))
- `harness.js` takes the place of jest: it manages modules and runs `describe` / `it`. `shims.js` replaces only the parts of the Node.js standard modules that the tests need. Its streams do not control flow
- `insertNodesAndExecuteScripts`, which feeds in server-rendered output, is replaced with one that continues only after the browser's microtasks have been flushed
- `ReactJSDOM.js` modifies `jsdom`, so each load gets a fresh one
- An exception that nobody catches fails the test, as in jest, except while the test is watching `error` on `window`, or when it comes from a `window` created by the test
- `<script>`s fed into the page also use the timers that a test has replaced
- The old React (17) is registered as a module so that every `resetModules` can recreate it
- External sites, and the CSS and images of a `document` created by a test, are not loaded, as in jsdom

## How to run

The React checkout needs dependencies such as jest and Babel installed at the versions in `yarn.lock` (normally with `yarn install`). About 12 GB of memory is needed.

    git clone --depth 1 --branch v19.3.1 https://github.com/react/react ../react
    node dev/conformance/pack.mjs ../react                       # With --base, rebuild only the environment and the harness
    dev/conformance/build.sh                                     # Build a single wasm. About 3 minutes on 4 cores
    dev/bin/conformance                                          # All tests. About 3 minutes on 4 cores
    dev/bin/conformance -v -run ReactDOMInput                    # Filter, and show the details of failures
    dev/bin/conformance -plain                                   # React without conversion
    dev/bin/conformance -expect dev/conformance/passing.txt

    dev/conformance/build.sh go && dev/bin/conformance -go -j 3   # Converted to Go. About 20 minutes to build each of the 4 groups

With `-expect`, the exit code is 1 if a test that used to pass fails. When more tests pass, update the list with `-write dev/conformance/passing.txt`.

A single Go wasm would be too large, so the tests are split into 4 groups. `split.mjs` divides them into groups of similar size (`GROUP=1/4`). To try only some of the tests or modules, pass parts of their names in `TESTS` and `MODULES`, separated by commas (`TESTS=ReactDOMInput,ReactHooks`).

## Checking with apps

The same app runs on plain React and on the converted version. The same operations are performed in Chromium, Firefox and WebKit (the engine of Safari), and the results must match (`dev/e2e/test.sh`).

Each scenario is a story: one small component in `dev/e2e/stories/`, shown alone on the page, plus the operations in `dev/e2e/compare.go`. Behavior that React's own tests already cover, such as portals and reordering, has no story ([ADR](adr/20261231142734-stories.md)).

| Story | What it covers |
|---|---|
| events | Mouse, pointer, touch, wheel, scroll, keys, focus, clipboard, drag, animation, loading |
| form | Controlled inputs, checkboxes, radios, selects, and `FormData` for each submit button |
| layout | Values such as `getBoundingClientRect`, `offsetWidth`, `scrollHeight` and `getComputedStyle` |
| bridge | Passing functions, errors, cyclic objects, values shared with a `<script>`, and iframes |
| ime | Japanese IME composition in controlled inputs: converting, committing, composing in the middle of text and cancelling. One input changes the text while it is being composed |
| media | Loading, volume, speed, seeking, playing, pausing, ending and errors of `<audio>` and `<video>`, both with a WAV file |
| todo | The TODO app written in JSX compared with the same app written in Go |

Results (2026-12-31). "By hand" means that `test.sh` does not run it.

| | Chromium 159 | Firefox 157 | WebKit 27.2 |
|---|---|---|---|
| ime | Matched | Matched | Matched by hand, in WebKitGTK 2.52.6 |
| All other scenarios | Matched | Matched | Matched |

- An input that changes the text during composition breaks the composition in plain React too, for example by repeating characters. The converted version gives the same result
- Recursion that is too deep throws an `InternalError` in Firefox with plain React. The converted version throws a `RangeError` in every browser. The comparison treats them as equal
- WebKit here is the Linux build of the engine
- On a real iPhone, `media` and a shorter `ime` (converting and committing a word, then inserting a character in the middle, in one input) matched by hand. They ran in the browser view inside the Claude app, which uses the WebKit of iOS. Its user agent says iOS 18.7. The volume stays at 1 there in both versions, because iOS does not let a page change it
- Safari itself on macOS and iOS, Android phones, and video with a picture are not checked

The reasons for the methods are in the [ADR](adr/20261231132642-other-browsers.md).
