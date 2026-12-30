# Stop a React test only after confirming that it is stuck

2026-12-30 / Accepted. Decisions about the side that runs the tests of [jsdom and iframes](20261230075402-jsdom-iframe.md) (`dev/e2e/cmd/conformance`)

## Background

Some tests keep waiting for something that never happens. Waiting until the limit for each test (5 minutes) means the whole run never finishes. On the other hand, the converted React is slow, and deciding by time alone would fail tests that are still running.

## Decision

- The page records when the converted JS last ran. A test is considered stuck when that time has not changed, the page has responded more than 10 times, and `-idle` (3 seconds) has passed. A single response may only mean that cleaning up after a long task took time
- A test that exceeds the limit fails. It is skipped, and the rest of the same file runs again
- Even if a test replaces the timers, the Go runtime uses the real ones
- Requests to external sites, and for the CSS and images of a `document` created by a test, get no response. Failing them would raise an `error` event
