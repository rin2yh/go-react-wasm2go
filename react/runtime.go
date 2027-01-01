package react

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"runtime/debug"
	"sync"
)

const (
	fnReport = iota
	fnComponent
	fnUseState
	fnUseReducer
	fnUseMemo
	fnUseEffect
	fnUseLayoutEffect
	fnUseContext
	fnCreateContext
	fnUseID
	fnUseRef
	fnRender
	fnGet
	fnCall
	fnInvoke
	fnFragment
	fnErrorBoundary
	fnVersion
	fnHydrate
	fnStart
	fnPump
	fnPortal
	fnSuspense
	fnUse
	fnPromise
	fnApply
	fnUseTransition
	fnStartTransition
	fnUseDeferredValue
	fnUseSyncExternalStore
	fnSettled
)

// Runtime is for packages browser and server. Apps do not use it.
type Runtime struct {
	ctx   Ctx
	link  Link
	types map[uintptr]*Object
	fixed map[int]*Object

	boxes   []boxEntry
	ids     map[any]uint32
	unused  []uint32
	writers []*writer
	waits   int

	mu    sync.Mutex
	posts []func()
	dead  []uint32
	wake  chan struct{}
}

type boxEntry struct{ v, key any }

// NewRuntime is for packages browser and server. Apps do not use it.
func NewRuntime(link Link) *Runtime {
	rt := &Runtime{link: link, types: map[uintptr]*Object{}, fixed: map[int]*Object{}, ids: map[any]uint32{}, wake: make(chan struct{}, 1)}
	rt.ctx.rt = rt
	return rt
}

func (rt *Runtime) Enter(f func()) {
	rt.link.Enter()
	defer rt.link.Leave()
	rt.release()
	f()
}

func (rt *Runtime) Post(f func()) {
	rt.mu.Lock()
	rt.posts = append(rt.posts, f)
	rt.mu.Unlock()
	select {
	case rt.wake <- struct{}{}:
	default:
	}
}

func (rt *Runtime) Wake() <-chan struct{} { return rt.wake }

func (rt *Runtime) Flush() {
	for {
		rt.mu.Lock()
		p := rt.posts
		rt.posts = nil
		if len(p) == 0 {
			select {
			case <-rt.wake:
			default:
			}
		}
		rt.mu.Unlock()
		if len(p) == 0 {
			return
		}
		for _, f := range p {
			f()
		}
	}
}

func (rt *Runtime) Apply() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = wrapPanic(r)
		}
	}()
	rt.Flush()
	return nil
}

func (rt *Runtime) Close() {
	rt.types, rt.fixed, rt.boxes, rt.ids, rt.unused, rt.writers = nil, nil, nil, nil, nil, nil
}

func (rt *Runtime) Waits() bool { return rt.waits > 0 }

func (rt *Runtime) Report(err error) { rt.call(fnReport, err.Error()) }

func (rt *Runtime) Render(id string, n Node) error {
	return rt.attempt(fnRender, id, n)
}

func (rt *Runtime) Hydrate(id string, n Node) error {
	return rt.attempt(fnHydrate, id, n)
}

func (rt *Runtime) Start(n Node) (stream *Object, err error) {
	defer rt.catch(&err)
	stream, _ = rt.call(fnStart, n).(*Object)
	return stream, nil
}

func (rt *Runtime) Pump(stream *Object) (html []byte, done bool, ran int, err error) {
	defer rt.catch(&err)
	a, _ := rt.call(fnPump, stream).([]any)
	text, _ := a[0].(string)
	for _, r := range text {
		html = append(html, byte(r))
	}
	done, _ = a[1].(bool)
	n, _ := a[2].(float64)
	if a[3] != nil {
		err = copyError(jsError{a[3]})
	}
	return html, done, int(n), err
}

func (rt *Runtime) catch(err *error) {
	switch r := recover().(type) {
	case nil:
	case jsError:
		*err = copyError(r)
	default:
		panic(r)
	}
}

func copyError(e jsError) error {
	if o, ok := e.v.(*Object); ok {
		defer o.free()
		if cause, ok := o.Get("go").(error); ok {
			return cause
		}
	}
	return errors.New(e.Error())
}

