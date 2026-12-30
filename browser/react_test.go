//go:build js && wasm

package browser_test

import (
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/rin2yh/go-react-wasm2go/browser"
	"github.com/rin2yh/go-react-wasm2go/examples/todo/app"
	"github.com/rin2yh/go-react-wasm2go/internal/page"
	"github.com/rin2yh/go-react-wasm2go/react"
)

func ExampleRender() {
	browser.Render("root", react.CreateElement("h1", react.Props{}, "Hello"))
}

func render(t *testing.T, f func() react.Node) *page.Page {
	t.Helper()
	return page.Mount(t, browser.Mount, react.CreateElement(f, react.Props{}))
}

func TestMount(t *testing.T) {
	t.Run("reads layout results", func(t *testing.T) {
		var width any
		render(t, func() react.Node {
			ref := react.UseNodeRef()
			react.UseLayoutEffect(func() func() {
				width = ref.Node().Call("getBoundingClientRect").(*react.Object).Get("width")
				return nil
			}, react.Deps{})
			return react.CreateElement("div", react.Props{"ref": ref, "style": react.Props{"width": 123}}, "x")
		})
		page.Want(t, width, any(123.0))
	})
	t.Run("an event occurs during rendering", func(t *testing.T) {
		var log []string
		p := render(t, func() react.Node {
			n, set := react.UseState(0)
			in := react.UseNodeRef()
			react.UseLayoutEffect(func() func() {
				if n == 1 {
					in.Focus()
				}
				return nil
			}, react.Deps{n})
			return react.CreateElement("div", react.Props{}, react.CreateElement("input", react.Props{"ref": in, "onFocus": func() { log = append(log, "focus"); set.Set(2) }}),
				react.CreateElement("output", react.Props{"id": "out"}, n), page.Button("go", func() { set.Set(1) }))
		})
		p.Click("go")
		page.Want(t, strings.Join(log, ","), "focus")
		page.Want(t, p.Text("out"), "2")
	})
	t.Run("a correct UI produces no React warnings", func(t *testing.T) {
		console := js.Global().Get("console")
		original := console.Get("error")
		var warnings []string
		record := js.FuncOf(func(_ js.Value, a []js.Value) any {
			for _, v := range a {
				warnings = append(warnings, v.String())
			}
			return nil
		})
		console.Set("error", record)
		defer func() { console.Set("error", original); record.Release() }()
		render(t, func() react.Node {
			items := []react.Node{react.CreateElement("li", react.Props{}, "1").Key(1), react.CreateElement("li", react.Props{}, "2").Key(2)}
			return react.Fragment(
				react.CreateElement("input", react.Props{"ref": react.UseNodeRef()}),
				react.CreateElement("ul", react.Props{}, items),
				react.ErrorBoundary(func(error) react.Node { return nil }, "a", react.CreateElement("b", react.Props{}, "b", 1)))
		})
		page.Want(t, strings.Join(warnings, "\n"), "")
	})
	t.Run("timer running in a goroutine", func(t *testing.T) {
		p := page.Mount(t, browser.Mount, react.CreateElement(app.App, react.Props{}))
		p.Click("nav-timer")
		p.WaitUntil(func() bool { return p.Text("sec") != "0 s" })
		p.Click("timer")
		sec := p.Text("sec")
		time.Sleep(1100 * time.Millisecond)
		page.Want(t, p.Text("sec"), sec)
	})
	t.Run("DOM exceptions reach ErrorBoundary", func(t *testing.T) {
		p := render(t, func() react.Node {
			return react.ErrorBoundary(func(err error) react.Node { return react.CreateElement("p", react.Props{"id": "err"}, err.Error()) }, react.CreateElement("a b", react.Props{}))
		})
		page.Want(t, strings.Contains(p.Text("err"), "createElement"), true)
	})
	t.Run("JS exceptions become panics", func(t *testing.T) {
		var got any
		p := render(t, func() react.Node {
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
	})
	t.Run("values that cannot be rendered become page errors", func(t *testing.T) {
		var got string
		f := js.FuncOf(func(_ js.Value, a []js.Value) any {
			got = a[0].Get("error").Get("message").String()
			a[0].Call("preventDefault")
			return nil
		})
		defer f.Release()
		js.Global().Call("addEventListener", "error", f)
		defer js.Global().Call("removeEventListener", "error", f)
		p := page.Mount(t, browser.Mount, "x")
		page.Want(t, got, "")
		browser.Mount(p.Root.Get("id").String(), struct{}{})
		page.Want(t, got, "react: cannot render struct {}")
	})
}
