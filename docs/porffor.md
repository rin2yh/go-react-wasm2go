# How the conversion works

React 19.3.1, including react-dom, becomes Go functions without a JS engine to interpret it, and is connected to the browser's real DOM. All the converters are existing tools.

    JS -> Porffor -> C -> zig cc -> wasm -> goccy/wasm2go -> Go -> (GOOS=js) wasm

## Files

They are in `dev/convert/` and `browser`.

- `bridge.cjs`: the bridge included in the JS to convert. It presents browser objects as `Proxy` objects, and sends reads, writes and calls to a single function, `host_op`. It writes C directly with `Porffor.c`. Apps and React's own tests use the same one
- `browser`: the other side. It runs `host_op` with `syscall/js`. `react.go` is the way in and out for Go components
- `raw.js`: the same thing written in JS. It runs the wasm before it is converted to Go, to tell which side a bug is on
- `browser/weak.js`: a table that holds browser values weakly. Used by `browser.go` and `raw.js`
- `table.js`: the features of React as numbered functions, for Go components. `runtime.js` adds rendering in the browser and is what `internal/engine` is made from. `server.js` adds rendering to a stream, with `web.js` standing in for the browser features that needs, and is what `internal/engineserver` is made from
- `server/host.go`: the other side when there is no browser. Every global is undefined, except the few that the bridge needs to start and a `console` that discards
- `pack.mjs`: bundles JSX into one JS file. With `globals.mjs`, names that Porffor would connect to its own built-ins (such as `setTimeout`) are changed to refer to the browser's
- `porf.mjs`: calls the Porffor compiler with settings that keep its replacements for Node out
- `c.sh`: rewrites and compiles the generated C (GC, `main`, the memory limit, the check for recursion that is too deep)
- `entry.c`: the entry points that allow repeated calls from outside, and the release of things no longer in use
- `go.sh`: turns the wasm into Go and builds the wasm for the browser

**The GC runs only while no JS is running.** Porffor's GC looks for live values on the C stack, but in wasm, intermediate values are in local variables, where it cannot see them.

## Passing values to and from Go components

`dev/convert/table.js` lists the features of React as numbered functions, and `react` calls them. When a component renders, React calls the Go function instead.

- The tree of elements created in Go is packed into one sequence and passed in a single call (`writer` in `react/value.go`, `next` in `bridge.cjs`), rather than going back and forth for each value
- Go values are numbered, and JS sees them as opaque boxes. When the JS GC removes a box, the Go value is released too
- JS values held by Go remain until Go releases them
- However many times you render on a page, the same React is used
- Equal Go values get the same box, so React's own comparisons for deps and memo work unchanged
- The setter in `table.js` is created once, on the first render, and the same one is returned after that. It holds React's setter through a weak reference. A strong one would form the cycle "fiber → box → Go → fiber", which remains after unmounting

## Passing values to and from the browser

The rules in `bridge.cjs`.

- Functions and errors are passed as the same object, and other objects as copies. When one comes back, it becomes the original object again. Arrays are received as copies
- The numbers of errors that were passed are forgotten at every GC
- `put` accepts only values that went through `ready`. Checking this with `instanceof` would ask the outside for the prototype, so it is decided by whether the value has a number
- There is only one buffer (`host_buf`), so more than 28 arguments are passed as an array. The number of that array is released after the next GC
- `dispatch` is the entry point for calling functions from outside. The buffer holds `this` and the arguments, and the result is returned in slot 0
- Only symbols that the browser also has, such as `Symbol.iterator`, are passed
- Properties starting with `_` stay in JS. New global variables, and writes to objects whose prototype is a browser object, also stay in JS
- During `addEventListener`, the target element is remembered, so that a listener can be released together with its element. `addEventListener` itself is kept so that its number does not change
- Even if a test replaces `WeakMap.prototype.set` or similar, the tables inside the bridge use the originals
- React recognizes recursion that is too deep by the message `Maximum call stack size exceeded`
- Functions created with `js(...)` are stored in variables one by one, so that they do not receive a `this`
- `__asUser` treats events that occur inside it like user actions, and flushes microtasks after each listener. `__uncaught` exists only in tests for the Node environment

