// Package rows は、bench/rows.jsx と同じものをGoで書いたベンチマーク。
package rows

import (
	"fmt"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/react"
)

type P = react.P

var H = react.H

type item struct {
	id    int
	label string
}

type rowProps struct {
	r    item
	on   bool
	pick func(int)
}

var row = react.Memo(func(p rowProps) react.Node { return line(p, P{}) })

// line は1行を作る。li は、liに付けるほかのprops。
func line(p rowProps, li P) react.Node {
	li["className"] = ""
	if p.on {
		li["className"] = "done"
	}
	return H("li", li, H("span", nil, p.r.id), H("a", P{"onClick": func() { p.pick(p.r.id) }}, p.r.label), H("button", nil, "x"))
}

func items() []item {
	r := make([]item, 1000)
	for i := range r {
		r[i] = item{i + 1, fmt.Sprint("row ", i)}
	}
	return r
}

// bump は、10行に1行のラベルを変える。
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
		list[i] = react.C(row, rowProps{r, r.id == sel, pick.Set}).Key(r.id)
	}
	return H("div", nil,
		H("button", P{"id": "inc", "onClick": func() { setN.Set(n + 1) }}, n),
		H("button", P{"id": "create", "onClick": func() { setRows.Set(items()) }}, "create"),
		H("button", P{"id": "update", "onClick": func() { setRows.Set(bump(rows)) }}, "update"),
		H("button", P{"id": "select", "onClick": func() { pick.Set(sel%1000 + 1) }}, "select"),
		H("button", P{"id": "clear", "onClick": func() { setRows.Set(nil) }}, "clear"),
		H("button", P{"id": "mount", "onClick": func() { setRows.Set(items()); setKey.Set(key + 1) }}, "mount"),
		H("ul", P{"key": key}, list))
}
