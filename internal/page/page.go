//go:build js && wasm

package page

import (
	"fmt"
	"syscall/js"
	"testing"
	"time"

	"github.com/rin2yh/go-react-wasm2go/browser"
	"github.com/rin2yh/go-react-wasm2go/react"
)

type Page struct {
	t    *testing.T
	Root js.Value
}

var pages int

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
	p.WaitUntil(func() bool { return !root.Get("firstChild").IsNull() })
	Settle()
	return p
}

func Render(t *testing.T, f func() react.Node) *Page { t.Helper(); return Mount(t, react.C0(f)) }

func (p *Page) ID(s string) js.Value {
	p.t.Helper()
	v := p.Root.Call("querySelector", "#"+s)
	if v.IsNull() {
		p.t.Fatalf("#%s がない: %s", s, p.Root.Get("innerHTML").String())
	}
	return v
}

func (p *Page) Text(s string) string {
	p.t.Helper()
	return p.ID(s).Get("textContent").String()
}

func (p *Page) Click(s string) { p.t.Helper(); p.ID(s).Call("click"); Settle() }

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

func Settle() { time.Sleep(5 * time.Millisecond) }

func Button(id string, f any) react.Node { return react.H("button", react.P{"id": id, "onClick": f}) }

func Want[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}
