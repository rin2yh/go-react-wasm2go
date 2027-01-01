//go:build js && wasm

package react_test

import (
	"errors"
	"testing"

	"github.com/rin2yh/goreact/internal/page"
	"github.com/rin2yh/goreact/react"
)

type readProps struct{ From *react.Promise[string] }

var read = react.Component(func(c *react.Ctx, p readProps) react.Node {
	return react.CreateElement("output", react.Props{"id": "out"}, c.Use(p.From))
})

func TestNewPromise(t *testing.T) {
	tests := []struct {
		name string
		f    func() (string, error)
	}{
		{"an error", func() (string, error) { return "", errBoom }},
		{"a panic", func() (string, error) { panic(errBoom) }},
	}
	for _, tt := range tests {
		t.Run(tt.name+" reaches ErrorBoundary", func(t *testing.T) {
			var got error
			from := react.NewPromise(tt.f)
			p := render(t, func(*react.Ctx) react.Node {
				return react.ErrorBoundary(func(err error) react.Node {
					got = err
					return react.CreateElement("p", react.Props{"id": "err"}, err.Error())
				}, react.Suspense("wait", react.CreateElement(read, readProps{from})))
			})
			p.WaitUntil(func() bool { return p.Root.Get("textContent").String() == "boom" })
			page.Want(t, errors.Is(got, errBoom), true)
		})
	}
}

func TestCtx_Use(t *testing.T) {
	t.Run("a promise that failed before shows no fallback", func(t *testing.T) {
		from := react.NewPromise(func() (string, error) { return "", errBoom })
		page.Settle()
		fallbacks := 0
		p := render(t, func(*react.Ctx) react.Node {
			return react.ErrorBoundary(func(err error) react.Node { return err.Error() },
				react.Suspense(react.CreateElement(react.Component(func(*react.Ctx) react.Node { fallbacks++; return nil }), react.Props{}), react.CreateElement(read, readProps{from})))
		})
		page.Want(t, p.Root.Get("textContent").String(), "boom")
		page.Want(t, fallbacks, 0)
	})
	t.Run("waits for a promise, which several components can read", func(t *testing.T) {
		release := make(chan string)
		from := react.NewPromise(func() (string, error) { return <-release, nil })
		p := render(t, func(*react.Ctx) react.Node {
			return react.Suspense(react.CreateElement("i", react.Props{"id": "wait"}, "wait"), react.CreateElement(read, readProps{from}), react.CreateElement(read, readProps{from}))
		})
		page.Want(t, p.Text("wait"), "wait")
		release <- "日本"
		p.WaitUntil(func() bool { return p.Root.Get("textContent").String() == "日本日本" })
	})
	t.Run("a promise that is ready shows no fallback", func(t *testing.T) {
		from := react.NewPromise(func() (string, error) { return "ready", nil })
		page.Settle()
		fallbacks := 0
		p := render(t, func(*react.Ctx) react.Node {
			return react.Suspense(react.CreateElement(react.Component(func(*react.Ctx) react.Node { fallbacks++; return nil }), react.Props{}), react.CreateElement(read, readProps{from}))
		})
		page.Want(t, p.Text("out"), "ready")
		page.Want(t, fallbacks, 0)
	})
	t.Run("reads a context inside an if", func(t *testing.T) {
		p := render(t, func(c *react.Ctx) react.Node {
			on, set := c.UseState(false)
			label := "off"
			if on {
				label = c.Use(theme)
			}
			return react.CreateElement("div", react.Props{}, react.CreateElement("output", react.Props{"id": "out"}, label), page.Button("on", func() { set.Set(true) }))
		})
		p.Click("on")
		page.Want(t, p.Text("out"), "default")
	})
}
