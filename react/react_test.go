//go:build js && wasm

package react_test

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"syscall/js"
	"testing"

	"github.com/rin2yh/goreact/browser"
	"github.com/rin2yh/goreact/internal/page"
	"github.com/rin2yh/goreact/react"
)

func render(t *testing.T, f func(*react.Ctx) react.Node) *page.Page {
	t.Helper()
	return page.Mount(t, browser.Mount, react.CreateElement(react.Component(f), react.Props{}))
}

type user struct {
	Name string
	Tags []string
}

type rowProps struct {
	User  user
	Click func()
}

var rowRenders int
var row = react.Memo(react.Component(func(c *react.Ctx, p rowProps) react.Node { rowRenders++; return page.Button("row", p.Click) }))

func TestComponent(t *testing.T) {
	plain := func(c *react.Ctx) react.Node { return nil }
	for _, c := range []struct {
		name string
		make func()
		want string
	}{
		{"not a function", func() { react.Component(1) }, "react: cannot make a component from int. Pass func(*react.Ctx) react.Node, or one that also takes props"},
		{"no Ctx", func() { react.Component(func(int) react.Node { return nil }) }, "react: cannot make a component from func(int) interface {}. Pass func(*react.Ctx) react.Node, or one that also takes props"},
		{"too many arguments", func() { react.Component(func(*react.Ctx, int, int) react.Node { return nil }) }, "react: cannot make a component from func(*react.Ctx, int, int) interface {}. Pass func(*react.Ctx) react.Node, or one that also takes props"},
		{"other result", func() { react.Component(func(*react.Ctx) string { return "" }) }, "react: cannot make a component from func(*react.Ctx) string. Pass func(*react.Ctx) react.Node, or one that also takes props"},
		{"nil function", func() { react.Component[func(*react.Ctx) react.Node](nil) }, "react: cannot make a component from nil. Pass func(*react.Ctx) react.Node, or one that also takes props"},
		{"twice", func() { react.Component(plain); react.Component(plain) }, ""},
		{"Memo twice", func() { react.Memo(react.Memo(react.Component(plain))) }, ""},
		{"Memo of a plain function", func() { react.Memo(func(*react.Ctx) react.Node { return nil }) }, "react: react_test.go:52 is not a component. Create it with react.Component"},
		{"Memo of a number", func() { react.Memo(1) }, "react: int is not a component. Create it with react.Component"},
		{"Memo of a string", func() { react.Memo("row") }, "react: string is not a component. Create it with react.Component"},
		{"Memo of a nil function", func() { react.Memo[func(*react.Ctx) react.Node](nil) }, "react: func(*react.Ctx) interface {} is not a component. Create it with react.Component"},
		{"SetDisplayName of a plain function", func() { react.SetDisplayName(func(*react.Ctx) react.Node { return nil }, "x") }, "react: react_test.go:56 is not a component. Create it with react.Component"},
	} {
		t.Run(c.name, func(t *testing.T) {
			defer func() {
				got, _ := recover().(string)
				page.Want(t, got, c.want)
			}()
			c.make()
		})
	}
}

func TestMemo(t *testing.T) {
	rowRenders = 0
	calls := 0
	p := render(t, func(c *react.Ctx) react.Node {
		n, set := c.UseState(0)
		click := c.UseCallback(func() { calls += n + 1 }, react.Deps{n / 2})
		sum := c.UseMemo(func() int { return n * 10 }, react.Deps{n / 2})
		return react.CreateElement("div", react.Props{}, react.CreateElement("output", react.Props{"id": "out"}, sum), react.CreateElement(row, rowProps{user{Name: "x"}, click}), page.Button("inc", func() { set.Set(n + 1) }))
	})
	p.Click("inc")
	page.Want(t, rowRenders, 1)
	page.Want(t, p.Text("out"), "0")
	p.Click("row")
	page.Want(t, calls, 1)
	p.Click("inc")
	page.Want(t, rowRenders, 2)
	page.Want(t, p.Text("out"), "20")
	p.Click("row")
	page.Want(t, calls, 4)
}

