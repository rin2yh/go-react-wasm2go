# Use the development build of React in goreact dev

2026-12-30 / Accepted

## Background

The development build of React reports wrong prop names such as `onclick`, and missing `key`s, in the console. `Props` accepts any name, so we want to use this knowledge. When it was converted as it is, `ErrorBoundary` did not work, and correct UIs also produced warnings.

## Decision

Convert the development build too and place it in `internal/enginedev`. `goreact dev` adds the build tag `goreact_dev`, and `internal/guest` selects which one to use. `goreact build` still uses the production build.

Three changes make the development build work.

- Do not use `console.createTask`. React calls components through it, but the call crosses the browser, so exceptions raised inside do not reach React
- Create elements with `jsxs` when two or more children are listed, and with `jsx` otherwise. React requires `key`s on children passed to `jsx` as an array
- `Box`, which wraps Go values, answers that it has `current`. React checks whether what is passed to `ref` has `current`

The production build uses the same code.

## Trade-offs

- React components do not appear in the async stacks of the developer tools
- Downloading the library takes about 8 MB more (about 61 MB unpacked), and the history grows with every React update
- `goreact dev` is slower than production, and its wasm is larger
- CI also converts and tests the development build, which adds a few minutes

## Alternatives not taken

- Replace it with `-overlay` in `go build`: this avoids distributing a copy, but Go does not allow replacing files in the module cache, so it does not work in users' environments
