//go:build js && wasm

package main

import (
	"fmt"

	"github.com/rin2yh/go-react-wasm2go/react"
)

type Props = react.Props

type item struct {
	id    int
	label string
}

type rowProps struct {
	r    item
	on   bool
	pick func(int)
}

var row = react.Memo(func(p rowProps) react.Node { return line(p, Props{}) })

func line(p rowProps, li Props) react.Node {
	li["className"] = ""
	if p.on {
		li["className"] = "done"
	}
	return react.CreateElement("li", li, react.CreateElement("span", Props{}, p.r.id), react.CreateElement("a", Props{"onClick": func() { p.pick(p.r.id) }}, p.r.label), react.CreateElement("button", Props{}, "x"))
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

func App() react.Node {
	n, setN := react.UseState(0)
	rows, setRows := react.UseState[[]item](nil)
	sel, pick := react.UseState(0)
	key, setKey := react.UseState(0)
	list := make([]react.Node, len(rows))
	for i, r := range rows {
		list[i] = react.CreateElement(row, rowProps{r, r.id == sel, pick.Set}).Key(r.id)
	}
	return react.CreateElement("div", Props{},
		react.CreateElement("button", Props{"id": "inc", "onClick": func() { setN.Set(n + 1) }}, n),
		react.CreateElement("button", Props{"id": "create", "onClick": func() { setRows.Set(items()) }}, "create"),
		react.CreateElement("button", Props{"id": "update", "onClick": func() { setRows.Set(bump(rows)) }}, "update"),
		react.CreateElement("button", Props{"id": "select", "onClick": func() { pick.Set(sel%1000 + 1) }}, "select"),
		react.CreateElement("button", Props{"id": "clear", "onClick": func() { setRows.Set(nil) }}, "clear"),
		react.CreateElement("button", Props{"id": "mount", "onClick": func() { setRows.Set(items()); setKey.Set(key + 1) }}, "mount"),
		react.CreateElement("ul", Props{"key": key}, list))
}
