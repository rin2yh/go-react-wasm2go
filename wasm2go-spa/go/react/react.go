// Package react は、本物のReactの上で動くコンポーネントをGoで書くためのもの。
// 描画、hooks、差分の計算はすべてReactが行い、Goの関数はReactから呼ばれる。
package react

import (
	"reflect"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/js"
)

// Node は描画できる値。nil、文字列、数、*Element、それらのスライス。
type Node = any

// P はHTML要素のprops。名前はReactと同じ（className, onClick, ...）。
type P map[string]any

// Element はReactの要素。
type Element struct {
	parts func(rt *Runtime) (typ, props js.Value)
	key   any
}

func (e *Element) build(rt *Runtime) js.Value {
	typ, props := e.parts(rt)
	key := js.Undefined
	if e.key != nil {
		key = rt.node(e.key)
	}
	v, thrown := rt.vm.Call(rt.table[fnElement], typ, props, key)
	if thrown {
		panic(jsError{rt.take(v)})
	}
	return v
}

// Key は、リストの中で要素を見分けるためのkeyを付ける。
func (e *Element) Key(k any) *Element { e.key = k; return e }

func (rt *Runtime) children(c []Node) js.Value {
	if len(c) == 1 {
		return rt.node(c[0])
	}
	return rt.node(c)
}

// H はHTML要素を作る。
func H(tag string, props P, children ...Node) *Element {
	return &Element{key: props["key"], parts: func(rt *Runtime) (js.Value, js.Value) {
		return rt.vm.String(tag), rt.props(props, children)
	}}
}

// Fragment は、余分な要素を挟まずに子を並べる。
func Fragment(children ...Node) *Element {
	return &Element{parts: func(rt *Runtime) (js.Value, js.Value) {
		return rt.raw(rt.static(fnFragment)), rt.props(nil, children)
	}}
}

// ErrorBoundary は、中で起きたpanicや例外を受け止めて fallback を描画する。
func ErrorBoundary(fallback func(error) Node, children ...Node) *Element {
	return &Element{parts: func(rt *Runtime) (js.Value, js.Value) {
		f := rt.fn(func(a []any) any { return fallback(toError(unbox(a[0]))) })
		return rt.raw(rt.static(fnErrorBoundary)), rt.vm.Object([]string{"fallback", "children"}, []js.Value{f, rt.children(children)})
	}}
}

type renderer interface {
	render(props any) Node
	ident() any
}

type component[T any] struct{ f func(T) Node }

func (c component[T]) render(p any) Node { v, _ := p.(T); return c.f(v) }
func (c component[T]) ident() any {
	return funcID{reflect.TypeFor[component[T]](), closure(reflect.ValueOf(c.f))}
}

type component0 struct{ f func() Node }

func (c component0) render(any) Node { return c.f() }
func (c component0) ident() any {
	return funcID{reflect.TypeFor[component0](), closure(reflect.ValueOf(c.f))}
}

// C は、Goの関数をコンポーネントとする要素を作る。Reactは関数ごとに別のコンポーネントとして扱う。
func C[T any](f func(T) Node, props T) *Element { return use(f, component[T]{f}, props) }

// C0 は、propsを取らないコンポーネントの要素を作る。
func C0(f func() Node) *Element { return use(f, component0{f}, nil) }

func use(f any, c renderer, props any) *Element {
	return &Element{parts: func(rt *Runtime) (js.Value, js.Value) {
		return rt.raw(rt.component(f)), rt.vm.Object([]string{"f", "p"}, []js.Value{rt.box(c), rt.box(props)})
	}}
}

var memos sync.Map // Memoが返した関数の番地 → 元の関数

// Memo は、propsが等しければ再描画しないコンポーネントを返す。パッケージの変数に入れて使う。
func Memo[T any](f func(T) Node) func(T) Node {
	m := func(p T) Node { return f(p) }
	memos.Store(closure(reflect.ValueOf(m)), f)
	return m
}

func (rt *Runtime) component(f any) *Object {
	r := reflect.ValueOf(f)
	k := r.Pointer()
	inner, memo := memos.Load(closure(r))
	if memo {
		k = uintptr(closure(r))
		r = reflect.ValueOf(inner)
	}
	t := rt.types[k]
	if t == nil {
		name := runtime.FuncForPC(r.Pointer()).Name()
		name = name[strings.LastIndexByte(name, '.')+1:]
		t = rt.call(fnComponent, rt.vm.String(name), js.Bool(memo)).(*Object)
		rt.types[k] = t
	}
	return t
}

// Deps は、前回と比べる値。nilなら毎回実行し、空なら最初だけ実行する。
type Deps []any

func (rt *Runtime) deps(d Deps) js.Value {
	if d == nil {
		return js.Undefined
	}
	a := make([]js.Value, len(d))
	for i, v := range d {
		a[i] = rt.box(v)
	}
	return rt.vm.Array(a)
}

// Setter はstateを変える。どのgoroutineから使ってもよい。
// 中の関数は描画のたびに変わらないので、memo化したコンポーネントにそのまま渡せる。
type Setter[T any] struct {
	Set    func(T)
	Update func(func(T) T) // 最新の値から次の値を作る
}

