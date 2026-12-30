//go:build js && wasm

package browser_test

import (
	"errors"
	"math"
	"runtime"
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/rin2yh/go-react-wasm2go/browser"
	"github.com/rin2yh/go-react-wasm2go/examples/todo/app"
	"github.com/rin2yh/go-react-wasm2go/internal/page"
	"github.com/rin2yh/go-react-wasm2go/react"
)

// 外したコンポーネントの分は、JS、ブラウザ、GoのGCで消える。
func TestHandles(t *testing.T) {
	if testing.Short() {
		t.Skip("15秒ほどかかる")
	}
	p := page.Mount(t, react.C0(app.App))
	cycle := func() (boxes, nodes int) {
		for range 10 {
			for range 30 {
				p.ID("nav-counter").Call("click")
				p.ID("nav-todo").Call("click")
			}
			page.Settle()
			for range 3 { // Go、ブラウザの順に回収され、回収の知らせはあとの仕事として届く
				gc()
			}
		}
		return browser.Handles()
	}
	// GCの間隔で上下するので、漏れたときの増え方（1回で箱は約1.1万）よりずっと小さいことを見る
	for range 3 {
		b, n := cycle()
		t.Logf("JSに見せているGoの値 %d、JSが使っている要素 %d", b, n)
		if b > 8000 || n > 3000 {
			t.Error("増え続けている")
		}
	}
}

// レイアウトの結果を読める。
func TestLayout(t *testing.T) {
	var width any
	page.Render(t, func() react.Node {
		ref := react.UseNodeRef()
		react.UseLayoutEffect(func() func() {
			width = ref.Node().Call("getBoundingClientRect").(*react.Object).Get("width")
			return nil
		}, react.Deps{})
		return react.H("div", react.P{"ref": ref, "style": react.P{"width": 123}}, "x")
	})
	page.Want(t, width, any(123.0))
}

// focus()のように、描画の途中で本物のイベントが同期的に起きても動く。
func TestNestedEvent(t *testing.T) {
	var log []string
	p := page.Render(t, func() react.Node {
		n, set := react.UseState(0)
		in := react.UseNodeRef()
		react.UseLayoutEffect(func() func() {
			if n == 1 {
				in.Focus()
			}
			return nil
		}, react.Deps{n})
		return react.H("div", nil, react.H("input", react.P{"ref": in, "onFocus": func() { log = append(log, "focus"); set.Set(2) }}),
			react.H("output", react.P{"id": "out"}, n), page.Button("go", func() { set.Set(1) }))
	})
	p.Click("go")
	page.Want(t, strings.Join(log, ","), "focus")
	page.Want(t, p.Text("out"), "2")
}

// goroutineで動くタイマー。
func TestGoroutine(t *testing.T) {
	p := page.Mount(t, react.C0(app.App))
	p.Click("nav-timer")
	p.WaitUntil(func() bool { return p.Text("sec") != "0秒" })
	p.Click("timer") // 止める
	sec := p.Text("sec")
	time.Sleep(1100 * time.Millisecond)
	page.Want(t, p.Text("sec"), sec)
}

// ブラウザの値は、変換したReactとの間を、変わらずに行き来する。
func TestEcho(t *testing.T) {
	page.Mount(t, "x")
	want := func(got any, v js.Value) {
		t.Helper()
		if g := js.ValueOf(got); !g.Equal(v) && !(g.IsNaN() && v.IsNaN()) {
			t.Errorf("got %v, want %v", g, v)
		}
	}
	for _, v := range []any{nil, true, false, 0, -1.5, 1 << 40, math.NaN(), math.Inf(1), "", "abc", "\x7f", "é", "日本😀", "aあ", js.Undefined()} {
		want(browser.Echo(js.ValueOf(v)), js.ValueOf(v))
	}
	doc := js.Global().Get("document")
	el, list, f := doc.Call("createElement", "i"), js.Global().Get("Array").New(1, 2), doc.Get("createElement")
	for range 2 { // 2回目は、番号がもうある
		for _, v := range []js.Value{el, list, f, js.Global()} {
			want(browser.Echo(v), v)
		}
	}
}

func gc() {
	runtime.GC()
	js.Global().Call("gc")
	time.Sleep(20 * time.Millisecond)
}

// churn は、変換したReactのGCがrounds回動くまで、画面の切り替えを繰り返す。
// 手放す前に増える数は、前に残った数で変わるので、減ることだけを見る。漏れはTestHandlesで調べる。
func churn(t *testing.T, rounds int) {
	t.Helper()
	p := page.Mount(t, react.C0(app.App))
	last := 0
	for range 100 {
		for range 5 {
			p.Click("nav-counter")
			p.Click("nav-todo")
		}
		_, n := browser.Handles()
		if n < last {
			if rounds--; rounds == 0 {
				return
			}
			gc()
		}
		last = n
	}
	t.Fatal("使い終えた要素を手放さない")
}

