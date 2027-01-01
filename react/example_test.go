package react_test //nolint:testpair // react_test.go is limited to builds for the browser, so this is separate to show the examples on pkg.go.dev

import (
	"fmt"
	"time"

	"github.com/rin2yh/goreact/react"
)

func ExampleCreateElement() {
	type props struct{ Name string }
	greeting := react.Component(func(c *react.Ctx, p props) react.Node {
		return react.CreateElement("p", react.Props{}, "Hello, ", p.Name)
	})
	_ = react.CreateElement(greeting, props{Name: "Gopher"})
}

func ExampleCtx_UseState() {
	counter := react.Component(func(c *react.Ctx) react.Node {
		n, setN := c.UseState(0)
		return react.CreateElement("button", react.Props{"onClick": func() { setN.Set(n + 1) }}, "count: ", n)
	})
	_ = react.CreateElement(counter, react.Props{})
}

func ExampleEvent_Value() {
	form := react.Component(func(c *react.Ctx) react.Node {
		name, setName := c.UseState("")
		return react.CreateElement("label", react.Props{}, "Name",
			react.CreateElement("input", react.Props{
				"value":    name,
				"onChange": func(e *react.Event) { setName.Set(e.Value()) },
			}))
	})
	_ = react.CreateElement(form, react.Props{})
}

func ExampleCtx_UseEffect() {
	clock := react.Component(func(c *react.Ctx) react.Node {
		now, setNow := c.UseState(time.Now())
		c.UseEffect(func() func() {
			t, done := time.NewTicker(time.Second), make(chan struct{})
			go func() {
				for {
					select {
					case v := <-t.C:
						setNow.Set(v)
					case <-done:
						return
					}
				}
			}()
			return func() { t.Stop(); close(done) }
		}, react.Deps{})
		return react.CreateElement("time", react.Props{}, now.Format(time.TimeOnly))
	})
	_ = react.CreateElement(clock, react.Props{})
}

func ExampleElement_Key() {
	list := react.Component(func(c *react.Ctx, names []string) react.Node {
		items := make([]react.Node, len(names))
		for i, n := range names {
			items[i] = react.CreateElement("li", react.Props{}, n).Key(n)
		}
		return react.CreateElement("ul", react.Props{}, items)
	})
	_ = react.CreateElement(list, []string{"a", "b"})
}

func ExampleErrorBoundary() {
	broken := react.Component(func(c *react.Ctx) react.Node { panic("broken") })
	_ = react.ErrorBoundary(func(err error) react.Node {
		return react.CreateElement("p", react.Props{}, fmt.Sprint("Cannot display: ", err))
	}, react.CreateElement(broken, react.Props{}))
}

func ExampleSuspense() {
	type props struct{ Text *react.Promise[string] }
	article := react.Component(func(c *react.Ctx, p props) react.Node {
		return react.CreateElement("p", react.Props{}, c.Use(p.Text))
	})
	text := react.NewPromise(func() (string, error) {
		time.Sleep(time.Second)
		return "Hello", nil
	})
	_ = react.Suspense("Loading", react.CreateElement(article, props{text}))
}

func ExampleCreatePortal() {
	dialog := react.Component(func(c *react.Ctx) react.Node {
		open, setOpen := c.UseState(false)
		var box react.Node
		if open {
			box = react.CreatePortal(react.CreateElement("div", react.Props{"role": "dialog"}, "Hello"), "dialogs")
		}
		return react.Fragment(react.CreateElement("button", react.Props{"onClick": func() { setOpen.Set(true) }}, "Open"), box)
	})
	_ = react.CreateElement(dialog, react.Props{})
}
