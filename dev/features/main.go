//go:build js && wasm

package main

import (
	"maps"

	"github.com/rin2yh/goreact/browser"
	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

var arrive chan struct{}

func load(name string) *react.Promise[string] {
	arrived := make(chan struct{}, 1)
	arrive = arrived
	return react.NewPromise(func() (string, error) {
		<-arrived
		return name + " 日本語", nil
	})
}

var (
	count     int
	added     int
	listeners = map[int]func(){}
)

func subscribe(onChange func()) func() {
	added++
	id := added
	listeners[id] = onChange
	return func() { delete(listeners, id) }
}

func current() int { return count }

func add(*react.Event) {
	count++
	for f := range maps.Values(listeners) {
		f()
	}
}

var theme = react.CreateContext("light")

type pageProps struct {
	from *react.Promise[string]
	dark bool
}

func page(c *react.Ctx, p pageProps) react.Node {
	text := react.Use(c, p.from)
	var mode react.Node
	if p.dark {
		mode = tag.B(react.Use(c, theme))
	}
	return tag.Article(react.Props{"id": "page"}, text, mode)
}

func button(id string, click func()) react.Node {
	return tag.Button(tag.ButtonProps{ID: id, OnClick: func(*react.Event) { click() }}, id)
}

func tabs(c *react.Ctx, first *react.Promise[string]) react.Node {
	from, setFrom := react.UseState(c, first)
	pending, start := react.UseTransition(c)
	dark, setDark := react.UseState(c, false)
	state := "false"
	if pending {
		state = "true"
	}
	return tag.Section(
		tag.Output(tag.OutputProps{ID: "pending"}, state),
		button("move", func() { start(func() { setFrom.Set(load("news")) }) }),
		button("reload", func() { setFrom.Set(load("again")) }),
		button("dark", func() { setDark.Set(!dark) }),
		button("arrive", func() { arrive <- struct{}{} }),
		react.Suspense(
			tag.P(tag.PProps{ID: "wait"}, "wait"),
			react.CreateElement(page, pageProps{from, dark}),
		),
	)
}

func dialog(c *react.Ctx) react.Node {
	open, setOpen := react.UseState(c, false)
	clicks, setClicks := react.UseState(c, 0)
	input := react.UseNodeRef(c)
	react.UseEffect(c, func() func() {
		if open {
			input.Focus()
		}
		return nil
	}, react.Deps{open})
	var form react.Node
	if open {
		form = react.CreatePortal(tag.Form(
			tag.FormProps{ID: "dialog"},
			tag.Input(tag.InputProps{ID: "name", Ref: input}),
			tag.Button(
				tag.ButtonProps{
					ID:      "close",
					Type:    "button",
					OnClick: func(*react.Event) { setOpen.Set(false) },
				},
				react.Use(c, theme),
			),
		), "dialogs")
	}
	return tag.Section(
		tag.SectionProps{OnClick: func(*react.Event) { setClicks.Update(func(n int) int { return n + 1 }) }},
		button("open", func() { setOpen.Set(true) }),
		tag.Output(tag.OutputProps{ID: "clicks"}, clicks),
		form,
	)
}

func search(c *react.Ctx) react.Node {
	text, setText := react.UseState(c, "")
	query := react.UseDeferredValue(c, text)
	return tag.Section(
		tag.Input(tag.InputProps{
			ID:       "search",
			Value:    text,
			OnChange: func(e *react.Event) { setText.Set(e.Value()) },
		}),
		tag.Output(tag.OutputProps{ID: "query"}, query),
	)
}

func counter(c *react.Ctx) react.Node {
	n := react.UseSyncExternalStore(c, subscribe, current, nil)
	return tag.Button(tag.ButtonProps{ID: "add", OnClick: add}, n)
}

func main() {
	browser.Mount("second", react.Fragment(
		react.CreateElement(dialog, react.Props{}),
		react.CreateElement(counter, react.Props{}),
	))
	browser.Render("root", theme.Provider("dark",
		react.CreateElement(tabs, load("home")),
		react.CreateElement(dialog, react.Props{}),
		react.CreateElement(search, react.Props{}),
		react.CreateElement(counter, react.Props{}),
	))
}