// 文書から外して持っている画面は、ほかの画面のGCをまたいでも、戻せばそのまま動く。
func TestDetached(t *testing.T) {
	const s = "aあ"
	counter := func() react.Node {
		n, set := react.UseState(0)
		return react.H("div", react.P{"title": s}, page.Button("inc", func() { set.Update(func(n int) int { return n + 1 }) }), react.H("output", react.P{"id": "out"}, s, n))
	}
	var kept []*page.Page
	for range 3 {
		kept = append(kept, page.Render(t, counter))
	}
	for i := range kept {
		kept[i].Click("inc")
		kept[i].Root.Call("remove")
	}
	churn(t, 2)
	page.Want(t, browser.Weakly() > 0, true)
	kept[0].Click("inc") // 外したままでも動く
	page.Want(t, kept[0].Text("out"), s+"2")
	churn(t, 2)
	for i, p := range kept {
		js.Global().Get("document").Get("body").Call("append", p.Root)
		n := p.Text("out")
		p.Click("inc")
		page.Want(t, n, s+[]string{"2", "1", "1"}[i])
		page.Want(t, p.Text("out"), s+[]string{"3", "2", "2"}[i])
	}
	churn(t, 1)
	for _, p := range kept {
		p.Click("inc")
	}
	page.Want(t, kept[0].Text("out"), s+"4")
}

// ブラウザの例外は、GoのErrorBoundaryに届く。
func TestDOMError(t *testing.T) {
	p := page.Render(t, func() react.Node {
		return react.ErrorBoundary(func(err error) react.Node { return react.H("p", react.P{"id": "err"}, err.Error()) }, react.H("a b", nil))
	})
	page.Want(t, strings.Contains(p.Text("err"), "createElement"), true)
}

// Reactに渡せなかったエラーは、ページのエラーになる。
func TestReport(t *testing.T) {
	page.Mount(t, "x")
	var got string
	f := js.FuncOf(func(_ js.Value, a []js.Value) any {
		got = a[0].Get("error").Get("message").String()
		a[0].Call("preventDefault")
		return nil
	})
	defer f.Release()
	js.Global().Call("addEventListener", "error", f)
	defer js.Global().Call("removeEventListener", "error", f)
	browser.Report(nil)
	page.Want(t, got, "")
	browser.Report(errors.New("だめ"))
	page.Want(t, got, "だめ")
}

func TestDo(t *testing.T) {
	page.Mount(t, "x")
	o := browser.Do(browser.OpObject)
	page.Want(t, o.Type(), js.TypeObject)
	browser.Do(browser.OpSet, o, "a", 1)
	browser.Do(browser.OpSet, o, "b", 2)
	browser.Do(browser.OpDelete, o, "a")
	page.Want(t, js.Global().Get("JSON").Call("stringify", o).String(), `{"b":2}`)
	page.Want(t, js.Global().Get("Array").Call("isArray", browser.Do(browser.OpArray)).Bool(), true)
	date := js.Global().Get("Date")
	d := browser.Do(browser.OpNew, date, nil, 5)
	page.Want(t, d.Call("getTime").Int(), 5)
	page.Want(t, browser.Do(browser.OpInstance, d, date).Bool(), true)
	page.Want(t, browser.Do(browser.OpInstance, o, date).Bool(), false)
	for name, class := range map[string]string{"TypeError": "TypeError", "独自": "Error", "JSON": "Error"} {
		e := browser.Do(browser.OpError, name, "文面", "場所")
		page.Want(t, e.InstanceOf(js.Global().Get(class)), true)
		page.Want(t, e.Get("name").String()+e.Get("message").String()+e.Get("stack").String(), name+"文面場所")
	}
}

// Reactの文字列は、Latin-1かUTF-16で届く。
func TestRead(t *testing.T) {
	page.Mount(t, "x")
	page.Want(t, browser.Read(browser.TagLatin1, 4, "a\xe9b\xff"), any("aébÿ"))
	page.Want(t, browser.Read(browser.TagLatin1, 1, "\x80"), any("\u0080"))
	page.Want(t, browser.Read(browser.TagLatin1, 2, "abc"), any("ab"))
	page.Want(t, browser.Read(browser.TagUTF16, 2, "B0a\x00"), any("あa"))
	const big = "12345678901234567890"
	page.Want(t, js.Global().Call("String", browser.Read(browser.TagBigInt, uint32(len(big)), big)).String(), big)
}

func TestTag(t *testing.T) {
	page.Mount(t, "x")
	g := js.Global()
	page.Want(t, browser.Tag(g.Get("Array").New()), browser.TagArray)
	page.Want(t, browser.Tag(g.Get("Object").New()), browser.TagObject)
	f := browser.Guest(-1)
	page.Want(t, browser.Tag(f), browser.TagGuest)
	page.Want(t, browser.Guest(-1).Equal(f), true) // 同じ関数には同じものを返す
	page.Want(t, browser.Echo(f).(js.Value).Equal(f), true)
}
