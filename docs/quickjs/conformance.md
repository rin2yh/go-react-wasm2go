# Compatibility

> A record of the QuickJS version. See the [README](README.md) for the code and how to run it.

Results of running the tests of React v19.3.1 with QuickJS converted to Go, on the real DOM of Chromium (2026-12-29). **5747 tests pass.**

The baseline is plain React running the same tests on the JS engine (V8) of the same Chromium ([ADR: Chromium baseline](../adr/20261229190054-chromium-baseline.md)).

| Package | Pass with plain React | Of those, also pass with the Go version | Pass in tests for the Node environment |
|---|---:|---:|---:|
| react-dom | 4080 | 4079 | 89 |
| react | 346 | 340 | 38 |
| react-reconciler | 547 | 546 | 569 |
| scheduler | 26 | 26 | 37 |
| use-sync-external-store | 18 | 18 | 3 |
| Total | 5017 | 5009 | 736 |

Two more tests fail with plain React and pass only with the Go version.

Tests for the Node environment (55 files) do not use the DOM, so they are left out of the comparison with plain React in Chromium. All the tests that used to pass still pass.

## The 8 differences

Seven are differences in the wording of errors raised by the JS engine itself. The kind of exception and where it occurs are the same, so they are accepted.

| What happened | V8 | QuickJS |
|---|---|---|
| Read a property of undefined (4 tests) | `Cannot read properties of undefined (reading 'x')` | `cannot read property 'x' of undefined` |
| Called something that is not a function (3 tests) | `… is not a function` | `not a function` |

The remaining one is `should preload only once even if you discover a stylesheet, script, or moduleScript late` in `ReactDOMFloat`. It assumes that a Promise in a `<script>` fed into the page advances while waiting for `await 0` twice. In the Go version, the microtask queue is split between QuickJS and the browser, so it has not advanced yet ([ADR: jsdom and iframes](../adr/20261230075402-jsdom-iframe.md)).

## Tests that use jsdom

These are 13 files that call `new JSDOM(...)` inside the tests, such as those for streaming rendering from the server and hydration. A real `<iframe>` is used each time a `document` is created ([ADR: jsdom and iframes](../adr/20261230075402-jsdom-iframe.md)). Of the 501 tests that pass with Node and jsdom, 493 pass.

Of the 8 that fail, one is described above. The other 7 also fail with plain React in Chromium.

| Reason | Tests |
|---|---:|
| The wording of the error on abort differs between Node and Chromium | 3 |
| jsdom does not know `view-transition-name`, while Chromium keeps it in `style` | 3 |
| jsdom does not show the `!important` of `display: none !important` | 1 |

## Tests that also fail with plain React

- **Expected values written for jsdom**: for example, they assume that `display: none !important` has no `!important`, or that the URL is `http://localhost/`

39 tests passed with our own DOM and fail with the real DOM. All of them also fail with plain React. In the other direction, 45 tests newly pass.

## Test environment

- `expect`, mocks and fake timers come from the jest packages unchanged. The transforms also use React's jest settings
- `simulateEventDispatch`, which imitates user actions, depends on the internals of jsdom, so it is replaced with one that flushes microtasks after each listener
- External sites, and the CSS and images of a `document` created by a test, are not loaded, as in jsdom
- The settings match a production build (`NODE_ENV=production`, stable channel)

## Checking with apps

The same app runs on plain React and on the Go version. The same operations are performed in Chromium, and the results must match.

    node e2e/build.mjs && python3 e2e/test.py

| Scenario | What it covers |
|---|---|
| portal | A portal to `document.body`, and how clicks inside it propagate |
| title | `<title>` inside a component |
| events | Mouse, pointer, touch, wheel, scroll, keys, focus, clipboard, drag, animation, loading |
| form | Controlled inputs, checkboxes, radios, selects, and `FormData` for each submit button |
| list | Reordering, removal, SVG, focus through `ref`, listeners on `window` |
| layout | Values such as `getBoundingClientRect`, `offsetWidth`, `scrollHeight` and `getComputedStyle` |
| todo | The TODO app written in JSX compared with the same app written in Go |

Not checked: behavior during Japanese IME composition, the playback state of video and audio, and browsers other than Chromium.

## How to run

The React checkout needs dependencies such as jest and Babel installed at the versions in `yarn.lock` (normally with `yarn install`).

    git clone --depth 1 --branch v19.3.1 https://github.com/react/react ../../react
    node conformance/pack.mjs ../../react                    # Convert. With --base, rebuild only the base
    python3 conformance/run.py                               # All tests. About 10 minutes on 2 cores
    python3 conformance/run.py -v -run ReactDOMInput         # Filter, and show the details of failures
    python3 conformance/run.py -plain                        # Plain React. About 1 minute
    python3 conformance/run.py -expect conformance/passing.txt

With the last command, the exit code is 1 if a test that used to pass fails. When more tests pass, update the list with `-write conformance/passing.txt`.
