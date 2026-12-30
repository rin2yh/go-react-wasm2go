# Use plain React on the same Chromium as the baseline for compatibility

2026-12-29 / Accepted. Revises the baseline of [React's own tests](20261229125647-react-tests.md)

## Background

The baseline so far was the tests that passed with Node and jsdom. After switching to the real DOM, some tests fail because their expected values were written for jsdom. For example, jsdom does not show the `!important` of `display: none !important`, which React sets.

## Decision

Run the same tests on V8 in the same Chromium too, without QuickJS (`conformance/run.py -plain`). The goal is to pass every test that plain React passes there.

- Tests that do not use the DOM (55 files) are compared with the results of Node and jsdom, as before
- Differences in the wording of errors raised by the JS engine itself are excluded
- The list of tests that pass is kept in `conformance/passing.txt`, and CI detects regressions

## Results

Bugs in Go can now be told apart from differences in the environment. The current state is in [compatibility](../quickjs/conformance.md).
