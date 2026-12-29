//go:build js && wasm

// ブラウザ側。Reactが出したDOM操作を本物のDOMへ反映し、イベントを送り返す。
package main

import (
	"syscall/js"

	"github.com/rin2yh/react-go/wasm2go-spa/go/spa"
)

var (
	doc   = js.Global().Get("document")
	perf  = js.Global().Get("performance")
	nodes = map[int]js.Value{}
	app   *spa.App
	timer js.Value
	tick  js.Func
)

func now() float64 { return perf.Call("now").Float() }

func apply(o spa.Op) {
	id := o.ID()
	str := func(i int) string { return o[i].(string) }
	add := func(v js.Value) { v.Set("__rid", id); nodes[id] = v }
	switch o.Name() {
	case "root":
		add(doc.Call("getElementById", "root"))
	case "element":
		if ns := str(3); ns != "" {
			add(doc.Call("createElementNS", ns, str(2)))
		} else {
			add(doc.Call("createElement", str(2)))
		}
	case "text":
		add(doc.Call("createTextNode", str(2)))
	case "comment":
		add(doc.Call("createComment", str(2)))
	case "data":
		nodes[id].Set("data", str(2))
	case "attr":
		nodes[id].Call("setAttribute", str(2), str(3))
	case "unattr":
		nodes[id].Call("removeAttribute", str(2))
	case "prop":
		nodes[id].Set(str(2), o[3])
	case "style":
		nodes[id].Get("style").Call("setProperty", str(2), str(3))
	case "insert":
		ref := js.Null()
		if r := int(o[3].(float64)); r != 0 {
			ref = nodes[r]
		}
		nodes[id].Call("insertBefore", nodes[int(o[2].(float64))], ref)
	case "remove":
		nodes[id].Call("remove")
		forget(nodes[id])
	case "focus":
		nodes[id].Call("focus")
	case "log":
		js.Global().Get("console").Call(str(2), str(3))
	}
}

func forget(v js.Value) {
	if id := v.Get("__rid"); id.Type() == js.TypeNumber {
		delete(nodes, id.Int())
	}
	for c := v.Get("firstChild"); !c.IsNull(); c = c.Get("nextSibling") {
		forget(c)
	}
}

func commit(cause string, start float64, u *spa.Update, err error) bool {
	if err != nil {
		js.Global().Call("onGoError", err.Error())
		return false
	}
	ops := make([]any, len(u.Ops))
	for i, o := range u.Ops {
		apply(o)
		ops[i] = []any(o)
	}
	timer = js.Global().Call("clearTimeout", timer)
	if u.Next >= 0 {
		timer = js.Global().Call("setTimeout", tick, u.Next)
	}
	js.Global().Call("onGoCommit", cause, now()-start, ops)
	return u.Prevented
}

// busy は、反映中のfocus()などが同期的に起こすイベントの再入を防ぐ。
var busy bool

func onEvent(_ js.Value, args []js.Value) any {
	e := args[0]
	id := e.Get("target").Get("__rid")
	if busy || id.Type() != js.TypeNumber {
		return nil
	}
	busy = true
	defer func() { busy = false }()
	start := now()
	t := e.Get("target")
	ev := spa.Event{Type: e.Get("type").String(), Target: id.Int(), Init: map[string]any{}}
	if v := t.Get("value"); v.Type() == js.TypeString {
		s := v.String()
		ev.Value = &s
	}
	if v := t.Get("checked"); v.Type() == js.TypeBoolean {
		b := v.Bool()
		ev.Checked = &b
	}
	for _, k := range []string{"key", "code"} {
		if v := e.Get(k); v.Type() == js.TypeString {
			ev.Init[k] = v.String()
		}
	}
	for _, k := range []string{"clientX", "clientY", "button", "detail", "keyCode", "charCode"} {
		if v := e.Get(k); v.Type() == js.TypeNumber {
			ev.Init[k] = v.Float()
		}
	}
	for _, k := range []string{"ctrlKey", "shiftKey", "altKey", "metaKey", "isComposing"} {
		if v := e.Get(k); v.Type() == js.TypeBoolean {
			ev.Init[k] = v.Bool()
		}
	}
	u, err := app.Dispatch(ev)
	if commit(ev.Type, start, u, err) {
		e.Call("preventDefault")
	}
	return nil
}

func main() {
	tick = js.FuncOf(func(js.Value, []js.Value) any {
		start := now()
		u, err := app.Tick()
		commit("timer", start, u, err)
		return nil
	})
	start := now()
	a, u, err := spa.Start()
	app = a
	commit("createRoot", start, u, err)
	h := js.FuncOf(onEvent)
	for _, t := range []string{"click", "input", "change", "submit", "keydown", "keyup", "focusin", "focusout"} {
		nodes[u.Ops[0].ID()].Call("addEventListener", t, h)
	}
	select {}
}
