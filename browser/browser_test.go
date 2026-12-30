//go:build js && wasm

package browser_test

import (
	"runtime"
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/rin2yh/go-react-wasm2go/browser"
	"github.com/rin2yh/go-react-wasm2go/internal/page"
	"github.com/rin2yh/go-react-wasm2go/internal/todo"
	"github.com/rin2yh/go-react-wasm2go/react"
)

// 外したコンポーネントの分は、JS、ブラウザ、GoのGCで消える。
func TestHandles(t *testing.T) {
	if testing.Short() {
		t.Skip("15秒ほどかかる")
	}
	p := page.Mount(t, react.C0(todo.App))
	cycle := func() (boxes, nodes int) {
		for range 10 {
			for range 30 {
				p.ID("nav-counter").Call("click")
				p.ID("nav-todo").Call("click")
			}
			page.Settle()
			for range 3 { // Go、ブラウザの順に回収され、回収の知らせはあとの仕事として届く
				runtime.GC()
				js.Global().Call("gc")
				time.Sleep(20 * time.Millisecond)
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
	p := page.Mount(t, react.C0(todo.App))
	p.Click("nav-timer")
	p.WaitUntil(func() bool { return p.Text("sec") != "0秒" })
	p.Click("timer") // 止める
	sec := p.Text("sec")
	time.Sleep(1100 * time.Millisecond)
	page.Want(t, p.Text("sec"), sec)
}
