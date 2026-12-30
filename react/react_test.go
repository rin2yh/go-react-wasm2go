//go:build js && wasm

package react_test

import (
	"errors"
	"fmt"
	"strings"
	"sync"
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