var errBoom = errors.New("boom")

func TestErrorBoundary(t *testing.T) {
	var got error
	child := react.Component(func(c *react.Ctx) react.Node {
		on, set := c.UseState(false)
		if on {
			panic(errBoom)
		}
		return page.Button("break", func() { set.Set(true) })
	})
	p := render(t, func(c *react.Ctx) react.Node {
		n, set := c.UseState(0)
		return react.CreateElement("div", react.Props{}, page.Button("inc", func() { set.Set(n + 1) }), react.CreateElement("output", react.Props{"id": "n"}, n),
			react.ErrorBoundary(func(err error) react.Node {
				got = err
				return react.CreateElement("p", react.Props{"id": "err"}, err.Error())
			}, react.CreateElement(child, react.Props{})))
	})
	p.Click("break")
	page.Want(t, p.Text("err"), "boom")
	page.Want(t, errors.Is(got, errBoom), true)
	p.Click("inc")
	page.Want(t, p.Text("n"), "1")
}

type dispatchProps struct {
	Set      react.Setter[int]
	Pick     func(int)
	Dispatch func(int)
}

var dispatchRenders int
var dispatchRow = react.Memo(react.Component(func(c *react.Ctx, p dispatchProps) react.Node { dispatchRenders++; return nil }))

func TestEvent_Value(t *testing.T) {
	const s = "aあ😀é"
	var got string
	p := render(t, func(c *react.Ctx) react.Node {
		text, set := c.UseState("")
		return react.CreateElement("div", react.Props{}, react.CreateElement("input", react.Props{"id": "in", "defaultValue": s, "onClick": func(e *react.Event) { got = e.Value(); set.Set(got + "!") }}),
			react.CreateElement("output", react.Props{"id": "out", "title": s}, text))
	})
	p.Click("in")
	page.Want(t, got, s)
	page.Want(t, p.Text("out"), s+"!")
	page.Want(t, p.ID("out").Get("title").String(), s)
}

func TestEvent_PreventDefault(t *testing.T) {
	var log []string
	p := render(t, func(c *react.Ctx) react.Node {
		return react.CreateElement("div", react.Props{"onClick": func() { log = append(log, "outer") }},
			react.CreateElement("input", react.Props{"id": "check", "type": "checkbox", "onChange": func(e *react.Event) { log = append(log, fmt.Sprint(e.Checked())) }}),
			react.CreateElement("input", react.Props{"id": "key", "onKeyDown": func(e *react.Event) { log = append(log, e.Key()); e.PreventDefault() }}),
			page.Button("stop", func(e *react.Event) { log = append(log, "inner"); e.StopPropagation() }))
	})
	p.Click("check")
	p.Click("stop")
	ev := js.Global().Get("KeyboardEvent").New("keydown", map[string]any{"key": "Enter", "bubbles": true, "cancelable": true})
	page.Want(t, p.ID("key").Call("dispatchEvent", ev).Bool(), false)
	page.Want(t, strings.Join(log, ","), "outer,true,inner,Enter")
}

var theme = react.CreateContext("default")

func TestCtx_UseContext(t *testing.T) {
	label := react.Component(func(c *react.Ctx) react.Node { return react.CreateElement("i", react.Props{}, c.UseContext(theme)) })
	p := render(t, func(c *react.Ctx) react.Node {
		v, set := c.UseState("outer")
		return react.CreateElement("div", react.Props{}, page.Button("change", func() { set.Set("changed") }), react.CreateElement("output", react.Props{"id": "out"},
			react.CreateElement(label, react.Props{}), theme.Provider(v, react.CreateElement(label, react.Props{}), theme.Provider("inner", react.CreateElement(label, react.Props{})))))
	})
	page.Want(t, p.Text("out"), "defaultouterinner")
	p.Click("change")
	page.Want(t, p.Text("out"), "defaultchangedinner")
}

