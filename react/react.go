package react

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"unsafe"
)

// Node is a value that can be rendered: nil, a string, a number, an [*Element], or a slice of these.
type Node = any

// Props are the props of an HTML element. The names are the same as in React, such as className and onClick. For a component that takes no props, only key is allowed.
type Props map[string]any

// Element describes what to render. Create one with [CreateElement] or the functions of package tag.
type Element struct {
	write func(w *writer)
	key   any
	fixed bool
}

// Key sets the key that identifies e when elements are reordered, and returns e.
func (e *Element) Key(k any) *Element { e.key = k; return e }

// CreateElement creates an element from the name of a tag or from a component, which is a Go function that takes a [*Ctx], and then its props if it has any. Each function is a separate component.
//
// Pass [Props] to tags and to components that take no props, and a value of the matching type to components that take props. When there are none, write Props{} instead of nil. The type is inferred from the value, so pass one of the right type: 1.0 for float64, react.Node("x") for Node, []string(nil) for an empty slice.
//
// Only tags accept children. It panics if a component is given any.
func CreateElement[E string | ~func(*Ctx) Node | ~func(*Ctx, T) Node, T any](typ E, props T, children ...Node) *Element {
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
	if f, ok := convert[func(*Ctx, T) Node](typ); ok {
		return use(f, component[T]{f}, props).Key(attrs["key"])
	}
	for k := range attrs {
		plain = plain && k == "key"
	}
	if !plain {
		panic("react: a component without props accepts only key")
	}
	f, _ := convert[func(*Ctx) Node](typ)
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

// Fragment groups children without adding an element to the page.
func Fragment(children ...Node) *Element {
	return &Element{fixed: len(children) > 1, write: func(w *writer) {
		w.writeArg(w.rt.static(fnFragment))
		w.writeProps(nil, children)
	}}
}

// ErrorBoundary renders children, and what fallback returns once a panic or a JS exception is raised inside them. Use [errors.Is] on the error to check for the original one.
func ErrorBoundary(fallback func(error) Node, children ...Node) *Element {
	return &Element{fixed: len(children) > 1, write: func(w *writer) {
		w.writeArg(w.rt.static(fnErrorBoundary))
		w.writeObject(2)
		w.writeString("fallback")
		w.writeFunc(func(a []any) any { return fallback(wrapPanic(unbox(a[0]))) })
		w.writeChildren(children)
	}}
}

// Ctx is the render in progress. A component receives it as its first argument, and passes it to every hook, including its own hooks.
//
// Use it only until the component returns. Do not keep it, or use it in an effect, a handler or a goroutine.
type Ctx struct{ rt *Runtime }

type renderer interface {
	render(c *Ctx, props any) Node
	ident() any
}

type component[T any] struct{ f func(*Ctx, T) Node }

func (c component[T]) render(x *Ctx, p any) Node { v, _ := p.(T); return c.f(x, v) }
func (c component[T]) ident() any {
	return funcID{reflect.TypeFor[component[T]](), closure(reflect.ValueOf(c.f))}
}

type component0 struct{ f func(*Ctx) Node }

func (c component0) render(x *Ctx, _ any) Node { return c.f(x) }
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

// Memo returns a component that is rendered again only when its props change. Store the result in a package variable.
func Memo[T any](f func(*Ctx, T) Node) func(*Ctx, T) Node {
	m := func(c *Ctx, p T) Node { return f(c, p) }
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
		t = rt.call(fnComponent, name, memo, jsFunc(func(a []any) any { return unbox(a[0]).(renderer).render(&rt.ctx, unbox(a[1])) })).(*Object)
		rt.types[k] = t
	}
	return t
}

// Deps are values compared with those of the previous render. nil runs every time, and an empty list runs only the first time.
type Deps []any

// Setter changes a state. Set takes the next value, and Update computes it from the latest one.
//
// Both can be called from any goroutine. They stay the same between renders, so they can be passed directly to a component wrapped in [Memo]. Calls made after the component leaves the screen are ignored.
type Setter[T any] struct {
	Set    func(T)
	Update func(func(T) T)
}

func (rt *Runtime) invoke(set *Object, x any) {
	rt.Post(func() { rt.call(fnInvoke, set, x) })
}

