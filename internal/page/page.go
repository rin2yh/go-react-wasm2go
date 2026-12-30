//go:build js && wasm

// Package page は、テストのために、本物のDOMにコンポーネントを描画して操作する。
package page

import (
	"fmt"
	"syscall/js"
	"testing"
	"time"

	"github.com/rin2yh/go-react-wasm2go/browser"
	"github.com/rin2yh/go-react-wasm2go/react"
)

// Page は、描画したアプリ。
type Page struct {
	t    *testing.T
	Root js.Value
}

var pages int

// Mount は、nを新しい要素の中に描画する。テストが終わると取り除く。
func Mount(t *testing.T, n react.Node) *Page {
	t.Helper()
	pages++
	id := fmt.Sprint("root", pages)
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", id)
	doc.Get("body").Call("append", root)
	p := &Page{t: t, Root: root}
	browser.Mount(id, n)
	t.Cleanup(func() { root.Call("remove") })
	p.WaitUntil(func() bool { return !root.Get("firstChild").IsNull() }) // 最初の描画は、Reactがあとの仕事として予約する
	Settle()
	return p
}

// Render は、コンポーネントfを描画する。
func Render(t *testing.T, f func() react.Node) *Page { t.Helper(); return Mount(t, react.C0(f)) }

// ID は、idがsの要素を返す。
func (p *Page) ID(s string) js.Value {
	p.t.Helper()
	v := p.Root.Call("querySelector", "#"+s)
	if v.IsNull() {
		p.t.Fatalf("#%s がない: %s", s, p.Root.Get("innerHTML").String())
	}
	return v
}

// Text は、idがsの要素の文字列を返す。
func (p *Page) Text(s string) string {
	p.t.Helper()
	return p.ID(s).Get("textContent").String()
}

// Click は、本物のclickイベントを起こす。
func (p *Page) Click(s string) { p.t.Helper(); p.ID(s).Call("click"); Settle() }

// WaitUntil は、okになるまで待つ。
func (p *Page) WaitUntil(ok func() bool) {
	p.t.Helper()
	for range 300 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	p.t.Fatalf("待っても変わらない: %s", p.Root.Get("innerHTML").String())
}

// Settle は、溜まっている仕事が終わるのを待つ。
func Settle() { time.Sleep(5 * time.Millisecond) }

// Button は、押すとfを呼ぶボタン。
func Button(id string, f any) react.Node { return react.H("button", react.P{"id": id, "onClick": f}) }

// Want は、gotがwantと違えばテストを失敗にする。
func Want[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}
