package react

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"runtime/debug"
	"sync"
)

// JSの関数の番号。web/go/runtime.js と揃える。
const (
	fnElement = iota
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
)

// Engine は、Reactを動かしているJSエンジン。
type Engine interface {
	// Call は fn 番の関数を呼ぶ。返す値は次の呼び出しまで有効。
	Call(fn int, args []byte) (val []byte, thrown bool)
	// Unref は、Goが受け取ったJSの値を手放す。
	Unref(id int)
}

// Runtime は、1つのReactのルートとGoの間を取り持つ。
type Runtime struct {
	e       Engine
	handles []handle
	unused  []int
	ids     map[any]int // identの値 → handles の番号
	held    []int       // JSがまだ読んでいない値の中にある番号
	marks   []int       // 値を書き始めたときの len(held)。書いている途中に別の値を渡すことがあるので重ねる
	types   map[uintptr]*Object
	fixed   map[int]*Object

	mu    sync.Mutex
	posts []func()
	dead  []int
	wake  chan struct{}
}

// handle はJSに渡したGoの値か関数。JS側の箱が消えると空く。
type handle struct {
	v    any
	key  any
	fn   func(args []any) any
	held bool // JSがまだ読んでいない値の中にある
}

func NewRuntime(e Engine) *Runtime {
	return &Runtime{e: e, handles: make([]handle, 1), ids: map[any]int{}, types: map[uintptr]*Object{}, fixed: map[int]*Object{}, wake: make(chan struct{}, 1)}
}

// hooksは引数にRuntimeを取らないので、いま動いているものをここに置く。entryで同時に1つに絞る。
var (
	entry sync.Mutex
	cur   *Runtime
)

// Enter は、このRuntimeの中でJSを動かす。複数のRuntimeを別々のgoroutineで使ってもよい。
func (rt *Runtime) Enter(f func()) {
	entry.Lock()
	defer entry.Unlock()
	cur = rt
	defer func() { cur = nil }()
	rt.release()
	f()
}

func current() *Runtime {
	if cur == nil {
		panic("react: コンポーネントの外でhookが呼ばれた")
	}
	return cur
}

// Post は f を次の区切りで実行する。どのgoroutineから呼んでもよい。
func (rt *Runtime) Post(f func()) {
	rt.mu.Lock()
	rt.posts = append(rt.posts, f)
	rt.mu.Unlock()
	select {
	case rt.wake <- struct{}{}:
	default:
	}
}

// Wake は、Goのgoroutineが状態を変えて、Flushが必要になったことを知らせる。
func (rt *Runtime) Wake() <-chan struct{} { return rt.wake }

// Flush は溜まっている状態の変更をReactに渡す。Enterの中で呼ぶ。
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

// Render はルートに n を描画する。Enterの中で呼ぶ。
func (rt *Runtime) Render(n Node) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = toError(r)
		}
	}()
	rt.call(fnRender, func(w *writer) { w.array(1); w.node(n) })
	return nil
}

// HandleCall は、JSからGoの関数が呼ばれたときの処理。panicはJSの例外にする。
func (rt *Runtime) HandleCall(id int, args []byte) (val []byte, thrown bool) {
	h := rt.handles[id]
	r := reader{rt: rt, b: args}
	in := r.value().([]any)
	defer func() {
		if p := recover(); p != nil {
			val, thrown = rt.encode(func(w *writer) { w.thrown(p) }), true
		}
	}()
	var out any
	if h.fn != nil {
		out = h.fn(in)
	} else {
		out = h.v.(renderer).render(in[0].(boxed).v)
	}
	rt.Flush()
	return rt.encode(func(w *writer) { w.node(out) }), false
}

// HandleFree は、JS側の箱が消えたときの処理。
func (rt *Runtime) HandleFree(id int) {
	h := &rt.handles[id]
	if h.held {
		return // まもなく同じ番号で作り直される
	}
	if h.key != nil {
		delete(rt.ids, h.key)
	}
	*h = handle{}
	rt.unused = append(rt.unused, id)
}

func (rt *Runtime) add(h handle) int {
	if n := len(rt.unused); n > 0 {
		id := rt.unused[n-1]
		rt.unused = rt.unused[:n-1]
		rt.handles[id] = h
		return id
	}
	rt.handles = append(rt.handles, h)
	return len(rt.handles) - 1
}

// Handles は、JSが持っているGoの値の数。
func (rt *Runtime) Handles() int { return len(rt.handles) - 1 - len(rt.unused) }

