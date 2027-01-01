//go:build js && wasm

package main

import (
	"fmt"

	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

type item struct {
	id    int
	label string
}

type rowProps struct {
	r    item
	on   bool
	pick func(int)
}

var row = react.Component(func(_ *react.Ctx, p rowProps) react.Node { return line(p, tag.LiProps{}) }, react.Memo())

func line(p rowProps, li tag.LiProps) react.Node {
	if p.on {
		li.ClassName = "done"
	}
	return tag.Li(li, tag.Span(p.r.id), tag.A(tag.AProps{OnClick: func(*react.Event) { p.pick(p.r.id) }}, p.r.label), tag.Button("x"))
}

func items() []item {
	r := make([]item, 1000)
	for i := range r {
		r[i] = item{i + 1, fmt.Sprint("row ", i)}
	}
	return r
}

func bump(rows []item) []item {
	next := append([]item(nil), rows...)
	for i := 0; i < len(next); i += 10 {
		next[i].label += "!"
	}
	return next
}

var App = react.Component(func(c *react.Ctx) react.Node {
	n, setN := c.UseState(0)
	rows, setRows := c.UseState[[]item](nil)
	sel, pick := c.UseState(0)
	key, setKey := c.UseState(0)
	list := make([]react.Node, len(rows))
	for i, r := range rows {
		list[i] = react.CreateElement(row, rowProps{r, r.id == sel, pick.Set}).Key(r.id)
	}
	return tag.Div(
		tag.Button(tag.ButtonProps{ID: "inc", OnClick: func(*react.Event) { setN.Set(n + 1) }}, n),
		tag.Button(tag.ButtonProps{ID: "create", OnClick: func(*react.Event) { setRows.Set(items()) }}, "create"),
		tag.Button(tag.ButtonProps{ID: "update", OnClick: func(*react.Event) { setRows.Set(bump(rows)) }}, "update"),
		tag.Button(tag.ButtonProps{ID: "select", OnClick: func(*react.Event) { pick.Set(sel%1000 + 1) }}, "select"),
		tag.Button(tag.ButtonProps{ID: "clear", OnClick: func(*react.Event) { setRows.Set(nil) }}, "clear"),
		tag.Button(tag.ButtonProps{ID: "mount", OnClick: func(*react.Event) { setRows.Set(items()); setKey.Set(key + 1) }}, "mount"),
		tag.Ul(tag.UlProps{Key: key}, list),
	)
})
