package app

import (
	"github.com/rin2yh/goreact/examples/todo/app"
	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

var greeting = react.Component(func(c *react.Ctx) react.Node {
	id := c.UseID()
	name, setName := c.UseState("")
	hello := "Hello"
	if name != "" {
		hello += ", " + name
	}
	return tag.Section(
		tag.Label(tag.LabelProps{HtmlFor: id}, "Name"),
		tag.Input(tag.InputProps{
			ID:       id,
			Value:    name,
			OnChange: func(e *react.Event) { setName.Set(e.Value()) },
		}),
		tag.P(tag.PProps{ID: "hello"}, hello),
	)
})

var Page = react.Component(func(c *react.Ctx) react.Node {
	return react.Fragment(
		react.CreateElement(greeting, react.Props{}),
		react.CreateElement(app.App, react.Props{}),
	)
})