func TestNodeRef_Focus(t *testing.T) {
	var ref *react.NodeRef
	var gone bool
	p := render(t, func(c *react.Ctx) react.Node {
		show, set := c.UseState(true)
		ref = c.UseNodeRef()
		var in react.Node
		if show {
			in = react.CreateElement("input", react.Props{"id": "in", "ref": ref})
		}
		return react.CreateElement("div", react.Props{}, in, page.Button("focus", func() { ref.Focus() }),
			page.Button("hide", func() { set.Set(false) }), page.Button("check", func() { ref.Focus(); gone = ref.Node() == nil }))
	})
	p.Click("focus")
	page.Want(t, js.Global().Get("document").Get("activeElement").Equal(p.ID("in")), true)
	p.Click("hide")
	p.Click("check")
	page.Want(t, gone, true)
}

func TestElement_Key(t *testing.T) {
	p := render(t, func(c *react.Ctx) react.Node {
		keys, set := c.UseState([]string{"a", "b"})
		var items []react.Node
		for _, k := range keys {
			items = append(items, react.CreateElement("i", react.Props{"key": k, "id": k}), react.CreateElement("b", react.Props{"id": "k" + k}).Key("k"+k))
		}
		return react.CreateElement("div", react.Props{}, items, page.Button("swap", func() { set.Set([]string{"b", "a"}) }))
	})
	a, ka := p.ID("a"), p.ID("ka")
	p.Click("swap")
	page.Want(t, p.ID("a").Equal(a), true)
	page.Want(t, p.ID("ka").Equal(ka), true)
	page.Want(t, p.Root.Get("firstChild").Get("firstChild").Get("id").String(), "b")
}

func TestCtx_UseState(t *testing.T) {
	t.Run("the same value does not render", func(t *testing.T) {
		renders := 0
		tags := []string{"a"}
		p := render(t, func(c *react.Ctx) react.Node {
			renders++
			u, set := c.UseState(user{"x", tags})
			return react.CreateElement("div", react.Props{}, react.CreateElement("output", react.Props{"id": "out"}, u.Name, len(u.Tags)),
				page.Button("same", func() { set.Set(user{"x", tags}) }),
				page.Button("other", func() { set.Set(user{"y", tags}) }),
				page.Button("twice", func() {
					for range 2 {
						set.Update(func(u user) user { u.Name += "!"; return u })
					}
				}))
		})
		p.Click("same")
		page.Want(t, renders, 1)
		p.Click("other")
		page.Want(t, renders, 2)
		page.Want(t, p.Text("out"), "y1")
		p.Click("twice")
		page.Want(t, renders, 3)
		page.Want(t, p.Text("out"), "y!!1")
	})
	t.Run("change from a goroutine", func(t *testing.T) {
		var set react.Setter[int]
		p := render(t, func(c *react.Ctx) react.Node {
			n, s := c.UseState(0)
			set = s
			return react.CreateElement("output", react.Props{"id": "out"}, n)
		})
		var wg sync.WaitGroup
		for range 100 {
			wg.Go(func() { set.Update(func(n int) int { return n + 1 }) })
		}
		wg.Wait()
		p.WaitUntil(func() bool { return p.Text("out") == "100" })
	})
}

func TestSuspense(t *testing.T) {
	release := make(chan string)
	first := react.NewPromise(func() (string, error) { return "first", nil })
	p := render(t, func(c *react.Ctx) react.Node {
		from, set := c.UseState(first)
		return react.CreateElement("div", react.Props{}, page.Button("next", func() {
			set.Set(react.NewPromise(func() (string, error) { return <-release, nil }))
		}), react.Suspense(react.CreateElement("i", react.Props{"id": "wait"}, "wait"), react.CreateElement(read, readProps{from})))
	})
	p.WaitUntil(func() bool { return strings.HasSuffix(p.Root.Get("textContent").String(), "first") })
	p.Click("next")
	p.WaitUntil(func() bool { return p.Has("wait") })
	page.Want(t, p.ID("out").Get("style").Get("display").String(), "none")
	release <- "second"
	p.WaitUntil(func() bool { return !p.Has("wait") })
	page.Want(t, p.Text("out"), "second")
}

