---
paths:
  - "dev/e2e/**"
---

# Tests that run a browser

- `dev/e2e` is a separate Go module, to keep the dependencies of the library small. Do not add Playwright to the top module
- To add a story, put one component in a file in `stories/`, list it in `main.jsx`, and add its operations to `scenarios` in `compare.go`. The [ADR](../../docs/adr/20261231142734-stories.md) says what a story is for
- After `test.sh`, serve `dist/` and open `app-plain.html` or `app-go.html` to see the list of stories, or `app-go.html#form` to see one. Pages with `-raw` run the wasm before it is converted to Go, which tells which side a bug is on
- `leak.jsx` removes elements while leaving their listeners attached on purpose
- `todo.jsx` is the same app as `examples/todo`. Change both together. So are `main.jsx` and `main.go` in `dev/features`, which hold the features that need several parts of a page, such as Suspense, transitions, portals and two roots
