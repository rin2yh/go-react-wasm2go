# The goreact command

For the rules of the Go packages, see their documentation on pkg.go.dev: [`react`](https://pkg.go.dev/github.com/rin2yh/goreact/react), [`tag`](https://pkg.go.dev/github.com/rin2yh/goreact/tag), [`browser`](https://pkg.go.dev/github.com/rin2yh/goreact/browser?GOOS=js&GOARCH=wasm) and [`server`](https://pkg.go.dev/github.com/rin2yh/goreact/server).

    goreact dev [-addr localhost:8080] [package]
    goreact build [-o dist] [package]
    goreact fmt [file or directory...]
    goreact vet [package...]

- `fmt` puts the props and each child on their own lines when an element contains another element or spans several lines, and prints the names of the files it changed. Three or more props, or two with a function written in place, go one per line. The rest is the same as `gofmt`, which never changes the output
- `dev` builds every time the page is reloaded. If the build fails, the page shows the error
- `vet` checks how Hooks are called, missing `Deps`, and mistakes in the props and nesting written with `CreateElement` or `tag`, and fails if it finds any. `dev` prints the same results in the terminal on every build
- Add `//nolint:goreact` to a line to make `vet` accept something written on purpose
- `dev` uses the development build of React, which reports wrong prop names and missing `key`s in the browser console. This makes it slower, so measure speed with the output of `build`
- Files in `public/` inside the package are served too
- `public/index.html`, if present, replaces the built-in page. Load `app.js` after the element to render into