func TestCreatePortal(t *testing.T) {
	body := js.Global().Get("document").Get("body")
	t.Run("into an element found by its id", func(t *testing.T) {
		target := js.Global().Get("document").Call("createElement", "div")
		target.Set("id", "dialogs")
		body.Call("append", target)
		defer target.Call("remove")
		clicks := 0
		p := render(t, func(c *react.Ctx) react.Node {
			on, set := c.UseState(true)
			var dialog react.Node
			if on {
				dialog = react.CreatePortal(theme.Provider("inner", react.CreateElement(react.Component(func(c *react.Ctx) react.Node {
					return page.Button("close", func() { set.Set(false) })
				}), react.Props{}), c.UseContext(theme)), "dialogs")
			}
			return react.CreateElement("div", react.Props{"id": "app", "onClick": func() { clicks++ }}, "app", dialog)
		})
		page.Want(t, p.Text("app"), "app")
		page.Want(t, target.Get("textContent").String(), "default")
		target.Get("firstChild").Call("click")
		page.Settle()
		page.Want(t, clicks, 1)
		page.Want(t, target.Get("childNodes").Length(), 0)
	})
	t.Run("into the element of a ref", func(t *testing.T) {
		p := render(t, func(c *react.Ctx) react.Node {
			ref := c.UseNodeRef()
			at, set := c.UseState[*react.Object](nil)
			c.UseLayoutEffect(func() func() { set.Set(ref.Node()); return nil }, react.Deps{})
			var inside react.Node
			if at != nil {
				inside = react.CreatePortal("inside", at)
			}
			return react.Fragment(react.CreateElement("b", react.Props{"id": "at", "ref": ref}), inside)
		})
		p.WaitUntil(func() bool { return p.Text("at") == "inside" })
	})
	t.Run("an element that is not there", func(t *testing.T) {
		tests := []struct {
			name   string
			portal *react.Element
		}{
			{"id", react.CreatePortal("x", "nowhere")},
			{"element", react.CreatePortal[*react.Object]("x", nil)},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				p := render(t, func(*react.Ctx) react.Node {
					return react.ErrorBoundary(func(err error) react.Node { return err.Error() }, tt.portal)
				})
				got := p.Root.Get("textContent").String()
				page.Want(t, strings.Contains(got, "react.dev/errors/299") || strings.Contains(got, "Target container is not a DOM element"), true)
			})
		}
	})
}

func TestCtx_UseTransition(t *testing.T) {
	t.Run("keeps the screen until the next one is ready", func(t *testing.T) {
		release := make(chan string)
		first := react.NewPromise(func() (string, error) { return "first", nil })
		p := render(t, func(c *react.Ctx) react.Node {
			pending, start := c.UseTransition()
			from, set := c.UseState(first)
			n, setN := c.UseState(0)
			return react.CreateElement("div", react.Props{}, react.CreateElement("i", react.Props{"id": "state"}, fmt.Sprintf("%t%d", pending, n)),
				page.Button("urgent", func() { setN.Set(n + 1) }),
				page.Button("next", func() {
					start(func() { set.Set(react.NewPromise(func() (string, error) { return <-release, nil })) })
				}),
				react.Suspense(react.CreateElement("i", react.Props{"id": "wait"}), react.CreateElement(read, readProps{from})))
		})
		p.WaitUntil(func() bool { return p.Has("out") })
		page.Want(t, p.Text("state"), "false0")
		p.Click("next")
		p.WaitUntil(func() bool { return p.Text("state") == "true0" })
		p.Click("urgent")
		page.Want(t, p.Text("state"), "true1")
		page.Want(t, p.Text("out"), "first")
		page.Want(t, p.Has("wait"), false)
		release <- "second"
		p.WaitUntil(func() bool { return p.Text("state") == "false1" })
		page.Want(t, p.Text("out"), "second")
	})
	t.Run("a start kept by a component that left still runs", func(t *testing.T) {
		var start func(func())
		child := react.Component(func(c *react.Ctx) react.Node { _, start = c.UseTransition(); return "child" })
		var set react.Setter[int]
		p := render(t, func(c *react.Ctx) react.Node {
			n, s := c.UseState(0)
			set = s
			var inside react.Node
			if n == 0 {
				inside = react.CreateElement(child, react.Props{})
			}
			return react.CreateElement("output", react.Props{"id": "out"}, n, inside)
		})
		set.Set(1)
		p.WaitUntil(func() bool { return p.Text("out") == "1" })
		go start(func() { set.Set(2) })
		p.WaitUntil(func() bool { return p.Text("out") == "2" })
	})
}

