//go:build js && wasm

package browser

import (
	"runtime"
	"syscall/js"
	"testing"
	"time"

	"github.com/rin2yh/go-react-wasm2go/examples/todo/app"
	"github.com/rin2yh/go-react-wasm2go/internal/page"
	"github.com/rin2yh/go-react-wasm2go/react"
)

func handles() (boxes, nodes int) { return shared.react.Boxes(), len(shared.ids) }

func gc() {
	runtime.GC()
	js.Global().Call("gc")
	time.Sleep(20 * time.Millisecond)
}

func churn(t *testing.T, rounds int) {
	t.Helper()
	p := page.Mount(t, Mount, react.CreateElement(app.App, react.Props{}))
	last := 0
	for range 100 {
		for range 5 {
			p.Click("nav-counter")
			p.Click("nav-todo")
		}
		_, n := handles()
		if n < last {
			if rounds--; rounds == 0 {
				return
			}
			gc()
		}
		last = n
	}
	t.Fatal("unused elements are not released")
}

func Test_host_sweep(t *testing.T) {
	t.Run("a removed UI works again when put back", func(t *testing.T) {
		const s = "aあ"
		counter := func() react.Node {
			n, set := react.UseState(0)
			return react.CreateElement("div", react.Props{"title": s}, page.Button("inc", func() { set.Update(func(n int) int { return n + 1 }) }), react.CreateElement("output", react.Props{"id": "out"}, s, n))
		}
		var kept []*page.Page
		for range 3 {
			kept = append(kept, page.Mount(t, Mount, react.CreateElement(counter, react.Props{})))
		}
		for i := range kept {
			kept[i].Click("inc")
			kept[i].Root.Call("remove")
		}
		churn(t, 2)
		page.Want(t, shared.weakly > 0, true)
		kept[0].Click("inc")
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
	})
	t.Run("does not keep growing", func(t *testing.T) {
		if testing.Short() {
			t.Skip("takes about 15 seconds")
		}
		p := page.Mount(t, Mount, react.CreateElement(app.App, react.Props{}))
		cycle := func() (boxes, nodes int) {
			for range 10 {
				for range 30 {
					p.ID("nav-counter").Call("click")
					p.ID("nav-todo").Call("click")
				}
				page.Settle()
				for range 3 {
					gc()
				}
			}
			return handles()
		}
		for range 3 {
			b, n := cycle()
			t.Logf("Go values shown to JS: %d, elements used by JS: %d", b, n)
			if b > 8000 || n > 3000 {
				t.Error("keeps growing")
			}
		}
	})
}
