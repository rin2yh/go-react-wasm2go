//go:build js && wasm

package main

import "github.com/rin2yh/go-react-wasm2go/react"

const (
	rowHeight  = 20
	viewHeight = 600
	extraRows  = 5
)

var fixedRow = react.Memo(func(p rowProps) react.Node { return line(p, Props{"style": Props{"height": rowHeight}}) })

func Window() react.Node {
	n, setN := react.UseState(0)
	rows, setRows := react.UseState[[]item](nil)
	sel, pick := react.UseState(0)
	key, setKey := react.UseState(0)
	top, setTop := react.UseState(0)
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
	return react.CreateElement("div", Props{},
		react.CreateElement("button", Props{"id": "inc", "onClick": func() { setN.Set(n + 1) }}, n),
		react.CreateElement("button", Props{"id": "create", "onClick": func() { setRows.Set(items()) }}, "create"),
		react.CreateElement("button", Props{"id": "update", "onClick": func() { setRows.Set(bump(rows)) }}, "update"),
		react.CreateElement("button", Props{"id": "select", "onClick": func() { pick.Set(sel%1000 + 1) }}, "select"),
		react.CreateElement("button", Props{"id": "clear", "onClick": func() { setRows.Set(nil) }}, "clear"),
		react.CreateElement("button", Props{"id": "mount", "onClick": func() { setRows.Set(items()); setKey.Set(key + 1) }}, "mount"),
		react.CreateElement("div", Props{"id": "view", "style": Props{"height": viewHeight, "overflow": "auto"}, "onScroll": scroll},
			react.CreateElement("ul", Props{"key": key, "style": Props{"boxSizing": "border-box", "margin": 0, "height": len(rows) * rowHeight, "paddingTop": from * rowHeight}}, list)))
}
