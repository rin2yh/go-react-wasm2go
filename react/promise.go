package react

import (
	"runtime/debug"
	"sync"
)

// Promise is a value that a goroutine is getting. Create one with [NewPromise], and read it with [Ctx.Use].
type Promise[T any] struct {
	mu      sync.Mutex
	done    bool
	value   T
	err     error
	objects map[*Runtime]*Object
	waiting []func()
}

// NewPromise calls f in a new goroutine, and returns the [Promise] of its result. An error that f returns, or a panic in it, is raised where the promise is read.
//
// Each call starts again, and a component that waits for the first time does not keep its state. So create the promise outside the component that reads it, such as in an event handler or in a component above its [Suspense].
func NewPromise[T any](f func() (T, error)) *Promise[T] {
	p := &Promise[T]{objects: map[*Runtime]*Object{}}
	go p.settle(f)
	return p
}

func (p *Promise[T]) settle(f func() (T, error)) {
	value, err := attempt(f)
	p.mu.Lock()
	p.done, p.value, p.err = true, value, err
	waiting := p.waiting
	p.waiting = nil
	p.mu.Unlock()
	for _, tell := range waiting {
		tell()
	}
}

func attempt[T any](f func() (T, error)) (value T, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &PanicError{r, debug.Stack()}
		}
	}()
	return f()
}

func (p *Promise[T]) object(rt *Runtime) *Object {
	p.mu.Lock()
	defer p.mu.Unlock()
	if o := p.objects[rt]; o != nil {
		return o
	}
	if p.done {
		o := rt.call(fnSettled, p.result(), p.err != nil).(*Object)
		p.objects[rt] = o
		return o
	}
	var resolve, reject *Object
	o := rt.call(fnPromise, jsFunc(func(a []any) any {
		resolve, reject = a[0].(*Object), a[1].(*Object)
		return undefined
	})).(*Object)
	p.objects[rt] = o
	rt.waits++
	p.waiting = append(p.waiting, func() {
		rt.Post(func() {
			rt.waits--
			tell := resolve
			if p.err != nil {
				tell = reject
			}
			rt.call(fnApply, tell, p.result())
		})
	})
	return o
}

func (p *Promise[T]) result() any {
	if p.err != nil {
		return failure{p.err}
	}
	return box{p.value}
}

func (p *Promise[T]) read(rt *Runtime) T { return as[T](rt.call(fnUse, p.object(rt))) }

// Usable is what [Ctx.Use] can read: a [*Promise] or a [*Context].
type Usable[T any] interface{ read(rt *Runtime) T }

// Use returns the value of a promise or a context. While the promise has no value yet, the component stops there, and the nearest [Suspense] above shows its fallback. If the promise failed, the nearest [ErrorBoundary] catches the error.
//
// Unlike hooks, it can be called inside an if or a loop. It stops the component with a panic, so do not recover from it.
func (c *Ctx) Use[T any](from Usable[T]) T { return from.read(c.rt) }
