//go:build js && wasm

package page

import (
	"fmt"
	"syscall/js"
	"testing"
	"time"

	"github.com/rin2yh/goreact/react"
)

type Page struct {
	t    *testing.T
	Root js.Value
}

var pages int

func Mount(t *testing.T, mount func(string, react.Node), n react.Node) *Page {
	t.Helper()
	pages++
	id := fmt.Sprint("root", pages)
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", id)
	doc.Get("body").Call("append", root)
	p := &Page{t: t, Root: root}
	mount(id, n)
	t.Cleanup(func() { root.Call("remove") })
	p.WaitUntil(func() bool { return !root.Get("firstChild").IsNull() })
	Settle()
	return p
}

func (p *Page) ID(s string) js.Value {
	p.t.Helper()
	v := p.Root.Call("querySelector", "#"+s)
	if v.IsNull() {
		p.t.Fatalf("#%s not found: %s", s, p.Root.Get("innerHTML").String())
	}
	return v
}

func (p *Page) Has(s string) bool { return !p.Root.Call("querySelector", "#"+s).IsNull() }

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
	p.t.Fatalf("no change after waiting: %s", p.Root.Get("innerHTML").String())
}

func Settle() { time.Sleep(5 * time.Millisecond) }

func Button(id string, f any) react.Node {
	return react.CreateElement("button", react.Props{"id": id, "onClick": f})
}

func Want[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}
