package served

import (
	_ "embed"

	"github.com/rin2yh/goreact/react"
)

//go:embed counter.html
var HTML string

var Counter = react.Component(func(c *react.Ctx) react.Node {
	n, set := c.UseState(0)
	id := c.UseID()
	return react.Fragment(
		react.CreateElement("button", react.Props{"id": "count", "onClick": func() { set.Set(n + 1) }}, n),
		react.CreateElement("output", react.Props{"id": "id"}, id))
})
