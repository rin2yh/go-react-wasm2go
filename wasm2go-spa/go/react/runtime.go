package react

import (
	_ "embed"
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"runtime/debug"
	"sync"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/js"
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

// Runtime は、1つのReactのルートとGoの間を取り持つ。
type Runtime struct {
	vm    *js.VM
	table []js.Value // web/go/runtime.js の関数
	types map[uintptr]*Object
	fixed map[int]*Object

	mu    sync.Mutex
	posts []func()
	dead  []js.Value
	wake  chan struct{}
}

// NewRuntime は、web/go/runtime.js が使う関数を vm に用意する。
func NewRuntime(vm *js.VM) *Runtime {
	rt := &Runtime{vm: vm, types: map[uintptr]*Object{}, fixed: map[int]*Object{}, wake: make(chan struct{}, 1)}
	vm.SetGlobal("__table", vm.Func(func(a []js.Value) (js.Value, bool) {
		rt.table = vm.Items(a[0])
		return js.Undefined, false
	}))
	// __go(コンポーネント, props)
	vm.SetGlobal("__go", vm.Func(func(a []js.Value) (js.Value, bool) {
		c, _ := vm.Unbox(a[0])
		p, _ := vm.Unbox(a[1])
		return rt.enter(func() any { return c.(renderer).render(p) })
	}))
	return rt
}

// Bundle は、本物のReactと web/go/runtime.js のバイトコード。
//
//go:embed react.qjsbc
var Bundle []byte

// hooksは引数にRuntimeを取らないので、いま動いているものをここに置く。
// ブラウザのwasmは1スレッドなので、同時に動くのは1つだけ。
var cur *Runtime

// Enter は、このRuntimeの中でJSを動かす。focus()がイベントを起こしたときのように、入れ子になることがある。
func (rt *Runtime) Enter(f func()) {
	prev := cur
	cur = rt
	defer func() { cur = prev }()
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

// Apply はFlushと同じだが、JSの例外をエラーで返す。
func (rt *Runtime) Apply() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = toError(r)
		}
	}()
	rt.Flush()
	return nil
}

// Render は、id の要素の中に n を描画する。Enterの中で呼ぶ。
func (rt *Runtime) Render(id string, n Node) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = toError(r)
		}
	}()
	rt.call(fnRender, rt.vm.String(id), rt.node(n))
	return nil
}

// enter は、JSから呼ばれたGoの関数を実行する。panicはJSの例外にする。
func (rt *Runtime) enter(f func() any) (ret js.Value, thrown bool) {
	defer func() {
		if p := recover(); p != nil {
			ret, thrown = rt.thrown(p), true
		}
	}()
	out := f()
	rt.Flush()
	return rt.node(out), false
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

// call は、fn 番のJSの関数を呼ぶ。JSの例外はpanicになる。
func (rt *Runtime) call(fn int, args ...js.Value) any {
	v, thrown := rt.vm.Call(rt.table[fn], args...)
	r := rt.take(v)
	if thrown {
		panic(jsError{r})
	}
	return r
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

func (rt *Runtime) thrown(p any) js.Value {
	switch e := p.(type) {
	case jsError:
		return rt.raw(e.v)
	case *PanicError:
		return rt.vm.Error(e.Error(), []string{"go"}, []js.Value{rt.box(e)})
	}
	return rt.thrown(&PanicError{p, debug.Stack()})
}

// Object はJSの値への参照。Goから参照されなくなると手放される。
type Object struct {
	rt      *Runtime
	v       js.Value
	cleanup runtime.Cleanup
}

func (rt *Runtime) object(v js.Value) *Object {
	o := &Object{rt: rt, v: v}
	o.cleanup = runtime.AddCleanup(o, rt.unref, v)
	return o
}

// unref は別のgoroutineから呼ばれるので、次にJSを動かすときまで溜めておく。
func (rt *Runtime) unref(v js.Value) {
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
		rt.vm.Free(v)
	}
}

func (o *Object) free() {
	o.cleanup.Stop()
	o.rt.vm.Free(o.v)
	o.v = js.Undefined
}

// Get はプロパティをたどる。途中がundefinedならnilになる。
// 数はfloat64、オブジェクトは*Object、配列は[]anyで返る。
func (o *Object) Get(path ...string) any { return get(o.rt, o, path) }

// Call はメソッドを呼ぶ。
func (o *Object) Call(name string, args ...any) any {
	a := make([]js.Value, len(args))
	for i, x := range args {
		a[i] = o.rt.prop(name, x)
	}
	return unbox(o.rt.call(fnCall, o.rt.raw(o), o.rt.vm.String(name), o.rt.vm.Array(a)))
}

func get(rt *Runtime, o any, path []string) any {
	p := make([]js.Value, len(path))
	for i, k := range path {
		p[i] = rt.vm.String(k)
	}
	return unbox(rt.call(fnGet, rt.raw(o), rt.vm.Array(p)))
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
		o = rt.call(fn).(*Object)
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
