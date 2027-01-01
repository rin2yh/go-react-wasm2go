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

func Greeting(c *react.Ctx, p GreetingProps) react.Node {
	return tag.P(tag.PProps{ClassName: "hello"}, "Hello, ", p.Name)
}

react.CreateElement(Greeting, GreetingProps{Name: "Gopher"})
```

- Create your own components with `react.CreateElement`, and HTML elements with `tag`. Calling `Greeting(c, ...)` directly makes it part of the caller, as in React
- A component takes a `*react.Ctx`, and then one value of any type as its props, or nothing. For one that takes nothing, pass `react.Props{}`
- Every hook takes the `*react.Ctx` of the component as its first argument. A custom hook takes it too, and passes it on: `func useToggle(c *react.Ctx) (bool, func())`
- `children` can be passed only to HTML elements. To let a component take them, add a field of type `react.Node` to its props

## State and events

```jsx
const [text, setText] = useState("");
return <input value={text} onChange={(e) => setText(e.target.value)} />;
```

```go
text, setText := react.UseState(c, "")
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
react.UseEffect(c, func() func() {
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

func Article(c *react.Ctx, p ArticleProps) react.Node {
	return tag.P(react.Use(c, p.Promise))
}

promise, setPromise := react.UseState(c, first)
pending, start := react.UseTransition(c)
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

| React | goreact |
|---|---|
| `createRoot(document.getElementById("root")).render(<App />)` | `browser.Render("root", react.CreateElement(App, react.Props{}))` |
| `<>...</>` | `react.Fragment(...)` |
| `useState`, `useReducer` | `react.UseState`, `react.UseReducer` |
| `useEffect`, `useLayoutEffect` | `react.UseEffect`, `react.UseLayoutEffect` |
| `useMemo`, `useCallback`, `memo` | `react.UseMemo`, `react.UseCallback`, `react.Memo` |
| `useRef` for a value | `react.UseRef` |
| `useRef` for a DOM element | `react.UseNodeRef`, passed as `Ref` in the props of a tag |
| `useId` | `react.UseID` |
| `useTransition`, `useDeferredValue` | `react.UseTransition`, `react.UseDeferredValue` |
| `useSyncExternalStore` | `react.UseSyncExternalStore`, with `nil` to leave out the last argument |
| `<Suspense fallback={f}>...</Suspense>` | `react.Suspense(f, ...)` |
| `use(promise)`, `use(Theme)` | `react.Use(c, promise)`, `react.Use(c, Theme)` |
| `new Promise(...)` | `react.NewPromise(f)` |
| `createPortal(x, document.getElementById("dialogs"))` | `react.CreatePortal(x, "dialogs")` |
| `createContext`, `useContext` | `react.CreateContext`, `react.UseContext` |
| `<Theme value={v}>...</Theme>` | `Theme.Provider(v, ...)` |
| A class with `getDerivedStateFromError` | `react.ErrorBoundary(fallback, ...)` |
| ESLint's `rules-of-hooks` and `exhaustive-deps` | `goreact vet` |

For what is still missing, see the [README](../README.md#what-works-and-what-does-not-yet).
