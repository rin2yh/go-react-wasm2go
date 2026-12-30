//go:build js && wasm

package react_test

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"syscall/js"
	"testing"

	"github.com/rin2yh/go-react-wasm2go/internal/page"
	"github.com/rin2yh/go-react-wasm2go/react"
)

type user struct {
	Name string
	Tags []string
}

func TestStateBailout(t *testing.T) {
	renders := 0
	tags := []string{"a"}
	p := page.Render(t, func() react.Node {
		renders++
		u, set := react.UseState(user{"x", tags})
		return react.H("div", nil, react.H("output", react.P{"id": "out"}, u.Name, len(u.Tags)),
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
	p.Click("twice") // まとめて1回だけ描画する
	page.Want(t, renders, 3)
	page.Want(t, p.Text("out"), "y!!1")
}

type rowProps struct {
	User  user
	Click func()
}

var rowRenders int
var row = react.Memo(func(p rowProps) react.Node { rowRenders++; return page.Button("row", p.Click) })

func TestMemo(t *testing.T) {
	rowRenders = 0
	calls := 0
	p := page.Render(t, func() react.Node {
		n, set := react.UseState(0)
		click := react.UseCallback(func() { calls += n + 1 }, react.Deps{n / 2})
		sum := react.UseMemo(func() int { return n * 10 }, react.Deps{n / 2})
		return react.H("div", nil, react.H("output", react.P{"id": "out"}, sum), react.C(row, rowProps{user{Name: "x"}, click}), page.Button("inc", func() { set.Set(n + 1) }))
	})
	p.Click("inc") // 0 -> 1: n/2は変わらない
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

func TestEffectsAndRef(t *testing.T) {
	var log []string
	p := page.Render(t, func() react.Node {
		n, set := react.UseState(0)
		count := react.UseRef(0)
		count.Current++
		node := react.UseNodeRef()
		react.UseLayoutEffect(func() func() {
			log = append(log, fmt.Sprintf("layout%d %v", n, node.Node().Get("nodeName")))
			return func() { log = append(log, fmt.Sprintf("-layout%d", n)) }
		}, react.Deps{n})
		react.UseEffect(func() func() { log = append(log, fmt.Sprintf("effect%d", n)); return nil }, react.Deps{n})
		react.UseEffect(func() func() { log = append(log, "once"); return nil }, react.Deps{})
		return react.H("div", react.P{"ref": node}, react.H("output", react.P{"id": "out"}, count.Current), page.Button("inc", func() { set.Set(n + 1) }))
	})
	p.Click("inc")
	page.Want(t, strings.Join(log, ","), "layout0 DIV,effect0,once,-layout0,layout1 DIV,effect1")
	page.Want(t, p.Text("out"), "2")
}

var errBoom = errors.New("boom")

func TestErrorBoundary(t *testing.T) {
	var got error
	child := func() react.Node {
		on, set := react.UseState(false)
		if on {
			panic(errBoom)
		}
		return page.Button("break", func() { set.Set(true) })
	}
	p := page.Render(t, func() react.Node {
		n, set := react.UseState(0)
		return react.H("div", nil, page.Button("inc", func() { set.Set(n + 1) }), react.H("output", react.P{"id": "n"}, n),
			react.ErrorBoundary(func(err error) react.Node { got = err; return react.H("p", react.P{"id": "err"}, err.Error()) }, react.C0(child)))
	})
	p.Click("break")
	page.Want(t, p.Text("err"), "boom")
	page.Want(t, errors.Is(got, errBoom), true)
	p.Click("inc") // 外側は動き続ける
	page.Want(t, p.Text("n"), "1")
}

func TestFragmentAndTypes(t *testing.T) {
	type kind string
	p := page.Render(t, func() react.Node {
		return react.Fragment(react.H("i", react.P{"id": "a", "data-n": 1 << 40, "tabIndex": -1, "style": react.P{"color": "red"}}, kind("k"), 1.5, nil, false, true, uint8(3)), []*react.Element{react.H("b", react.P{"key": 1}), nil})
	})
	page.Want(t, p.Root.Get("innerHTML").String(), `<i data-n="1099511627776" id="a" tabindex="-1" style="color: red;">k1.53</i><b></b>`)
}

type dispatchProps struct {
	Set      react.Setter[int]
	Pick     func(int)
	Dispatch func(int)
}

var dispatchRenders int
var dispatchRow = react.Memo(func(p dispatchProps) react.Node { dispatchRenders++; return nil })

// setterとdispatchは描画のたびに変わらない。
func TestStableSetters(t *testing.T) {
	dispatchRenders = 0
	p := page.Render(t, func() react.Node {
		n, set := react.UseState(0)
		_, dispatch := react.UseReducer(func(s, a int) int { return s + a }, 0)
		return react.H("div", nil, react.C(dispatchRow, dispatchProps{set, set.Set, dispatch}), page.Button("inc", func() { set.Set(n + 1); dispatch(1) }))
	})
	for range 3 {
		p.Click("inc")
	}
	page.Want(t, dispatchRenders, 1)
}

// 1つのstateを、たくさんのgoroutineから変えられる。
func TestSetFromGoroutines(t *testing.T) {
	var set react.Setter[int]
	p := page.Render(t, func() react.Node {
		n, s := react.UseState(0)
		set = s
		return react.H("output", react.P{"id": "out"}, n)
	})
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { set.Update(func(n int) int { return n + 1 }) })
	}
	wg.Wait()
	page.Settle()
	page.Want(t, p.Text("out"), "100")
}

// 文字列は、描画、属性、イベントのどこでも、そのまま行き来する。
func TestText(t *testing.T) {
	const s = "aあ😀é"
	var got string
	p := page.Render(t, func() react.Node {
		text, set := react.UseState("")
		return react.H("div", nil, react.H("input", react.P{"id": "in", "defaultValue": s, "onClick": func(e *react.Event) { got = e.Value(); set.Set(got + "!") }}),
			react.H("output", react.P{"id": "out", "title": s}, text))
	})
	p.Click("in")
	page.Want(t, got, s)
	page.Want(t, p.Text("out"), s+"!")
	page.Want(t, p.ID("out").Get("title").String(), s)
}

func TestEvent(t *testing.T) {
	var log []string
	p := page.Render(t, func() react.Node {
		return react.H("div", react.P{"onClick": func() { log = append(log, "外") }},
			react.H("input", react.P{"id": "check", "type": "checkbox", "onChange": func(e *react.Event) { log = append(log, fmt.Sprint(e.Checked())) }}),
			react.H("input", react.P{"id": "key", "onKeyDown": func(e *react.Event) { log = append(log, e.Key()); e.PreventDefault() }}),
			page.Button("stop", func(e *react.Event) { log = append(log, "中"); e.StopPropagation() }))
	})
	p.Click("check")
	p.Click("stop")
	ev := js.Global().Get("KeyboardEvent").New("keydown", map[string]any{"key": "Enter", "bubbles": true, "cancelable": true})
	page.Want(t, p.ID("key").Call("dispatchEvent", ev).Bool(), false) // preventDefaultが効いている
	page.Want(t, strings.Join(log, ","), "外,true,中,Enter")
}

var theme = react.CreateContext("既定")

func TestContext(t *testing.T) {
	label := func() react.Node { return react.H("i", nil, react.UseContext(theme)) }
	p := page.Render(t, func() react.Node {
		v, set := react.UseState("外")
		return react.H("div", nil, page.Button("change", func() { set.Set("変更") }), react.H("output", react.P{"id": "out"},
			react.C0(label), theme.Provider(v, react.C0(label), theme.Provider("内", react.C0(label)))))
	})
	page.Want(t, p.Text("out"), "既定外内")
	p.Click("change")
	page.Want(t, p.Text("out"), "既定変更内")
}

func TestReducer(t *testing.T) {
	p := page.Render(t, func() react.Node {
		s, dispatch := react.UseReducer(func(s string, n int) string { return s + fmt.Sprint(n) }, "s")
		return react.H("div", nil, react.H("output", react.P{"id": "out"}, s), page.Button("go", func() { dispatch(1); dispatch(2) }))
	})
	p.Click("go")
	page.Want(t, p.Text("out"), "s12")
}

func TestNodeRef(t *testing.T) {
	var ref *react.NodeRef
	var gone bool
	p := page.Render(t, func() react.Node {
		show, set := react.UseState(true)
		ref = react.UseNodeRef()
		var in react.Node
		if show {
			in = react.H("input", react.P{"id": "in", "ref": ref})
		}
		return react.H("div", nil, in, page.Button("focus", func() { ref.Focus() }),
			page.Button("hide", func() { set.Set(false) }), page.Button("check", func() { ref.Focus(); gone = ref.Node() == nil }))
	})
	p.Click("focus")
	page.Want(t, js.Global().Get("document").Get("activeElement").Equal(p.ID("in")), true)
	p.Click("hide")
	p.Click("check")
	page.Want(t, gone, true)
}

// keyが同じ要素は、並べ替えても同じDOMのまま動く。
func TestKey(t *testing.T) {
	p := page.Render(t, func() react.Node {
		keys, set := react.UseState([]string{"a", "b"})
		var items []react.Node
		for _, k := range keys {
			items = append(items, react.H("i", react.P{"key": k, "id": k}), react.H("b", react.P{"id": "k" + k}).Key("k"+k))
		}
		return react.H("div", nil, items, page.Button("swap", func() { set.Set([]string{"b", "a"}) }))
	})
	a, ka := p.ID("a"), p.ID("ka")
	p.Click("swap")
	page.Want(t, p.ID("a").Equal(a), true)
	page.Want(t, p.ID("ka").Equal(ka), true)
	page.Want(t, p.Root.Get("firstChild").Get("firstChild").Get("id").String(), "b")
}

func TestIDAndVersion(t *testing.T) {
	var a, b, version string
	page.Render(t, func() react.Node {
		a, b, version = react.UseID(), react.UseID(), react.Version()
		return "x"
	})
	page.Want(t, a != "" && a != b, true)
	page.Want(t, strings.HasPrefix(version, "19."), true)
}

// JSの例外は、Goのpanicとして受け取れる。
func TestJSError(t *testing.T) {
	var got any
	p := page.Render(t, func() react.Node {
		return page.Button("go", func(e *react.Event) {
			defer func() { got = recover() }()
			e.Get("target").(*react.Object).Call("querySelector", "!!")
		})
	})
	p.Click("go")
	err, _ := got.(error)
	if err == nil || !strings.Contains(err.Error(), "not a valid selector") {
		t.Fatalf("got %T %v", got, got)
	}
}
