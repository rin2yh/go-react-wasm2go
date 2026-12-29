//go:build js && wasm

package browser

import (
	"runtime/debug"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/js"
	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/react"
)

// open は、本物のwindowにつながったQuickJSを作る。
func open() *realm {
	debug.SetGCPercent(400) // QuickJSのメモリが大きいので、GCの頻度を下げる
	vm, err := js.New()
	if err != nil {
		panic(err)
	}
	return newRealm(vm)
}

// load はqjscのバイトコードを実行する。
func (r *realm) load(code []byte) {
	r.run(func() {
		v, thrown := r.vm.Run(code)
		if thrown {
			r.report(v)
			return
		}
		r.vm.Free(v)
	})
}

// RunScript は、JSで書いたアプリのバイトコードを動かす。戻らない。
func RunScript(code []byte) {
	open().load(code)
	select {}
}

// App は、Goで書いたアプリ。
type App struct {
	r  *realm
	rt *react.Runtime
}

// Mount は、id の要素の中に n を描画する。
func Mount(id string, n react.Node) *App {
	a := &App{r: open()}
	a.rt = react.NewRuntime(a.r.vm)
	a.r.enter = a.rt.Enter
	a.r.load(react.Bundle)
	a.apply(func() error { return a.rt.Render(id, n) })
	go func() {
		for range a.rt.Wake() { // goroutineがstateを変えた
			a.apply(a.rt.Apply)
		}
	}()
	return a
}

func (a *App) apply(f func() error) {
	a.r.run(func() {
		if err := f(); err != nil {
			a.r.report(a.r.vm.Error(err.Error(), nil, nil))
		}
	})
}

// Render はMountと同じだが、戻らない。mainで使う。
func Render(id string, n react.Node) {
	Mount(id, n)
	select {}
}
