//go:build js && wasm

package main

import (
	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

const (
	rowHeight  = 20
	viewHeight = 600
	extraRows  = 5
)

var fixedRow = react.Component(func(_ *react.Ctx, p rowProps) react.Node { return line(p, tag.LiProps{Style: react.Props{"height": rowHeight}}) }, react.Memo())

var Window = react.Component(func(c *react.Ctx) react.Node {
	n, setN := c.UseState(0)
	rows, setRows := c.UseState[[]item](nil)
	sel, pick := c.UseState(0)
	key, setKey := c.UseState(0)
	top, setTop := c.UseState(0)
	from := min(max(0, top-extraRows), len(rows))
	to := min(len(rows), top+viewHeight/rowHeight+extraRows)
	list := make([]react.Node, 0, to-from)
	for _, r := range rows[from:to] {
		list = append(list, react.CreateElement(fixedRow, rowProps{r, r.id == sel, pick.Set}).Key(r.id))
	}
	scroll := func(e *react.Event) {
		y, _ := e.Get("currentTarget", "scrollTop").(float64)
		setTop.Set(int(y) / rowHeight)
	}
	return tag.Div(
		tag.Button(tag.ButtonProps{ID: "inc", OnClick: func(*react.Event) { setN.Set(n + 1) }}, n),
		tag.Button(tag.ButtonProps{ID: "create", OnClick: func(*react.Event) { setRows.Set(items()) }}, "create"),
		tag.Button(tag.ButtonProps{ID: "update", OnClick: func(*react.Event) { setRows.Set(bump(rows)) }}, "update"),
		tag.Button(tag.ButtonProps{ID: "select", OnClick: func(*react.Event) { pick.Set(sel%1000 + 1) }}, "select"),
		tag.Button(tag.ButtonProps{ID: "clear", OnClick: func(*react.Event) { setRows.Set(nil) }}, "clear"),
		tag.Button(tag.ButtonProps{ID: "mount", OnClick: func(*react.Event) { setRows.Set(items()); setKey.Set(key + 1) }}, "mount"),
		tag.Div(tag.DivProps{ID: "view", Style: react.Props{"height": viewHeight, "overflow": "auto"}, OnScroll: scroll},
			tag.Ul(tag.UlProps{Key: key, Style: react.Props{"boxSizing": "border-box", "margin": 0, "height": len(rows) * rowHeight, "paddingTop": from * rowHeight}}, list),
		),
	)
})