func TestCtx_UseDeferredValue(t *testing.T) {
	var log []string
	p := render(t, func(c *react.Ctx) react.Node {
		u, set := c.UseState(user{"a", []string{"x"}})
		old := c.UseDeferredValue(u)
		log = append(log, u.Name+old.Name)
		return react.CreateElement("div", react.Props{}, react.CreateElement("output", react.Props{"id": "out"}, old.Name), page.Button("go", func() { set.Set(user{"b", nil}) }))
	})
	p.Click("go")
	p.WaitUntil(func() bool { return p.Text("out") == "b" })
	page.Want(t, strings.Join(log, ","), "aa,ba,bb")
}

type store struct {
	mu        sync.Mutex
	value     user
	listeners map[int]func()
	added     int
}

func (s *store) subscribe(onChange func()) func() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.added++
	id := s.added
	s.listeners[id] = onChange
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.listeners, id)
	}
}

func (s *store) get() user {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.value
}

func (s *store) set(v user) {
	s.mu.Lock()
	s.value = v
	listeners := slices.Collect(maps.Values(s.listeners))
	s.mu.Unlock()
	for _, f := range listeners {
		f()
	}
}

func TestCtx_UseSyncExternalStore(t *testing.T) {
	s := &store{value: user{"a", []string{"x"}}, listeners: map[int]func(){}}
	subscribe := s.subscribe
	renders := 0
	child := react.Component(func(c *react.Ctx) react.Node {
		renders++
		return react.CreateElement("output", react.Props{"id": "out"}, c.UseSyncExternalStore(subscribe, s.get, nil).Name)
	})
	p := render(t, func(c *react.Ctx) react.Node {
		on, set := c.UseState(true)
		var inside react.Node
		if on {
			inside = react.CreateElement(child, react.Props{})
		}
		return react.CreateElement("div", react.Props{}, inside, page.Button("hide", func() { set.Set(false) }))
	})
	page.Want(t, p.Text("out"), "a")
	s.set(s.get())
	page.Settle()
	page.Want(t, renders, 1)
	go s.set(user{"b", nil})
	p.WaitUntil(func() bool { return p.Text("out") == "b" })
	page.Want(t, renders, 2)
	page.Want(t, s.added, 1)
	p.Click("hide")
	page.Want(t, len(s.listeners), 0)
}

func TestCtx_UseReducer(t *testing.T) {
	t.Run("consecutive calls", func(t *testing.T) {
		p := render(t, func(c *react.Ctx) react.Node {
			s, dispatch := c.UseReducer(func(s string, n int) string { return s + fmt.Sprint(n) }, "s")
			return react.CreateElement("div", react.Props{}, react.CreateElement("output", react.Props{"id": "out"}, s), page.Button("go", func() { dispatch(1); dispatch(2) }))
		})
		p.Click("go")
		page.Want(t, p.Text("out"), "s12")
	})
	t.Run("dispatch and Setter stay the same", func(t *testing.T) {
		dispatchRenders = 0
		p := render(t, func(c *react.Ctx) react.Node {
			n, set := c.UseState(0)
			_, dispatch := c.UseReducer(func(s, a int) int { return s + a }, 0)
			return react.CreateElement("div", react.Props{}, react.CreateElement(dispatchRow, dispatchProps{set, set.Set, dispatch}), page.Button("inc", func() { set.Set(n + 1); dispatch(1) }))
		})
		for range 3 {
			p.Click("inc")
		}
		page.Want(t, dispatchRenders, 1)
	})
}

