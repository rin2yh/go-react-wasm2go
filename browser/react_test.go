//go:build js && wasm

package browser_test

import (
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/rin2yh/goreact/browser"
	"github.com/rin2yh/goreact/examples/todo/app"
	"github.com/rin2yh/goreact/internal/page"
	"github.com/rin2yh/goreact/internal/served"
	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

func ExampleRender() {
	browser.Render("root", react.CreateElement("h1", react.Props{}, "Hello"))
}

func ExampleValueOf() {
	browser.Render("root", react.CreateElement(func(c *react.Ctx) react.Node {
		ref := react.UseNodeRef(c)
		react.UseEffect(c, func() func() {
			ctx := browser.ValueOf(ref.Node()).Call("getContext", "2d")
			ctx.Call("fillRect", 10, 10, 100, 50)
			return nil
		}, react.Deps{})
		return tag.Canvas(tag.CanvasProps{Ref: ref})
	}, react.Props{}))
}

func render(t *testing.T, f func(*react.Ctx) react.Node) *page.Page {
	t.Helper()
	return page.Mount(t, browser.Mount, react.CreateElement(f, react.Props{}))
}

func TestMount(t *testing.T) {
	t.Run("reads layout results", func(t *testing.T) {
		var width any
		render(t, func(c *react.Ctx) react.Node {
			ref := react.UseNodeRef(c)
			react.UseLayoutEffect(c, func() func() {
				width = ref.Node().Call("getBoundingClientRect").(*react.Object).Get("width")
				return nil
			}, react.Deps{})
			return react.CreateElement("div", react.Props{"ref": ref, "style": react.Props{"width": 123}}, "x")
		})
		page.Want(t, width, any(123.0))
	})
	t.Run("an event occurs during rendering", func(t *testing.T) {
		var log []string
		p := render(t, func(c *react.Ctx) react.Node {
			n, set := react.UseState(c, 0)
			in := react.UseNodeRef(c)
			react.UseLayoutEffect(c, func() func() {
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
		render(t, func(c *react.Ctx) react.Node {
			items := []react.Node{react.CreateElement("li", react.Props{}, "1").Key(1), react.CreateElement("li", react.Props{}, "2").Key(2)}
			return react.Fragment(
				react.CreateElement("input", react.Props{"ref": react.UseNodeRef(c)}),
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
		p := render(t, func(c *react.Ctx) react.Node {
			return react.ErrorBoundary(func(err error) react.Node { return react.CreateElement("p", react.Props{"id": "err"}, err.Error()) }, react.CreateElement("a b", react.Props{}))
		})
		page.Want(t, strings.Contains(p.Text("err"), "createElement"), true)
	})
	t.Run("JS exceptions become panics", func(t *testing.T) {
		var got any
		p := render(t, func(c *react.Ctx) react.Node {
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
	t.Run("roots side by side keep their own states, and share contexts and stores", func(t *testing.T) {
		name := react.CreateContext("none")
		value, listeners := "old", []func(){}
		subscribe := func(onChange func()) func() { listeners = append(listeners, onChange); return nil }
		root := func(c *react.Ctx) react.Node {
			n, set := react.UseState(c, 0)
			shared := react.UseSyncExternalStore(c, subscribe, func() string { return value }, nil)
			return react.CreateElement("div", react.Props{}, react.CreateElement("output", react.Props{"id": "out"}, react.UseContext(c, name), " ", n, " ", shared), page.Button("inc", func() { set.Set(n + 1) }))
		}
		a := page.Mount(t, browser.Mount, name.Provider("a", react.CreateElement(root, react.Props{})))
		b := page.Mount(t, browser.Mount, name.Provider("b", react.CreateElement(root, react.Props{})))
		a.Click("inc")
		a.Click("inc")
		b.Click("inc")
		page.Want(t, a.Text("out"), "a 2 old")
		page.Want(t, b.Text("out"), "b 1 old")
		value = "new"
		for _, f := range listeners {
			f()
		}
		b.WaitUntil(func() bool { return a.Text("out") == "a 2 new" && b.Text("out") == "b 1 new" })
		browser.Mount(a.Root.Get("id").String(), "replaced")
		page.Settle()
		page.Want(t, a.Root.Get("textContent").String(), "replaced")
		page.Want(t, b.Text("out"), "b 1 new")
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

func TestMountHydrated(t *testing.T) {
	tests := []struct {
		name, html, id string
		kept           bool
	}{
		{"takes over the elements from the server", served.HTML, "_R_0_", true},
		{"renders into an empty element", "", "_r_0_", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var problems []string
			report := js.FuncOf(func(_ js.Value, a []js.Value) any {
				problems = append(problems, a[0].Get("error").Get("message").String())
				a[0].Call("preventDefault")
				return nil
			})
			defer report.Release()
			js.Global().Call("addEventListener", "error", report)
			defer js.Global().Call("removeEventListener", "error", report)
			var first js.Value
			p := page.Mount(t, func(id string, n react.Node) {
				root := js.Global().Get("document").Call("getElementById", id)
				root.Set("innerHTML", tt.html)
				first = root.Get("firstChild")
				browser.MountHydrated(id, n)
			}, react.CreateElement(served.Counter, react.Props{}))
			page.Want(t, p.ID("count").Equal(first), tt.kept)
			page.Want(t, p.Text("id"), tt.id)
			p.Click("count")
			page.Want(t, p.Text("count"), "1")
			browser.MountHydrated(p.Root.Get("id").String(), "next")
			page.Settle()
			page.Want(t, p.Root.Get("textContent").String(), "next")
			page.Want(t, strings.Join(problems, "\n"), "")
		})
	}
	t.Run("keeps the elements inside Suspense while a promise is pending", func(t *testing.T) {
		release := make(chan string)
		late := react.NewPromise(func() (string, error) { return <-release, nil })
		var first js.Value
		clicks := 0
		p := page.Mount(t, func(id string, n react.Node) {
			root := js.Global().Get("document").Call("getElementById", id)
			root.Set("innerHTML", `<!--$--><button id="late">late</button><!--/$-->`)
			first = root.Call("querySelector", "#late")
			browser.MountHydrated(id, n)
		}, react.Suspense("wait", react.CreateElement(func(c *react.Ctx) react.Node {
			return tag.Button(react.Props{"id": "late", "onClick": func() { clicks++ }}, react.Use(c, late))
		}, react.Props{})))
		page.Want(t, p.Root.Get("textContent").String(), "late")
		release <- "late"
		p.WaitUntil(func() bool { p.Click("late"); return clicks > 0 })
		page.Want(t, p.ID("late").Equal(first), true)
	})
}

func TestValueOf(t *testing.T) {
	t.Run("the element of a ref is the real DOM element", func(t *testing.T) {
		var got js.Value
		p := render(t, func(c *react.Ctx) react.Node {
			ref := react.UseNodeRef(c)
			react.UseLayoutEffect(c, func() func() {
				got = browser.ValueOf(ref.Node())
				return nil
			}, react.Deps{})
			return react.CreateElement("canvas", react.Props{"id": "c", "ref": ref})
		})
		page.Want(t, got.Equal(p.ID("c")), true)
	})
	t.Run("draws on a canvas", func(t *testing.T) {
		p := render(t, func(c *react.Ctx) react.Node {
			ref := react.UseNodeRef(c)
			react.UseLayoutEffect(c, func() func() {
				ctx := browser.ValueOf(ref.Node()).Call("getContext", "2d")
				ctx.Set("fillStyle", "#ff0000")
				ctx.Call("fillRect", 0, 0, 2, 2)
				return nil
			}, react.Deps{})
			return tag.Canvas(tag.CanvasProps{ID: "c", Ref: ref, Width: 2, Height: 2})
		})
		px := p.ID("c").Call("getContext", "2d").Call("getImageData", 0, 0, 1, 1).Get("data")
		page.Want(t, [4]int{px.Index(0).Int(), px.Index(1).Int(), px.Index(2).Int(), px.Index(3).Int()}, [4]int{255, 0, 0, 255})
	})
	t.Run("the target of an event", func(t *testing.T) {
		var same bool
		p := render(t, func(c *react.Ctx) react.Node {
			return page.Button("b", func(e *react.Event) { same = browser.ValueOf(e.Get("target").(*react.Object)).Equal(js.Global().Get("document").Call("getElementById", "b")) })
		})
		p.Click("b")
		page.Want(t, same, true)
	})
	t.Run("an object without a prototype", func(t *testing.T) {
		bare := js.Global().Get("Object").Call("create", nil)
		js.Global().Set("bare", bare)
		var same bool
		p := render(t, func(c *react.Ctx) react.Node {
			return page.Button("b", func(e *react.Event) { same = browser.ValueOf(e.Get("view", "bare").(*react.Object)).Equal(bare) })
		})
		p.Click("b")
		page.Want(t, same, true)
	})
	t.Run("undefined for an object that exists only inside React", func(t *testing.T) {
		var got js.Value
		p := render(t, func(c *react.Ctx) react.Node {
			return page.Button("b", func(e *react.Event) { got = browser.ValueOf(e.Object) })
		})
		p.Click("b")
		page.Want(t, got.IsUndefined(), true)
	})
	t.Run("null while the element is not on the screen", func(t *testing.T) {
		var got js.Value
		render(t, func(c *react.Ctx) react.Node {
			got = browser.ValueOf(react.UseNodeRef(c).Node())
			return "x"
		})
		page.Want(t, got.IsNull(), true)
	})
}