// UseState returns a state and the [Setter] that changes it. The state is init in the first render.
func UseState[T any](c *Ctx, init T) (T, Setter[T]) {
	rt := c.rt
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

// UseReducer returns a state and a function that changes it to what reducer returns. The function follows the same rules as a [Setter].
func UseReducer[S, A any](c *Ctx, reducer func(S, A) S, init S) (S, func(A)) {
	rt := c.rt
	r := rt.call(fnUseReducer, box{init}, jsFunc(func(a []any) any {
		set := a[0].(*Object)
		return box{func(v A) { rt.invoke(set, box{v}) }}
	}), jsFunc(func(a []any) any { return box{reducer(as[S](a[0]), as[A](a[1]))} })).([]any)
	return as[S](r[0]), as[func(A)](r[1])
}

// UseMemo returns the result of f, and calls f again only when deps change.
func UseMemo[T any](c *Ctx, f func() T, deps Deps) T {
	return as[T](c.rt.call(fnUseMemo, jsFunc(func([]any) any { return box{f()} }), deps))
}

// UseCallback returns the same function until deps change.
func UseCallback[F any](c *Ctx, f F, deps Deps) F {
	return UseMemo(c, func() F { return f }, deps)
}

func scheduleEffect(c *Ctx, fn int, f func() func(), deps Deps) {
	c.rt.call(fn, jsFunc(func([]any) any {
		if c := f(); c != nil {
			return jsFunc(func([]any) any { c(); return nil })
		}
		return undefined
	}), deps)
}

// UseEffect runs f after the screen is updated, when deps change. The function that f returns is the cleanup. Return nil if there is none.
func UseEffect(c *Ctx, f func() func(), deps Deps) { scheduleEffect(c, fnUseEffect, f, deps) }

// UseLayoutEffect is [UseEffect] that runs before the browser paints the screen.
func UseLayoutEffect(c *Ctx, f func() func(), deps Deps) {
	scheduleEffect(c, fnUseLayoutEffect, f, deps)
}

// UseID returns an ID that is unique on the page, for attributes such as id and htmlFor.
func UseID(c *Ctx) string { return c.rt.call(fnUseID).(string) }

// Ref holds a value between renders. Changing it does not trigger a render.
type Ref[T any] struct{ Current T }

// UseRef returns the same [Ref] in every render. It holds init at first.
func UseRef[T any](c *Ctx, init T) *Ref[T] {
	return useRef(c, func() *Ref[T] { return &Ref[T]{init} })
}

func useRef[T any](c *Ctx, make func() *T) *T {
	return as[*T](c.rt.call(fnUseRef, jsFunc(func([]any) any { return box{make()} })))
}

// NodeRef refers to a DOM element. Get one from [UseNodeRef], and pass it as the ref prop.
type NodeRef struct{ rt *Runtime }

// UseNodeRef returns the same [NodeRef] in every render.
func UseNodeRef(c *Ctx) *NodeRef { return useRef(c, func() *NodeRef { return &NodeRef{c.rt} }) }

// Node returns the DOM element while it is on the screen, and nil otherwise.
func (r *NodeRef) Node() *Object {
	o, _ := property(r.rt, boxed{r}, []string{"current"}).(*Object)
	return o
}

// Focus moves the focus to the element. It does nothing while the element is not on the screen.
func (r *NodeRef) Focus() {
	if n := r.Node(); n != nil {
		n.Call("focus")
	}
}

// Context passes a value to the components below without going through props.
type Context[T any] struct{ def T }

// CreateContext creates a context whose value is def where there is no provider. Store the result in a package variable.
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

// Provider gives v to the components in children.
func (c *Context[T]) Provider(v T, children ...Node) *Element {
	return &Element{fixed: len(children) > 1, write: func(w *writer) {
		w.writeArg(c.object(w.rt))
		w.writeObject(2)
		w.writeString("value")
		w.writeBox(v)
		w.writeChildren(children)
	}}
}

// UseContext returns the value of the nearest provider of from above the component.
func UseContext[T any](c *Ctx, from *Context[T]) T {
	return as[T](c.rt.call(fnUseContext, from.object(c.rt)))
}

// Version returns the version of React.
func Version(c *Ctx) string { return c.rt.call(fnVersion).(string) }

// Event is an event passed to a handler. It is valid only inside the handler.
type Event struct{ *Object }

// PreventDefault stops what the browser does by default for the event.
func (e *Event) PreventDefault() { e.Call("preventDefault") }

// StopPropagation keeps the event from reaching the elements above.
func (e *Event) StopPropagation() { e.Call("stopPropagation") }

// Value returns the value of the element where the event happened, such as the text of an input.
func (e *Event) Value() string { s, _ := e.Get("target", "value").(string); return s }

// Checked reports whether the checkbox or radio button where the event happened is on.
func (e *Event) Checked() bool { b, _ := e.Get("target", "checked").(bool); return b }

// Key returns the name of the key pressed, such as Enter.
func (e *Event) Key() string { s, _ := e.Get("key").(string); return s }
