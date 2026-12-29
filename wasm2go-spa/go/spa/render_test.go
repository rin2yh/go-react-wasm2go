package spa

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/rin2yh/react-go/wasm2go-spa/go/react"
)

type (
	N = react.Node
	P = react.P
)

var h = react.H

func render(t *testing.T, f func() N) *page {
	t.Helper()
	return open(t, func() (*App, *Update, error) { return Render(react.C0(f)) })
}

func button(id string, f any) N { return h("button", P{"id": id, "onClick": f}) }

type user struct {
	Name string
	Tags []string
}

func TestStateBailout(t *testing.T) {
	renders := 0
	tags := []string{"a"}
	p := render(t, func() N {
		renders++
		u, set := react.UseState(user{"x", tags})
		return h("div", nil, h("output", P{"id": "out"}, u.Name, len(u.Tags)),
			button("same", func() { set.Set(user{"x", tags}) }),
			button("other", func() { set.Set(user{"y", tags}) }),
			button("twice", func() {
				for range 2 {
					set.Update(func(u user) user { u.Name += "!"; return u })
				}
			}))
	})
	p.click("same")
	want(t, renders, 1)
	p.click("other")
	want(t, renders, 2)
	want(t, p.text(p.id("out")), "y1")
	p.click("twice") // まとめて1回だけ描画する
	want(t, renders, 3)
	want(t, p.text(p.id("out")), "y!!1")
}

type rowProps struct {
	User  user
	Click func()
}

var rowRenders int
var row = react.Memo(func(p rowProps) N { rowRenders++; return button("row", p.Click) })

func TestMemo(t *testing.T) {
	rowRenders = 0
	calls := 0
	p := render(t, func() N {
		n, set := react.UseState(0)
		click := react.UseCallback(func() { calls += n + 1 }, react.Deps{n / 2})
		sum := react.UseMemo(func() int { return n * 10 }, react.Deps{n / 2})
		return h("div", nil, h("output", P{"id": "out"}, sum), react.C(row, rowProps{user{Name: "x"}, click}), button("inc", func() { set.Set(n + 1) }))
	})
	p.click("inc") // 0 -> 1: n/2は変わらない
	want(t, rowRenders, 1)
	want(t, p.text(p.id("out")), "0")
	p.click("row")
	want(t, calls, 1)
	p.click("inc")
	want(t, rowRenders, 2)
	want(t, p.text(p.id("out")), "20")
	p.click("row")
	want(t, calls, 4)
}

func TestEffectsAndRef(t *testing.T) {
	var log []string
	p := render(t, func() N {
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
		return h("div", P{"ref": node}, h("output", P{"id": "out"}, count.Current), button("inc", func() { set.Set(n + 1) }))
	})
	p.click("inc")
	want(t, strings.Join(log, ","), "layout0 DIV,effect0,once,-layout0,layout1 DIV,effect1")
	want(t, p.text(p.id("out")), "2")
}

var errBoom = errors.New("boom")

func TestErrorBoundary(t *testing.T) {
	var got error
	child := func() N {
		on, set := react.UseState(false)
		if on {
			panic(errBoom)
		}
		return button("break", func() { set.Set(true) })
	}
	p := render(t, func() N {
		n, set := react.UseState(0)
		return h("div", nil, button("inc", func() { set.Set(n + 1) }), h("output", P{"id": "n"}, n),
			react.ErrorBoundary(func(err error) N { got = err; return h("p", P{"id": "err"}, err.Error()) }, react.C0(child)))
	})
	u, err := p.app.Dispatch(Event{Type: "click", Target: p.id("break"), Bubbles: true})
	if err != nil {
		t.Fatal(err)
	}
	ops := u.Ops[:0]
	for _, o := range u.Ops {
		if o.Code != Log { // ReactはErrorBoundaryが受けたエラーもconsoleに出す
			ops = append(ops, o)
		}
	}
	u.Ops = ops
	p.apply(u, nil)
	want(t, p.text(p.id("err")), "boom")
	want(t, errors.Is(got, errBoom), true)
	p.click("inc") // 外側は動き続ける
	want(t, p.text(p.id("n")), "1")
}

func TestFragmentAndTypes(t *testing.T) {
	type kind string
	p := render(t, func() N {
		return react.Fragment(h("i", P{"id": "a", "data-n": 1 << 40, "tabIndex": -1, "style": P{"color": "red"}}, kind("k"), 1.5, nil, false, true, uint8(3)), []*react.Element{h("b", P{"key": 1}), nil})
	})
	want(t, p.html(p.root), `<root><i data-n=1099511627776 id=a tabindex=-1>k1.53</><b></></>`)
}

type dispatchProps struct {
	Set      react.Setter[int]
	Pick     func(int)
	Dispatch func(int)
}

var dispatchRenders int
var dispatchRow = react.Memo(func(p dispatchProps) N { dispatchRenders++; return nil })

// setterとdispatchは描画のたびに変わらない。
func TestStableSetters(t *testing.T) {
	dispatchRenders = 0
	p := render(t, func() N {
		n, set := react.UseState(0)
		_, dispatch := react.UseReducer(func(s, a int) int { return s + a }, 0)
		return h("div", nil, react.C(dispatchRow, dispatchProps{set, set.Set, dispatch}), button("inc", func() { set.Set(n + 1); dispatch(1) }))
	})
	for range 3 {
		p.click("inc")
	}
	want(t, dispatchRenders, 1)
}

// 外したコンポーネントが使っていたGoの値は、JSから消える。
func TestHandles(t *testing.T) {
	p := open(t, startGo)
	cycle := func(n int) int {
		for range n {
			p.click("nav-counter")
			p.click("nav-todo")
		}
		return p.app.Handles()
	}
	if a, b := cycle(20), cycle(600); b > a+50 {
		t.Fatalf("%d -> %d", a, b)
	}
}

// 別々のルートを、別々のgoroutineで同時に使える。
func TestParallel(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Go(func() {
			p := open(t, startGo)
			p.click("nav-counter")
			for range 10 * (i + 1) {
				p.click("inc")
			}
			want(t, p.text(p.id("count")), fmt.Sprint(10*(i+1)))
		})
	}
	wg.Wait()
}

// 1つのstateを、たくさんのgoroutineから変えられる。
func TestSetFromGoroutines(t *testing.T) {
	var set react.Setter[int]
	p := render(t, func() N {
		n, s := react.UseState(0)
		set = s
		return h("output", P{"id": "out"}, n)
	})
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { set.Update(func(n int) int { return n + 1 }) })
	}
	wg.Wait()
	p.apply(p.app.Flush())
	want(t, p.text(p.id("out")), "100")
}
