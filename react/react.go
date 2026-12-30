package react

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"unsafe"
)

type Node = any

type Props map[string]any

type Element struct {
	write func(w *writer)
	key   any
	fixed bool
}

func (e *Element) Key(k any) *Element { e.key = k; return e }

func CreateElement[E string | ~func() Node | ~func(T) Node, T any](typ E, props T, children ...Node) *Element {
	attrs, plain := any(props).(Props)
	if m, ok := any(props).(map[string]any); ok {
		attrs, plain = m, true
	}
	if tag, ok := any(typ).(string); ok {
		if !plain {
			panic(fmt.Sprintf("react: cannot pass %[2]T as the props of %[1]s. Use Props", tag, props))
		}
		return &Element{key: attrs["key"], fixed: len(children) > 1, write: func(w *writer) {
			w.writeString(tag)
			w.writeProps(attrs, children)
		}}
	}
	if len(children) > 0 {
		panic("react: cannot pass children to a component. Pass them in a field of its props")
	}
	if f, ok := convert[func(T) Node](typ); ok {
		return use(f, component[T]{f}, props).Key(attrs["key"])
	}
	for k := range attrs {
		plain = plain && k == "key"
	}
	if !plain {
		panic("react: a component without props accepts only key")
	}
	f, _ := convert[func() Node](typ)
	return use(f, component0{f}, nil).Key(attrs["key"])
}

func convert[F any](f any) (F, bool) {
	if f, ok := f.(F); ok {
		return f, true
	}
	r, t := reflect.ValueOf(f), reflect.TypeFor[F]()
	if !r.CanConvert(t) {
		var zero F
		return zero, false
	}
	return r.Convert(t).Interface().(F), true
}

func Fragment(children ...Node) *Element {
	return &Element{fixed: len(children) > 1, write: func(w *writer) {
		w.writeArg(w.rt.static(fnFragment))
		w.writeProps(nil, children)
	}}
}

func ErrorBoundary(fallback func(error) Node, children ...Node) *Element {
	return &Element{fixed: len(children) > 1, write: func(w *writer) {
		w.writeArg(w.rt.static(fnErrorBoundary))
		w.writeObject(2)
		w.writeString("fallback")
		w.writeFunc(func(a []any) any { return fallback(wrapPanic(unbox(a[0]))) })
		w.writeChildren(children)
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

func use(f any, c renderer, props any) *Element {
	return &Element{write: func(w *writer) {
		w.writeArg(w.rt.component(f))
		w.writeObject(2)
		w.writeString("f")
		w.writeBox(c)
		w.writeString("p")
		w.writeBox(props)
	}}
}

var memos sync.Map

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
		t = rt.call(fnComponent, name, memo, jsFunc(func(a []any) any { return unbox(a[0]).(renderer).render(unbox(a[1])) })).(*Object)
		rt.types[k] = t
	}
	return t
}

type Deps []any

type Setter[T any] struct {
	Set    func(T)
	Update func(func(T) T)
}

func (rt *Runtime) invoke(set *Object, x any) {
	rt.Post(func() { rt.call(fnInvoke, set, x) })
}

func UseState[T any](init T) (T, Setter[T]) {
	rt := current()
	r := rt.call(fnUseState, box{init}, jsFunc(func(a []any) any {
		set := a[0].(*Object)
		return box{Setter[T]{
			Set: func(v T) { rt.invoke(set, box{v}) },
			Update: func(f func(T) T) {
				rt.invoke(set, jsFunc(func(a []any) any { return box{f(as[T](a[0]))} }))
			},
		}}
	})).([]any)
	return as[T](r[0]), as[Setter[T]](r[1])
}

func UseReducer[S, A any](reducer func(S, A) S, init S) (S, func(A)) {
	rt := current()
	r := rt.call(fnUseReducer, box{init}, jsFunc(func(a []any) any {
		set := a[0].(*Object)
		return box{func(v A) { rt.invoke(set, box{v}) }}
	}), jsFunc(func(a []any) any { return box{reducer(as[S](a[0]), as[A](a[1]))} })).([]any)
	return as[S](r[0]), as[func(A)](r[1])
}

func UseMemo[T any](f func() T, deps Deps) T {
	rt := current()
	return as[T](rt.call(fnUseMemo, jsFunc(func([]any) any { return box{f()} }), deps))
}

func UseCallback[F any](f F, deps Deps) F { return UseMemo(func() F { return f }, deps) }

func scheduleEffect(fn int, f func() func(), deps Deps) {
	rt := current()
	rt.call(fn, jsFunc(func([]any) any {
		if c := f(); c != nil {
			return jsFunc(func([]any) any { c(); return nil })
		}
		return undefined
	}), deps)
}

func UseEffect(f func() func(), deps Deps) { scheduleEffect(fnUseEffect, f, deps) }

func UseLayoutEffect(f func() func(), deps Deps) { scheduleEffect(fnUseLayoutEffect, f, deps) }

func UseID() string { return current().call(fnUseID).(string) }

type Ref[T any] struct{ Current T }

func UseRef[T any](init T) *Ref[T] { return useRef(func() *Ref[T] { return &Ref[T]{init} }) }

func useRef[T any](make func() *T) *T {
	rt := current()
	return as[*T](rt.call(fnUseRef, jsFunc(func([]any) any { return box{make()} })))
}

type NodeRef struct{ _ byte }

func UseNodeRef() *NodeRef { return useRef(func() *NodeRef { return &NodeRef{} }) }

func (r *NodeRef) Node() *Object {
	o, _ := property(current(), boxed{r}, []string{"current"}).(*Object)
	return o
}

func (r *NodeRef) Focus() {
	if n := r.Node(); n != nil {
		n.Call("focus")
	}
}

type Context[T any] struct{ def T }

func CreateContext[T any](def T) *Context[T] { return &Context[T]{def} }

func (c *Context[T]) object(rt *Runtime) *Object {
	k := uintptr(unsafe.Pointer(c))
	o := rt.types[k]
	if o == nil {
		o = rt.call(fnCreateContext, box{c.def}).(*Object)
		rt.types[k] = o
	}
	return o
}

func (c *Context[T]) Provider(v T, children ...Node) *Element {
	return &Element{fixed: len(children) > 1, write: func(w *writer) {
		w.writeArg(c.object(w.rt))
		w.writeObject(2)
		w.writeString("value")
		w.writeBox(v)
		w.writeChildren(children)
	}}
}

func UseContext[T any](c *Context[T]) T {
	rt := current()
	return as[T](rt.call(fnUseContext, c.object(rt)))
}

func Version() string { return current().call(fnVersion).(string) }

type Event struct{ *Object }

func (e *Event) PreventDefault()  { e.Call("preventDefault") }
func (e *Event) StopPropagation() { e.Call("stopPropagation") }

func (e *Event) Value() string { s, _ := e.Get("target", "value").(string); return s }

func (e *Event) Checked() bool { b, _ := e.Get("target", "checked").(bool); return b }

func (e *Event) Key() string { s, _ := e.Get("key").(string); return s }
