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
	names = map[string]js.Value{}
	app   *spa.App
	timer js.Value
	tick  js.Func
)

func now() float64 { return perf.Call("now").Float() }

// name は、繰り返し使うタグ名や属性名をJSの文字列に変換する手間を省く。
func name(s string) js.Value {
	v, ok := names[s]
	if !ok {
		v = js.ValueOf(s)
		names[s] = v
	}
	return v
}

func apply(o spa.Op) {
	add := func(v js.Value) { v.Set("__rid", o.ID); nodes[o.ID] = v }
	switch o.Code {
	case spa.Root:
		switch o.Name {
		case "root":
			add(doc.Call("getElementById", "root"))
		case "html":
			add(doc.Get("documentElement"))
		default:
			add(doc.Get(o.Name))
		}
	case spa.Element:
		if o.Value != "" {
			add(doc.Call("createElementNS", o.Value, name(o.Name)))
		} else {
			add(doc.Call("createElement", name(o.Name)))
		}
	case spa.Text:
		add(doc.Call("createTextNode", o.Value))
	case spa.Comment:
		add(doc.Call("createComment", o.Value))
	case spa.Data:
		nodes[o.ID].Set("data", o.Value)
	case spa.TextContent:
		nodes[o.ID].Set("textContent", o.Value)
	case spa.Attr:
		nodes[o.ID].Call("setAttribute", name(o.Name), o.Value)
	case spa.Unattr:
		nodes[o.ID].Call("removeAttribute", name(o.Name))
	case spa.Prop:
		nodes[o.ID].Set(o.Name, o.Value)
	case spa.Flag:
		nodes[o.ID].Set(o.Name, o.Arg == 1)
	case spa.Style:
		nodes[o.ID].Get("style").Call("setProperty", name(o.Name), o.Value)
	case spa.Insert:
		if o.Ref == 0 {
			parent, child := nodes[o.ID], nodes[o.Arg]
			// Reactは<title>を既存のものより前に置く。ページに元からある分はdom.js側から見えないので、ここで補う。
			if parent.Equal(doc.Get("head")) && child.Get("nodeName").String() == "TITLE" {
				parent.Call("insertBefore", child, parent.Call("querySelector", "title"))
			} else {
				parent.Call("appendChild", child)
			}
		} else {
			nodes[o.ID].Call("insertBefore", nodes[o.Arg], nodes[o.Ref])
		}
	case spa.Remove:
		nodes[o.ID].Call("remove")
	case spa.Free:
		delete(nodes, o.ID)
	case spa.Focus:
		nodes[o.ID].Call("focus")
	case spa.BindText:
		nodes[o.Arg] = nodes[o.ID].Get("firstChild")
		nodes[o.Arg].Set("__rid", o.Arg)
	case spa.Log:
		js.Global().Get("console").Call(o.Name, o.Value)
	}
}

// ページに見せる操作の数。残りは件数だけを渡す。
const preview = 6

func commit(cause string, start float64, u *spa.Update, err error) bool {
	if err != nil {
		js.Global().Call("onGoError", err.Error())
		return false
	}
	for _, o := range u.Ops {
		apply(o)
	}
	head := make([]any, min(preview, len(u.Ops)))
	for i := range head {
		head[i] = u.Ops[i].String()
	}
	timer = js.Global().Call("clearTimeout", timer)
	if u.Next >= 0 {
		timer = js.Global().Call("setTimeout", tick, u.Next)
	}
	js.Global().Call("onGoCommit", cause, now()-start, len(u.Ops), head)
	return u.Prevented
}

// busy は、反映中のfocus()などが同期的に起こすイベントの再入を防ぐ。
var busy bool

func onEvent(_ js.Value, args []js.Value) any {
	if busy {
		return nil
	}
	e := args[0]
	ev, ok := read(e)
	if !ok {
		return nil
	}
	busy = true
	defer func() { busy = false }()
	start := now()
	u, err := app.Dispatch(ev)
	if commit(ev.Type, start, u, err) {
		e.Call("preventDefault")
	}
	return nil
}

// boot は、ページが appBundle を用意していればそれを、なければ埋め込みのアプリを起動する。
func boot() (*spa.App, *spa.Update, error) {
	b := js.Global().Get("appBundle")
	if b.IsUndefined() {
		return spa.Start()
	}
	a, err := spa.New()
	if err != nil {
		return nil, nil, err
	}
	code := make([]byte, b.Length())
	js.CopyBytesToGo(code, b)
	u, err := a.Load(code)
	return a, u, err
}

func main() {
	tick = js.FuncOf(func(js.Value, []js.Value) any {
		start := now()
		u, err := app.Tick()
		commit("timer", start, u, err)
		return nil
	})
	listen()
	start := now()
	a, u, err := boot()
	app = a
	commit("createRoot", start, u, err)
	select {}
}
