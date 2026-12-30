# Compare results with plain React in a real browser

2026-12-29 / Accepted

## Background

React's tests ([React's own tests](20261229125647-react-tests.md)) run entirely inside our own DOM. 97.9% passed, but trying it in a browser showed the following problems.

- Portals to `document.body` and `<title>` inside a component crashed
- Only 8 kinds of events were forwarded, so mouse moves, scrolling and others never arrived

Both were in the part where Go updates the real DOM, which React's tests cannot reach.

## Decision

Run the same app on plain React and on the Go version, perform the same operations in Chromium, and compare the results (`e2e/`). Expected values are not written by hand. The result of plain React is taken as correct.

CI runs React's tests, this test and a clean build for every pull request.

## Results

- When DOM updates or event forwarding change, differences from React show up immediately
- Frequent events such as mouse moves are forwarded too. Each takes about 2 ms (`e2e/App.jsx`, headless Chromium)
