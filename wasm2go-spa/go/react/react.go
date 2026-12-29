// Package react は、本物のReactの上で動くコンポーネントをGoで書くためのもの。
// 描画、hooks、差分の計算はすべてReactが行い、Goの関数はReactから呼ばれる。
package react

import (
	"reflect"
	"runtime"
	"strings"
	"sync"
	"unsafe"
)

// Node は描画できる値。nil、文字列、数、*Element、それらのスライス。
type Node = any

// P はHTML要素のprops。名前はReactと同じ（className, onClick, ...）。
type P map[string]any

// Element はReactの要素。
type Element struct {
	body func(w *writer)
	key  any
}

func (e *Element) write(w *writer) {
	w.tag(tagElement)
	e.body(w)
	if e.key == nil {
		w.tag(tagUndefined)
	} else {
		w.node(e.key)
	}
}

// Key は、リストの中で要素を見分けるためのkeyを付ける。
func (e *Element) Key(k any) *Element { e.key = k; return e }

func (w *writer) children(c []Node) {
	w.text("children")
	if len(c) == 1 {
		w.node(c[0])
	} else {
		w.node(c)
	}
}

// H はHTML要素を作る。
func H(tag string, props P, children ...Node) *Element {
	return &Element{key: props["key"], body: func(w *writer) {
		w.str(tag)
		w.props(props, min(len(children), 1))
		if len(children) > 0 {
			w.children(children)
		}
	}}
}

// Fragment は、余分な要素を挟まずに子を並べる。
func Fragment(children ...Node) *Element {
	return &Element{body: func(w *writer) {
		w.raw(w.rt.static(fnFragment))
		w.object(1)
		w.children(children)
	}}
}

// ErrorBoundary は、中で起きたpanicや例外を受け止めて fallback を描画する。
func ErrorBoundary(fallback func(error) Node, children ...Node) *Element {
	return &Element{body: func(w *writer) {
		w.raw(w.rt.static(fnErrorBoundary))
		w.object(2)
		w.text("fallback")
		w.fn(func(a []any) any { return fallback(toError(unbox(a[0]))) })
		w.children(children)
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
	return &Element{body: func(w *writer) {
		w.raw(w.rt.component(f))
		w.object(2)
		w.text("f")
		w.box(c)
		w.text("p")
		w.box(props)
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
		t = rt.call(fnComponent, func(w *writer) { w.array(2); w.str(name); w.bool(memo) }).(*Object)
		rt.types[k] = t
	}
	return t
}

// Deps は、前回と比べる値。nilなら毎回実行し、空なら最初だけ実行する。
type Deps []any

func (w *writer) deps(d Deps) {
	if d == nil {
		w.tag(tagUndefined)
		return
	}
	w.array(len(d))
	for _, v := range d {
		w.box(v)
	}
}

// Setter はstateを変える。どのgoroutineから使ってもよい。
// 中の関数は描画のたびに変わらないので、memo化したコンポーネントにそのまま渡せる。
type Setter[T any] struct {
	Set    func(T)
	Update func(func(T) T) // 最新の値から次の値を作る
}

func (rt *Runtime) invoke(set *Object, x func(*writer)) {
	rt.Post(func() { rt.call(fnInvoke, func(w *writer) { w.array(2); w.raw(set); x(w) }) })
}

func UseState[T any](init T) (T, Setter[T]) {
	rt := current()
	r := rt.call(fnUseState, func(w *writer) {
		w.array(2)
		w.box(init)
		w.fn(func(a []any) any {
			set := a[0].(*Object)
			return box{Setter[T]{
				Set: func(v T) { rt.invoke(set, func(w *writer) { w.box(v) }) },
				Update: func(f func(T) T) {
					rt.invoke(set, func(w *writer) { w.fn(func(a []any) any { return box{f(as[T](a[0]))} }) })
				},
			}}
		})
	}).([]any)
	return as[T](r[0]), as[Setter[T]](r[1])
}

// UseReducer が返すdispatchは、描画のたびに変わらない。どのgoroutineから呼んでもよい。
func UseReducer[S, A any](reducer func(S, A) S, init S) (S, func(A)) {
	rt := current()
	r := rt.call(fnUseReducer, func(w *writer) {
		w.array(3)
		w.box(init)
		w.fn(func(a []any) any {
			set := a[0].(*Object)
			return box{func(v A) { rt.invoke(set, func(w *writer) { w.box(v) }) }}
		})
		w.fn(func(a []any) any { return box{reducer(as[S](a[0]), as[A](a[1]))} })
	}).([]any)
	return as[S](r[0]), as[func(A)](r[1])
}

func UseMemo[T any](f func() T, deps Deps) T {
	return as[T](current().call(fnUseMemo, func(w *writer) {
		w.array(2)
		w.fn(func([]any) any { return box{f()} })
		w.deps(deps)
	}))
}

// UseCallback は、depsが変わるまで同じ関数を返す。
func UseCallback[F any](f F, deps Deps) F { return UseMemo(func() F { return f }, deps) }

func effect(fn int, f func() func(), deps Deps) {
	current().call(fn, func(w *writer) {
		w.array(2)
		w.fn(func([]any) any {
			if c := f(); c != nil {
				return jsFunc(func([]any) any { c(); return nil })
			}
			return undefined
		})
		w.deps(deps)
	})
}

// UseEffect は、画面に反映されたあとに f を実行する。fが返す関数は後始末で、なければnil。
func UseEffect(f func() func(), deps Deps) { effect(fnUseEffect, f, deps) }

func UseLayoutEffect(f func() func(), deps Deps) { effect(fnUseLayoutEffect, f, deps) }

func UseID() string { return current().call(fnUseID, func(w *writer) { w.array(0) }).(string) }

// Ref は、変えても再描画されない値。
type Ref[T any] struct{ Current T }

func UseRef[T any](init T) *Ref[T] { return useRef(func() *Ref[T] { return &Ref[T]{init} }) }

func useRef[T any](make func() *T) *T {
	return as[*T](current().call(fnUseRef, func(w *writer) {
		w.array(1)
		w.fn(func([]any) any { return box{make()} })
	}))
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
		o = rt.call(fnCreateContext, func(w *writer) { w.array(1); w.box(c.def) }).(*Object)
		rt.types[k] = o
	}
	return o
}

func (c *Context[T]) Provider(v T, children ...Node) *Element {
	return &Element{body: func(w *writer) {
		w.raw(c.object(w.rt))
		w.object(2)
		w.text("value")
		w.box(v)
		w.children(children)
	}}
}

func UseContext[T any](c *Context[T]) T {
	rt := current()
	o := c.object(rt)
	return as[T](rt.call(fnUseContext, func(w *writer) { w.array(1); w.raw(o) }))
}

// Version は、動いているReactの版。
func Version() string { return current().call(fnVersion, func(w *writer) { w.array(0) }).(string) }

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
