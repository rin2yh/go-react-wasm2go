//go:build js && wasm

package browser

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	sys "syscall/js"
	"testing"
	"time"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/js"
	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/react"
	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/todo"
)

type (
	N = react.Node
	P = react.P
)

var h = react.H

// page は、本物のDOMに描画したアプリ。
type page struct {
	t    *testing.T
	app  *App
	root sys.Value
}

var pages int

func mount(t *testing.T, n N) *page {
	t.Helper()
	pages++
	id := fmt.Sprint("root", pages)
	doc := window.Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", id)
	doc.Get("body").Call("append", root)
	p := &page{t: t, app: Mount(id, n), root: root}
	for range 1000 { // 最初の描画は、Reactがあとの仕事として予約する
		if !root.Get("firstChild").IsNull() {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	settle()
	t.Cleanup(func() { root.Call("remove") })
	return p
}

func render(t *testing.T, f func() N) *page { t.Helper(); return mount(t, react.C0(f)) }

func (p *page) id(s string) sys.Value {
	p.t.Helper()
	v := p.root.Call("querySelector", "#"+s)
	if v.IsNull() {
		p.t.Fatalf("#%s がない: %s", s, p.root.Get("innerHTML").String())
	}
	return v
}

func (p *page) text(s string) string { p.t.Helper(); return p.id(s).Get("textContent").String() }

// click は、本物のclickイベントを起こす。
func (p *page) click(s string) { p.t.Helper(); p.id(s).Call("click"); settle() }

// settle は、溜まっている仕事が終わるのを待つ。
func settle() { time.Sleep(5 * time.Millisecond) }

func button(id string, f any) N { return h("button", P{"id": id, "onClick": f}) }

func want[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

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
	want(t, p.text("out"), "y1")
	p.click("twice") // まとめて1回だけ描画する
	want(t, renders, 3)
	want(t, p.text("out"), "y!!1")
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
	want(t, p.text("out"), "0")
	p.click("row")
	want(t, calls, 1)
	p.click("inc")
	want(t, rowRenders, 2)
	want(t, p.text("out"), "20")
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
	want(t, p.text("out"), "2")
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
	p.click("break")
	want(t, p.text("err"), "boom")
	want(t, errors.Is(got, errBoom), true)
	p.click("inc") // 外側は動き続ける
	want(t, p.text("n"), "1")
}

func TestFragmentAndTypes(t *testing.T) {
	type kind string
	p := render(t, func() N {
		return react.Fragment(h("i", P{"id": "a", "data-n": 1 << 40, "tabIndex": -1, "style": P{"color": "red"}}, kind("k"), 1.5, nil, false, true, uint8(3)), []*react.Element{h("b", P{"key": 1}), nil})
	})
	want(t, p.root.Get("innerHTML").String(), `<i data-n="1099511627776" id="a" tabindex="-1" style="color: red;">k1.53</i><b></b>`)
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

// 外したコンポーネントの分は、QuickJSとブラウザの両側のGCで消える。
func TestHandles(t *testing.T) {
	defer func(n int) { minSweep = n }(minSweep)
	minSweep = 64
	p := mount(t, react.C0(todo.App))
	cycle := func() (boxes, sent int) {
		for range 10 {
			for range 30 {
				p.id("nav-counter").Call("click")
				p.id("nav-todo").Call("click")
			}
			settle()
			for range 3 { // Go、ブラウザの順に回収され、回収の知らせはあとの仕事として届く
				runtime.GC()
				window.Call("gc")
				time.Sleep(20 * time.Millisecond)
			}
		}
		return p.app.r.vm.Boxes(), len(p.app.r.sent)
	}
	b1, s1 := cycle()
	b2, s2 := cycle()
	t.Logf("QuickJSにある値 %d -> %d、ブラウザに渡した関数など %d -> %d", b1, b2, s1, s2)
	if b2 > b1+100 || s2 > s1+100 {
		t.Fatal("増え続けている")
	}
}

// レイアウトの結果を読める。
func TestLayout(t *testing.T) {
	var width any
	render(t, func() N {
		ref := react.UseNodeRef()
		react.UseLayoutEffect(func() func() {
			width = ref.Node().Call("getBoundingClientRect").(*react.Object).Get("width")
			return nil
		}, react.Deps{})
		return h("div", P{"ref": ref, "style": P{"width": 123}}, "x")
	})
	want(t, width, any(123.0))
}

// 画面に出していない木でも、どこか1つを使っていれば、その親に付けたリスナーは動き続ける。
func TestDetachedTree(t *testing.T) {
	r := open()
	doc, clicks := window.Get("document"), 0
	fn := r.vm.Func(func([]js.Value) (js.Value, bool) { clicks++; return js.Undefined, false })
	parent := r.in(doc.Call("createElement", "div"))
	child := r.in(doc.Call("createElement", "p"))
	call := func(o js.Value, name string, args ...js.Value) {
		f := r.vm.Get(o, name)
		if v, thrown := r.vm.CallThis(f, o, args...); thrown {
			t.Fatal(r.vm.Text(v))
		}
		r.vm.Free(f)
	}
	call(parent, "append", r.vm.Dup(child))
	call(parent, "addEventListener", r.vm.String("click"), fn)
	r.vm.Free(parent)
	for range 3 {
		r.nextSweep = 0
		r.sweep()
	}
	r.outObject(child).Call("click")
	want(t, clicks, 1)
	r.vm.Free(child)
	for range 3 {
		r.nextSweep = 0
		r.sweep()
	}
	want(t, len(r.targets), 0)
}

// focus()のように、描画の途中で本物のイベントが同期的に起きても動く。
func TestNestedEvent(t *testing.T) {
	var log []string
	p := render(t, func() N {
		n, set := react.UseState(0)
		in := react.UseNodeRef()
		react.UseLayoutEffect(func() func() {
			if n == 1 {
				in.Focus()
			}
			return nil
		}, react.Deps{n})
		return h("div", nil, h("input", P{"ref": in, "onFocus": func() { log = append(log, "focus"); set.Set(2) }}),
			h("output", P{"id": "out"}, n), button("go", func() { set.Set(1) }))
	})
	p.click("go")
	want(t, strings.Join(log, ","), "focus")
	want(t, p.text("out"), "2")
}

// goroutineで動くタイマー。
func TestGoroutine(t *testing.T) {
	p := mount(t, react.C0(todo.App))
	p.click("nav-timer")
	time.Sleep(1200 * time.Millisecond)
	want(t, p.text("sec"), "1秒")
	p.click("timer")
	time.Sleep(1100 * time.Millisecond)
	want(t, p.text("sec"), "1秒")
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
	settle()
	want(t, p.text("out"), "100")
}