func (rt *Runtime) attempt(fn int, args ...any) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = wrapPanic(r)
		}
	}()
	rt.call(fn, args...)
	return nil
}

func (rt *Runtime) Execute(id uint32) {
	args := rt.received().value().([]any)
	w := rt.writer()
	func() {
		defer func() {
			if p := recover(); p != nil {
				w.reset()
				w.writeBool(true)
				w.writeThrown(p)
			}
		}()
		out := rt.boxes[id].v.(jsFunc)(args)
		rt.Flush()
		w.writeBool(false)
		w.writeNode(out)
	}()
	w.send()
}

type jsError struct{ v any }

func (e jsError) Error() string {
	switch v := e.v.(type) {
	case *Object:
		if m, ok := v.Get("message").(string); ok {
			return m
		}
	case boxed:
		return fmt.Sprint(v.v)
	}
	return fmt.Sprint(e.v)
}

func (rt *Runtime) call(fn int, args ...any) any {
	w := rt.writer()
	w.writeNumber(float64(fn))
	w.writeArray(len(args))
	for _, a := range args {
		w.writeArg(a)
	}
	w.send()
	rt.link.Ask()
	r := rt.received()
	thrown, v := r.value().(bool), r.value()
	if thrown {
		panic(jsError{v})
	}
	return v
}

// PanicError is the error that wraps the value of a panic, with the stack at that point.
type PanicError struct {
	Value any
	Stack []byte
}

func (e *PanicError) Error() string { return fmt.Sprint(e.Value) }
func (e *PanicError) Unwrap() error { err, _ := e.Value.(error); return err }

func wrapPanic(v any) error {
	switch v := v.(type) {
	case nil:
		return nil
	case error:
		return v
	}
	return errors.New(fmt.Sprint(v))
}

func (w *writer) writeThrown(p any) {
	switch e := p.(type) {
	case jsError:
		w.writeArg(e.v)
	case *PanicError:
		w.writeError(e)
	default:
		w.writeThrown(&PanicError{p, debug.Stack()})
	}
}

func (w *writer) writeError(err error) {
	w.writeSlot(tagError, 0, 0)
	w.writeString(err.Error())
	w.writeBox(err)
}

// Object is a reference to a JS value. It is released when Go no longer refers to it.
type Object struct {
	rt      *Runtime
	v       int64
	cleanup runtime.Cleanup
}

func (rt *Runtime) object(v uint32) *Object {
	o := &Object{rt: rt, v: int64(v)}
	o.cleanup = runtime.AddCleanup(o, rt.unref, v)
	return o
}

func (rt *Runtime) unref(v uint32) {
	rt.mu.Lock()
	rt.dead = append(rt.dead, v)
	rt.mu.Unlock()
}

func (rt *Runtime) release() {
	rt.mu.Lock()
	d := rt.dead
	rt.dead = nil
	rt.mu.Unlock()
	for _, v := range d {
		rt.link.LetGo(v)
	}
}

func (o *Object) free() {
	o.cleanup.Stop()
	o.rt.link.LetGo(uint32(o.v))
	o.v = -1
}

// Get follows the properties in path. It returns nil if one along the way is undefined. Numbers become float64, objects [*Object], and arrays []any.
func (o *Object) Get(path ...string) any { return property(o.rt, o, path) } //nolint:funcname // same name as Value.Get in syscall/js

// Call calls the method name with args, and converts the result as [Object.Get] does.
func (o *Object) Call(name string, args ...any) any {
	return unbox(o.rt.call(fnCall, o, name, callArgs(args)))
}

func property(rt *Runtime, o any, path []string) any { return unbox(rt.call(fnGet, o, path)) }

func unbox(v any) any {
	if b, ok := v.(boxed); ok {
		return b.v
	}
	return v
}

func (rt *Runtime) static(fn int) *Object {
	o := rt.fixed[fn]
	if o == nil {
		o = rt.call(fn).(*Object)
		rt.fixed[fn] = o
	}
	return o
}

func as[T any](v any) T {
	t, ok := v.(boxed).v.(T)
	if !ok && v.(boxed).v != nil {
		panic(fmt.Sprintf("react: want %v, got %T (did the order of hooks change?)", reflect.TypeFor[T](), v.(boxed).v))
	}
	return t
}