// invoke は、次の区切りでJSのsetterを呼ぶ。
func (rt *Runtime) invoke(set *Object, x func() js.Value) {
	rt.Post(func() { rt.call(fnInvoke, rt.raw(set), x()) })
}

func UseState[T any](init T) (T, Setter[T]) {
	rt := current()
	r := rt.call(fnUseState, rt.box(init), rt.fn(func(a []any) any {
		set := a[0].(*Object)
		return box{Setter[T]{
			Set: func(v T) { rt.invoke(set, func() js.Value { return rt.box(v) }) },
			Update: func(f func(T) T) {
				rt.invoke(set, func() js.Value { return rt.fn(func(a []any) any { return box{f(as[T](a[0]))} }) })
			},
		}}
	})).([]any)
	return as[T](r[0]), as[Setter[T]](r[1])
}

// UseReducer が返すdispatchは、描画のたびに変わらない。どのgoroutineから呼んでもよい。
func UseReducer[S, A any](reducer func(S, A) S, init S) (S, func(A)) {
	rt := current()
	r := rt.call(fnUseReducer, rt.box(init), rt.fn(func(a []any) any {
		set := a[0].(*Object)
		return box{func(v A) { rt.invoke(set, func() js.Value { return rt.box(v) }) }}
	}), rt.fn(func(a []any) any { return box{reducer(as[S](a[0]), as[A](a[1]))} })).([]any)
	return as[S](r[0]), as[func(A)](r[1])
}

func UseMemo[T any](f func() T, deps Deps) T {
	rt := current()
	return as[T](rt.call(fnUseMemo, rt.fn(func([]any) any { return box{f()} }), rt.deps(deps)))
}

// UseCallback は、depsが変わるまで同じ関数を返す。
func UseCallback[F any](f F, deps Deps) F { return UseMemo(func() F { return f }, deps) }

func effect(fn int, f func() func(), deps Deps) {
	rt := current()
	rt.call(fn, rt.fn(func([]any) any {
		if c := f(); c != nil {
			return jsFunc(func([]any) any { c(); return nil })
		}
		return undefined
	}), rt.deps(deps))
}

// UseEffect は、画面に反映されたあとに f を実行する。fが返す関数は後始末で、なければnil。
func UseEffect(f func() func(), deps Deps) { effect(fnUseEffect, f, deps) }

func UseLayoutEffect(f func() func(), deps Deps) { effect(fnUseLayoutEffect, f, deps) }

func UseID() string { return current().call(fnUseID).(string) }

// Ref は、変えても再描画されない値。
type Ref[T any] struct{ Current T }

func UseRef[T any](init T) *Ref[T] { return useRef(func() *Ref[T] { return &Ref[T]{init} }) }

func useRef[T any](make func() *T) *T {
	rt := current()
	return as[*T](rt.call(fnUseRef, rt.fn(func([]any) any { return box{make()} })))
}

// NodeRef はDOMノードへの参照。propsの "ref" に渡す。
type NodeRef struct{ _ byte }

func UseNodeRef() *NodeRef { return useRef(func() *NodeRef { return &NodeRef{} }) }

// Node は、画面にある間だけDOMノードを返す。なければnil。
func (r *NodeRef) Node() *Object {
	o, _ := get(current(), boxed{r}, []string{"current"}).(*Object)
	return o
}

func (r *NodeRef) Focus() {
	if n := r.Node(); n != nil {
		n.Call("focus")
	}
}

// Context は、途中のコンポーネントを通さずに値を渡す。
type Context[T any] struct{ def T }

// CreateContext はパッケージの変数に入れて使う。
func CreateContext[T any](def T) *Context[T] { return &Context[T]{def} }

func (c *Context[T]) object(rt *Runtime) *Object {
	k := uintptr(unsafe.Pointer(c))
	o := rt.types[k]
	if o == nil {
		o = rt.call(fnCreateContext, rt.box(c.def)).(*Object)
		rt.types[k] = o
	}
	return o
}

func (c *Context[T]) Provider(v T, children ...Node) *Element {
	return &Element{parts: func(rt *Runtime) (js.Value, js.Value) {
		return rt.raw(c.object(rt)), rt.vm.Object([]string{"value", "children"}, []js.Value{rt.box(v), rt.children(children)})
	}}
}

func UseContext[T any](c *Context[T]) T {
	rt := current()
	return as[T](rt.call(fnUseContext, rt.raw(c.object(rt))))
}

// Version は、動いているReactの版。
func Version() string { return current().call(fnVersion).(string) }

// Event はReactのイベント。ハンドラの中でだけ使える。
type Event struct{ *Object }

func (e *Event) PreventDefault()  { e.Call("preventDefault") }
func (e *Event) StopPropagation() { e.Call("stopPropagation") }

// Value は入力欄の値。
func (e *Event) Value() string { s, _ := e.Get("target", "value").(string); return s }

// Checked はチェックボックスの状態。
func (e *Event) Checked() bool { b, _ := e.Get("target", "checked").(bool); return b }

// Key は押されたキー。
func (e *Event) Key() string { s, _ := e.Get("key").(string); return s }
