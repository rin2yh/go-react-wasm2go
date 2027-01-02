# Coming from React

How to write in Go what you write in JSX. The behavior is that of React, because the real React runs it. For the details of each name, see the documentation of [`react`](https://pkg.go.dev/github.com/rin2yh/goreact/react) and [`tag`](https://pkg.go.dev/github.com/rin2yh/goreact/tag).

## Components and props

```jsx
function Greeting({ name }) {
  return <p className="hello">Hello, {name}</p>;
}

<Greeting name="Gopher" />
```

```go
type GreetingProps struct{ Name string }

var Greeting = react.Component(func(c *react.Ctx, p GreetingProps) react.Node {
	return tag.P(tag.PProps{ClassName: "hello"}, "Hello, ", p.Name)
})

react.CreateElement(Greeting, GreetingProps{Name: "Gopher"})
```

- Make a component with `react.Component`, and keep it in a package variable. `react.CreateElement` accepts nothing else as a component
- The function takes a `*react.Ctx`, and then one value of any type as its props, or nothing. For one that takes nothing, pass `react.Props{}`
- Create elements of your own components with `react.CreateElement`, and HTML elements with `tag`. Calling `Greeting(c, ...)` directly makes it part of the caller, as in React
- React shows a component under the place of its function, such as `app.go:12`. To name it, call `react.SetDisplayName(Greeting, "Greeting")` in an `init` function
- Hooks are methods of the `*react.Ctx` of the component: `c.UseState(0)`. A custom hook takes it as its first argument: `func useToggle(c *react.Ctx) (bool, func())`
- `children` can be passed only to HTML elements. To let a component take them, add a field of type `react.Node` to its props

## State and events

```jsx
const [text, setText] = useState("");
return <input value={text} onChange={(e) => setText(e.target.value)} />;
```

```go
text, setText := c.UseState("")
return tag.Input(tag.InputProps{
	Value:    text,
	OnChange: func(e *react.Event) { setText.Set(e.Value()) },
})
```

`setN((n) => n + 1)` is `setN.Update(func(n int) int { return n + 1 })`.

## Conditions and lists

```jsx
return (
  <>
    {items.length === 0 && <p>Empty</p>}
    <ul>{items.map((item) => <li key={item.id}>{item.name}</li>)}</ul>
  </>
);
```

```go
var empty react.Node
if len(items) == 0 {
	empty = tag.P("Empty")
}
var rows []react.Node
for _, item := range items {
	rows = append(rows, tag.Li(tag.LiProps{Key: item.ID}, item.Name))
}
return react.Fragment(empty, tag.Ul(rows))
```

A `nil` node shows nothing, as `null` does in React.

For your own components, set the key with `react.CreateElement(...).Key(item.ID)`.

## Effects

```jsx
useEffect(() => {
  const id = setInterval(tick, 1000);
  return () => clearInterval(id);
}, []);
```

```go
c.UseEffect(func() func() {
	ctx, cancel := context.WithCancel(context.Background())
	go tick(ctx)
	return cancel
}, react.Deps{})
```

- `react.Deps{}` is `[]`, and `nil` is leaving out the second argument
- Goroutines take the place of timers and promises. A `Setter` can be called from any goroutine

## Waiting for data

```jsx
function Article({ promise }) {
  return <p>{use(promise)}</p>;
}

const [promise, setPromise] = useState(first);
const [pending, startTransition] = useTransition();
return (
  <>
    <button disabled={pending} onClick={() => startTransition(() => setPromise(fetchArticle()))}>Next</button>
    <Suspense fallback={<p>Loading</p>}><Article promise={promise} /></Suspense>
  </>
);
```

```go
type ArticleProps struct{ Promise *react.Promise[string] }

var Article = react.Component(func(c *react.Ctx, p ArticleProps) react.Node {
	return tag.P(c.Use(p.Promise))
})

promise, setPromise := c.UseState(first)
pending, start := c.UseTransition()
next := func(*react.Event) {
	start(func() { setPromise.Set(react.NewPromise(fetchArticle)) })
}
return react.Fragment(
	tag.Button(tag.ButtonProps{Disabled: pending, OnClick: next}, "Next"),
	react.Suspense(tag.P("Loading"), react.CreateElement(Article, ArticleProps{promise})),
)
```

- `fetchArticle` is a `func() (string, error)`. It runs in a goroutine, so it can block. The error reaches `react.ErrorBoundary`
- As in React, do not create the promise in the component that reads it. Each attempt to render would start again
- The function passed to `start` only changes states, and cannot wait as an `async` one does in React

## Names

`c` is the `*react.Ctx` of the component.

| React | goreact |
|---|---|
| `createRoot(document.getElementById("root")).render(<App />)` | `browser.Render("root", react.CreateElement(App, react.Props{}))` |
| `<>...</>` | `react.Fragment(...)` |
| `useState`, `useReducer` | `c.UseState`, `c.UseReducer` |
| `useEffect`, `useLayoutEffect` | `c.UseEffect`, `c.UseLayoutEffect` |
| `useMemo`, `useCallback` | `c.UseMemo`, `c.UseCallback` |
| `memo(Row)` | `react.Memo(Row)`, which memoizes `Row` itself and returns it |
| `Row.displayName = "Row"` | `react.SetDisplayName(Row, "Row")` |
| `useRef` for a value | `c.UseRef` |
| `useRef` for a DOM element | `c.UseNodeRef`, passed as `Ref` in the props of a tag |
| `useId` | `c.UseID` |
| `useTransition`, `useDeferredValue` | `c.UseTransition`, `c.UseDeferredValue` |
| `useSyncExternalStore` | `c.UseSyncExternalStore`, with `nil` to leave out the last argument |
| `<Suspense fallback={f}>...</Suspense>` | `react.Suspense(f, ...)` |
| `use(promise)`, `use(Theme)` | `c.Use(promise)`, `c.Use(Theme)` |
| `new Promise(...)` | `react.NewPromise(f)` |
| `createPortal(x, document.getElementById("dialogs"))` | `react.CreatePortal(x, "dialogs")` |
| `createContext`, `useContext` | `react.CreateContext`, `c.UseContext` |
| `<Theme value={v}>...</Theme>` | `Theme.Provider(v, ...)` |
| A class with `getDerivedStateFromError` | `react.ErrorBoundary(fallback, ...)` |
| ESLint's `rules-of-hooks` and `exhaustive-deps` | `goreact vet` |

For what is still missing, see [what works and what does not yet](index.md#what-works-and-what-does-not-yet).