func (rt *Runtime) hold(id int) {
	if h := &rt.handles[id]; !h.held {
		h.held = true
		rt.held = append(rt.held, id)
	}
}

// encode が返した値は、すぐにJSへ渡すこと。
func (rt *Runtime) encode(f func(*writer)) []byte {
	rt.marks = append(rt.marks, len(rt.held))
	ok := false
	defer func() {
		if !ok {
			rt.HandleRead()
		}
	}()
	w := writer{rt: rt, b: make([]byte, 0, 256)}
	f(&w)
	ok = true
	return w.b
}

// HandleRead は、encodeした値をJSが読み終えたときの処理。
func (rt *Runtime) HandleRead() {
	n := len(rt.marks) - 1
	m := rt.marks[n]
	rt.marks = rt.marks[:n]
	for _, id := range rt.held[m:] {
		rt.handles[id].held = false
	}
	rt.held = rt.held[:m]
}

// jsError はJSで投げられた値。Goの関数を抜けてJSへ戻る。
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

func (rt *Runtime) call(fn int, args func(*writer)) any {
	b := rt.encode(args)
	val, thrown := rt.e.Call(fn, b)
	r := reader{rt: rt, b: val}
	v := r.value()
	if thrown {
		panic(jsError{v})
	}
	return v
}

// PanicError は、コンポーネントやイベントハンドラのpanic。
type PanicError struct {
	Value any
	Stack []byte
}

func (e *PanicError) Error() string { return fmt.Sprint(e.Value) }
func (e *PanicError) Unwrap() error { err, _ := e.Value.(error); return err }

func toError(v any) error {
	switch v := v.(type) {
	case nil:
		return nil
	case error:
		return v
	}
	return errors.New(fmt.Sprint(v))
}

func (w *writer) thrown(p any) {
	switch e := p.(type) {
	case jsError:
		w.raw(e.v)
	case *PanicError:
		w.tag(tagError)
		w.str(e.Error())
		w.box(e)
	default:
		w.thrown(&PanicError{p, debug.Stack()})
	}
}

// Object はJSの値への参照。Goから参照されなくなると手放される。
type Object struct {
	rt      *Runtime
	id      int
	cleanup runtime.Cleanup
}

func (rt *Runtime) object(id int) *Object {
	o := &Object{rt: rt, id: id}
	o.cleanup = runtime.AddCleanup(o, rt.unref, id)
	return o
}

func (rt *Runtime) unref(id int) {
	rt.mu.Lock()
	rt.dead = append(rt.dead, id)
	rt.mu.Unlock()
}

func (rt *Runtime) release() {
	rt.mu.Lock()
	d := rt.dead
	rt.dead = nil
	rt.mu.Unlock()
	for _, id := range d {
		rt.e.Unref(id)
	}
}

func (o *Object) free() {
	o.cleanup.Stop()
	o.rt.e.Unref(o.id)
	o.id = -1
}

// Get はプロパティをたどる。途中がundefinedならnilになる。
// 数はfloat64、オブジェクトは*Object、配列は[]anyで返る。
func (o *Object) Get(path ...string) any { return get(o.rt, o, path) }

// Call はメソッドを呼ぶ。
func (o *Object) Call(name string, args ...any) any {
	return unbox(o.rt.call(fnCall, func(w *writer) {
		w.array(3)
		w.raw(o)
		w.str(name)
		w.array(len(args))
		for _, a := range args {
			w.prop(name, a)
		}
	}))
}

func get(rt *Runtime, o any, path []string) any {
	return unbox(rt.call(fnGet, func(w *writer) {
		w.array(2)
		w.raw(o)
		w.array(len(path))
		for _, p := range path {
			w.str(p)
		}
	}))
}

func unbox(v any) any {
	if b, ok := v.(boxed); ok {
		return b.v
	}
	return v
}

// static は、ルートごとに1つだけ作るJSの値。
func (rt *Runtime) static(fn int) *Object {
	o := rt.fixed[fn]
	if o == nil {
		o = rt.call(fn, func(w *writer) { w.array(0) }).(*Object)
		rt.fixed[fn] = o
	}
	return o
}

func as[T any](v any) T {
	t, ok := v.(boxed).v.(T)
	if !ok && v.(boxed).v != nil {
		panic(fmt.Sprintf("react: %v が必要なところに %T がある（hookの順番が変わった？）", reflect.TypeFor[T](), v.(boxed).v))
	}
	return t
}