func TestCtx_UseEffect(t *testing.T) {
	var log []string
	p := render(t, func(c *react.Ctx) react.Node {
		n, set := c.UseState(0)
		count := c.UseRef(0)
		count.Current++
		node := c.UseNodeRef()
		c.UseLayoutEffect(func() func() {
			log = append(log, fmt.Sprintf("layout%d %v", n, node.Node().Get("nodeName")))
			return func() { log = append(log, fmt.Sprintf("-layout%d", n)) }
		}, react.Deps{n})
		c.UseEffect(func() func() { log = append(log, fmt.Sprintf("effect%d", n)); return nil }, react.Deps{n})
		c.UseEffect(func() func() { log = append(log, "once"); return nil }, react.Deps{})
		return react.CreateElement("div", react.Props{"ref": node}, react.CreateElement("output", react.Props{"id": "out"}, count.Current), page.Button("inc", func() { set.Set(n + 1) }))
	})
	p.Click("inc")
	page.Want(t, strings.Join(log, ","), "layout0 DIV,effect0,once,-layout0,layout1 DIV,effect1")
	page.Want(t, p.Text("out"), "2")
}

func TestFragment(t *testing.T) {
	type kind string
	p := render(t, func(c *react.Ctx) react.Node {
		return react.Fragment(react.CreateElement("i", react.Props{"id": "a", "data-n": 1 << 40, "tabIndex": -1, "style": react.Props{"color": "red"}}, kind("k"), 1.5, nil, false, true, uint8(3)), []*react.Element{react.CreateElement("b", react.Props{"key": 1}), nil})
	})
	page.Want(t, p.Root.Get("innerHTML").String(), `<i data-n="1099511627776" id="a" tabindex="-1" style="color: red;">k1.53</i><b></b>`)
}

func TestCtx_UseID(t *testing.T) {
	var a, b string
	render(t, func(c *react.Ctx) react.Node { a, b = c.UseID(), c.UseID(); return "x" })
	page.Want(t, a != "" && a != b, true)
}

func TestCtx_Version(t *testing.T) {
	var version string
	render(t, func(c *react.Ctx) react.Node { version = c.Version(); return "x" })
	page.Want(t, strings.HasPrefix(version, "19."), true)
}

func TestCreateElement(t *testing.T) {
	plain := react.Component(func(c *react.Ctx) react.Node { return nil })
	typed := react.Component(func(*react.Ctx, int) react.Node { return nil })
	for _, c := range []struct {
		create func() *react.Element
		want   string
	}{
		{func() *react.Element { return react.CreateElement("p", 1) }, "react: cannot pass int as the props of p"},
		{func() *react.Element { return react.CreateElement(typed, 1, "x") }, "react: cannot pass children to a component"},
		{func() *react.Element { return react.CreateElement(plain, react.Props{}, "x") }, "react: cannot pass children to a component"},
		{func() *react.Element { return react.CreateElement(plain, react.Props{"key": 1, "id": "x"}) }, "react: a component without props accepts only key"},
		{func() *react.Element { return react.CreateElement(plain, react.Props{"title": "x"}) }, "react: a component without props accepts only key"},
		{func() *react.Element { return react.CreateElement(plain, react.Props{"id": "x", "title": "x"}) }, "react: a component without props accepts only key"},
		{func() *react.Element { return react.CreateElement(plain, 1) }, "react: a component without props accepts only key"},
	} {
		func() {
			defer func() {
				if s := fmt.Sprint(recover()); !strings.HasPrefix(s, c.want) {
					t.Errorf("panicked with %q, want %q", s, c.want)
				}
			}()
			c.create()
		}()
	}
}
