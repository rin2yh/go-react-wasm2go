package react

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"runtime/debug"
	"sync"
)

// JSの関数の番号。dev/convert/runtime.js と揃える。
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
)

// Link は、変換したReactとの出入り口。値の並べ方は、value.goとdev/convert/bridge.cjsで揃える。
type Link interface {
	Enter()                                  // JSを動かし始める。入れ子にできる
	Leave()                                  // 一番外側なら、Promiseの続きを動かす
	Send(slots, text []byte)                 // JSに値を渡す
	Ask()                                    // Sendで渡した関数を呼ぶ
	Received() (memory []byte, slots uint32) // JSから渡された値
	LetGo(held uint32)                       // 持っていたJSの値を手放す
}

// Runtime は、ReactとGoの間を取り持つ。
type Runtime struct {
	link  Link
	types map[uintptr]*Object
	fixed map[int]*Object

	boxes   []boxEntry // 番号 -> JSに見せているGoの値
	ids     map[any]uint32
	unused  []uint32
	writers []*writer

	mu    sync.Mutex
	posts []func()
	dead  []uint32
	wake  chan struct{}
}

type boxEntry struct{ v, key any }

func NewRuntime(link Link) *Runtime {
	return &Runtime{link: link, types: map[uintptr]*Object{}, fixed: map[int]*Object{}, ids: map[any]uint32{}, wake: make(chan struct{}, 1)}
}

// hooksは引数にRuntimeを取らないので、いま動いているものをここに置く。
// ブラウザのwasmは1スレッドなので、同時に動くのは1つだけ。
var cur *Runtime

// Enter は、このRuntimeの中でJSを動かす。focus()がイベントを起こしたときのように、入れ子になることがある。
func (rt *Runtime) Enter(f func()) {
	defer func(prev *Runtime) { cur = prev }(cur)
	cur = rt
	rt.link.Enter()
	defer rt.link.Leave()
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
			err = wrapPanic(r)
		}
	}()
	rt.Flush()
	return nil
}

// Report は、エラーをページのエラーとして知らせる。Enterの中で呼ぶ。
func (rt *Runtime) Report(err error) { rt.call(fnReport, err.Error()) }

// Render は、id の要素の中に n を描画する。Enterの中で呼ぶ。
func (rt *Runtime) Render(id string, n Node) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = wrapPanic(r)
		}
	}()
	rt.call(fnRender, id, n)
	return nil
}

// Execute は、JSから呼ばれたGoの関数を実行して、結果を渡す。panicはJSの例外にする。
func (rt *Runtime) Execute(id uint32) {
	defer func(prev *Runtime) { cur = prev }(cur)
	cur = rt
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

// PanicError は、コンポーネントやイベントハンドラのpanic。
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
		w.writeSlot(tagError, 0, 0)
		w.writeString(e.Error())
		w.writeBox(e)
	default:
		w.writeThrown(&PanicError{p, debug.Stack()})
	}
}

// Object はJSの値への参照。Goから参照されなくなると手放される。
type Object struct {
	rt      *Runtime
	v       int64 // JSの側の番号。手放したら-1
	cleanup runtime.Cleanup
}

func (rt *Runtime) object(v uint32) *Object {
	o := &Object{rt: rt, v: int64(v)}
	o.cleanup = runtime.AddCleanup(o, rt.unref, v)
	return o
}

// unref は別のgoroutineから呼ばれるので、次にJSを動かすときまで溜めておく。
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

// Get はプロパティをたどる。途中がundefinedならnilになる。
// 数はfloat64、オブジェクトは*Object、配列は[]anyで返る。
func (o *Object) Get(path ...string) any { return property(o.rt, o, path) } //nolint:funcname // syscall/jsのValue.Getと同じ名前にする

// Call はメソッドを呼ぶ。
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
