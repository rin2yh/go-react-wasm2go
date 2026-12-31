# API rules

Rules that the names and types alone do not tell you. For examples, see [`react/example_test.go`](../react/example_test.go).

## react

| Name | Rules |
|---|---|
| `Node` | A value that can be rendered: nil, a string, a number, an `*Element`, or a slice of these |
| `CreateElement` | Creates an element from a tag or from a component, which is a Go function. Pass `Props` to tags and to components that take no props, and a value of the matching type to components that take props. When there are none, write `Props{}` instead of `nil`. The type is inferred from the value, so pass one of the right type: `1.0` for `float64`, `react.Node("x")` for `Node`, `[]string(nil)` for an empty slice. Only tags accept `children`. Each function is a separate component |
| `Ctx` | The render in progress. A component receives it as its first argument and passes it to every hook. Use it only until the component returns: do not keep it in a variable or use it in an effect, a handler or a goroutine |
| `Props` | Props of an HTML element. The names are the same as in React (`className`, `onClick` and so on). For a component that takes no props, only `key` is allowed |
| `Element.Key` | Sets the key that identifies an element when elements are reordered |
| `Memo`, `CreateContext` | Store the result in a package variable |
| `ErrorBoundary` | Catches panics and JS exceptions raised inside it. Use `errors.Is` to check for the original `error` |
| `Deps` | Values compared with the previous render. nil runs every time, and an empty list runs only the first time |
| `Setter` from `UseState`, dispatch from `UseReducer` | Can be called from any goroutine. They stay the same between renders, so they can be passed directly to a component wrapped in `Memo`. Calls made after the component leaves the screen are ignored |
| `Setter.Update` | Computes the next value from the latest one |
| `UseEffect` | Runs after the screen is updated. The returned function is the cleanup. Return nil if there is none |
| `UseCallback` | Returns the same function until `Deps` change |
| `Ref` | Changing it does not trigger a render |
| `NodeRef` | Get one from `UseNodeRef`, and pass it as the `ref` prop. `Node` returns the DOM element while it is on the screen, and nil otherwise |
| `Event` | Valid only inside the handler |
| `Object` | A reference to a JS value. It is released when Go no longer refers to it |
| `Object.Get` | Follows properties. Returns nil if one along the way is undefined. Numbers become `float64`, objects `*Object`, and arrays `[]any` |

When values are compared with the previous ones, numbers and strings are compared by content, pointers, slices, maps and functions by what they point to, and structs field by field.

`NewRuntime`, `Link` and `Runtime` are for `browser` and `server`. Apps do not use them.

## tag

There is one function per HTML tag, such as `tag.Div` and `tag.Button`, that calls `CreateElement`.

- If the first argument is `react.Props` or the struct of a tag such as `tag.ButtonProps`, it becomes the props, and everything else becomes children. When there are no props, leave out `Props{}`, as in `tag.Div("x")`
- Every tag has a struct named after it, such as `tag.ButtonProps` for `tag.Button`. Its fields are the props that React's types (`@types/react`) allow on that tag, with the first letter in upper case: `ClassName`, `OnClick`, `AriaLabel`. `id` is `ID`
- The props shared by all tags are in the embedded `tag.HTMLAttributes`. Write them directly, as in `tag.ButtonProps{ClassName: "a", Type: "submit"}`
- A field left at `""`, `false` or `nil` is not passed. Fields where `0`, `false` or `""` means something, such as `TabIndex`, `Checked`, `Value` and `Alt`, are `any`, and only `nil` leaves them out. To pass `""` or `false` in another field, use `Attrs`
- `Key` and `Ref` are `key` and `ref`. `Attrs` takes a `react.Props` for the names that have no field, such as `data-*`. A field wins over the same name in `Attrs`
- A struct is slower to pass than `react.Props`: about 10 µs per element instead of 2. Use `react.Props` for rows rendered by the thousand
- Event handlers are `func(*react.Event)`. The `...Capture` handlers have no field
- Use `react.CreateElement` for your own components, SVG and custom elements

## browser

- `Render`: renders into the element with the given `id`. It does not return, so call it at the end of `main`
- `Mount`: renders and returns. However many times it is called on one page, the same React is used
- `Hydrate`: takes over the HTML that `server` rendered into the element, keeping its elements. Pass the same node as on the server. It does not return. When the element is empty, it renders as `Render` does
- `MountHydrated`: the same as `Hydrate`, but returns
- Input made before the wasm starts is not passed to the components
- `ValueOf`: the `syscall/js` value of a `*react.Object`, for drawing on a canvas or passing an element to a library loaded in the page. `nil` gives `js.Null()`, so `browser.ValueOf(ref.Node())` is null while the element is not on the screen. Call it where `Object.Call` is allowed, such as in an effect or a handler. See [`ExampleValueOf`](../browser/react_test.go)
- `Run`, `RunConformance`: run converted JS. Apps do not use them

## server

For programs that run outside the browser. Importing it adds about 28 MB to the binary.

- `RenderToString`: returns the HTML of the first render. Hooks return their first values, and effects do not run. A panic in a component becomes the error, and `react.ErrorBoundary` does not catch it
- It can be called from any goroutine. Up to `GOMAXPROCS` renders run side by side, and the rest wait. Do not call it from inside a component
- A tree nested several thousand levels deep, or a page too large for the memory of the converted React, becomes the error too. The next render starts again
- `Handler`: answers with `page`, with the HTML in place of `server.Slot` (`<!--goreact-->`). Put the slot directly inside the element that `browser.Hydrate` takes over, with no spaces around it. It panics if the page has no slot. When rendering fails, it logs the error and answers 500
- A node may depend on the request, but must render the same in the browser. Pass what both sides need as props

## cmd/goreact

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
