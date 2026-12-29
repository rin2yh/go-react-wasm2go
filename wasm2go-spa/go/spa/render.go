package spa

import (
	_ "embed"
	"errors"

	"github.com/rin2yh/react-go/wasm2go-spa/go/react"
)

//go:embed react.qjsbc
var reactBundle []byte

// Render は、Goで書いたコンポーネントを本物のReactで描画する。
func Render(root react.Node) (*App, *Update, error) {
	a, err := New()
	if err != nil {
		return nil, nil, err
	}
	if _, err := a.Load(reactBundle); err != nil {
		return nil, nil, err
	}
	// ここまでの操作（ページにある要素の登録）も最初のUpdateに含めるので、消さずに続ける。
	var rc int32
	a.rt.Enter(func() {
		if err = a.rt.Render(root); err == nil {
			rc = a.m.Xrg_settle()
		}
	})
	if err != nil {
		return nil, nil, err
	}
	u, err := a.result(rc)
	return a, u, err
}

// Wake は、goroutineがstateを変えたことを知らせる。受け取ったらFlushを呼ぶ。
func (a *App) Wake() <-chan struct{} { return a.rt.Wake() }

// Flush は、goroutineが変えたstateを反映する。
func (a *App) Flush() (*Update, error) {
	var rc int32
	var err error
	a.rt.Enter(func() {
		defer func() {
			if r := recover(); r != nil {
				e, ok := r.(error)
				if !ok {
					panic(r)
				}
				err = errors.Join(errors.New("spa: stateを変えられない"), e)
			}
		}()
		a.m.Xrg_begin()
		a.rt.Flush()
		rc = a.m.Xrg_settle()
	})
	if err != nil {
		return nil, err
	}
	return a.result(rc)
}

// Handles は、JSが持っているGoの値の数。
func (a *App) Handles() int { return a.rt.Handles() }

// host はQuickJSからGoへの呼び出し。
type host struct{ a *App }

func (h host) Xcall(id, p, n int32) int32 {
	val, thrown := h.a.rt.HandleCall(int(id), h.a.mem()[uint32(p):uint32(p)+uint32(n)])
	h.a.write(val)
	if thrown {
		return 1
	}
	return 0
}

func (h host) Xread() { h.a.rt.HandleRead() }

func (h host) Xfree(id int32) { h.a.rt.HandleFree(int(id)) }

// engine はGoからQuickJSへの呼び出し。
type engine struct{ a *App }

func (e engine) Call(fn int, args []byte) ([]byte, bool) {
	m := e.a.m
	e.a.write(args)
	thrown := m.Xrg_call(int32(fn)) != 0
	p, n := uint32(m.Xrg_val()), uint32(m.Xrg_val_len())
	return e.a.mem()[p : p+n], thrown
}

func (e engine) Unref(id int) { e.a.m.Xrg_unref(int32(id)) }

func (a *App) mem() []byte { return *a.m.Xmemory().Slice() }

func (a *App) write(b []byte) {
	p := uint32(a.m.Xrg_in(int32(len(b))))
	copy(a.mem()[p:], b)
}
