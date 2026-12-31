package served

import (
	_ "embed"

	"github.com/rin2yh/goreact/react"
)

//go:embed counter.html
var HTML string

func Counter(c *react.Ctx) react.Node {
	n, set := react.UseState(c, 0)
	id := react.UseID(c)
	return react.Fragment(
		react.CreateElement("button", react.Props{"id": "count", "onClick": func() { set.Set(n + 1) }}, n),
		react.CreateElement("output", react.Props{"id": "id"}, id))
}
