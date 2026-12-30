//go:build js && wasm

package main

import "github.com/rin2yh/go-react-wasm2go/react"

const (
	rowHeight  = 20
	viewHeight = 600
	extraRows  = 5
)

var fixedRow = react.Memo(func(p rowProps) react.Node { return line(p, P{"style": P{"height": rowHeight}}) })

// Window は、window.jsx と同じもの。見える分の行だけを描画する。
func Window() react.Node {
	n, setN := react.UseState(0)
	rows, setRows := react.UseState[[]item](nil)
	sel, pick := react.UseState(0)
	key, setKey := react.UseState(0)
	top, setTop := react.UseState(0) // 一番上に見えている行
	from := min(max(0, top-extraRows), len(rows))
	to := min(len(rows), top+viewHeight/rowHeight+extraRows)
	list := make([]react.Node, 0, to-from)
	for _, r := range rows[from:to] {
		list = append(list, react.C(fixedRow, rowProps{r, r.id == sel, pick.Set}).Key(r.id))
	}
	scroll := func(e *react.Event) {
		y, _ := e.Get("currentTarget", "scrollTop").(float64)
		setTop.Set(int(y) / rowHeight)
	}
	return H("div", nil,
		H("button", P{"id": "inc", "onClick": func() { setN.Set(n + 1) }}, n),
		H("button", P{"id": "create", "onClick": func() { setRows.Set(items()) }}, "create"),
		H("button", P{"id": "update", "onClick": func() { setRows.Set(bump(rows)) }}, "update"),
		H("button", P{"id": "select", "onClick": func() { pick.Set(sel%1000 + 1) }}, "select"),
		H("button", P{"id": "clear", "onClick": func() { setRows.Set(nil) }}, "clear"),
		H("button", P{"id": "mount", "onClick": func() { setRows.Set(items()); setKey.Set(key + 1) }}, "mount"),
		H("div", P{"id": "view", "style": P{"height": viewHeight, "overflow": "auto"}, "onScroll": scroll},
			H("ul", P{"key": key, "style": P{"boxSizing": "border-box", "margin": 0, "height": len(rows) * rowHeight, "paddingTop": from * rowHeight}}, list)))
}