## Releasing things no longer in use

The JS GC and the browser's GC cannot see into each other. When a listener on an element refers to that element, the cycle spans both, and neither can collect it.

- Normally, only the numbers of elements that JS no longer uses are released. Elements that have listeners or information starting with `_` (React's marks) are kept
- When the count reaches twice the previous one, everything except what JS uses and what is on the screen is copied to the browser together with its references (`dev/convert/entry.c`, `browser/weak.js`). The browser's GC can then see the whole cycle
- Listeners keep working on elements that are not on the screen while the browser uses them, such as images being loaded

The table shows 360 rounds of adding and removing 20 pairs of inputs and images (`dev/e2e/leak_test.go`). With a leak, about 12,000 elements would be added every 60 rounds.

| | Remaining elements |
|---|---:|
| Plain React | 160 |
| Porffor version | 200 to 2,500 |

The number goes up and down, because elements remain until the GC runs.

- `weak.js` gathers connected elements into a "group". A group stays while any of its owners (`ownerObjects`) is alive. References between groups are listed in `edges`
- `find` returns the number for a copy, and otherwise the list of things to hold strongly again. `restore` holds all the groups again, and puts the numbers of groups that are already gone in `dead`
- `tree` returns 0 for an element on the screen, a number of 1 or more for a tree that is not on the screen, and -1 for anything that is not an element. Inspecting `Node.prototype` or the `window` of another site throws an exception, so they count as 0
- The table of `WeakRef`s is not kept in Go. Go places small values two at a time in the same spot, so anything next to a long-lived value would stay with it
- Porffor's GC treats values on the C stack as possible references. Old values were sometimes mistaken for references and everything was kept, so it no longer looks there

## Limitations

- Part of the bridge uses `new Function`. It does not run on pages whose CSP forbids `unsafe-eval`
- `Promise.prototype.then` in Porffor silently ignores a `Proxy`. Browser functions are presented as `Proxy` objects, so `callable` in `bridge.cjs` wraps them in plain functions. The same applies to getters and `Symbol.iterator`. This does not help where the value is known to be a `Promise` at conversion time, as in `Promise.resolve(1).then(browserFunction)`

## Pitfalls

- Names such as `setTimeout` are replaced with implementations for Node. `porf.mjs` empties the replacement table before the call. So that tests can replace them, `globals.mjs` makes every use look at the global variable
- `mmap` in wasi-libc is built on `malloc` and uses twice the space. `wasi.h` grows the wasm memory directly
- The string `"resize"` pulls in Node's terminal handling (libuv). `clean` in `globals.mjs` changes how it is written
- Within `Porffor.c`, only the parts that begin with a function definition are placed at the top of the C file
- With `-O0`, compiling did not finish in 100 seconds. With `-O1`, it takes about 50 seconds

## React Compiler

`compiler/` is a Go module of its own that holds React Compiler, converted the same way. Nothing else in goreact uses it yet ([ADR](adr/20270102180014-compiler-module.md)).

    c := compiler.New()
    code, err := c.Compile("app.jsx", source, compiler.Options{"target": "18"})

- `dev/convert/compiler/compile.js` is what gets converted: Babel with `babel-plugin-react-compiler` as its only plugin. `pack.mjs` bundles it, with the stand-ins in `node/` for the parts of Node.js that Babel loads
- `dev/convert/compiler/bridge.cjs` and `entry.c` take the place of `bridge.cjs` and `entry.c`. The file name, the code and the options go in as UTF-16 in wasm memory, and the generated code or the text of the error comes back the same way. There is no `host_op`
- `dev/convert/compiler/test.sh` compares the result with the plugin running in Node, on React Compiler's own test inputs
