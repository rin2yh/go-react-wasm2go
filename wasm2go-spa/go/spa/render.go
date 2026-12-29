package spa

import (
	_ "embed"
	"fmt"

	"github.com/rin2yh/react-go/wasm2go-spa/go/js"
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
	a.rt = react.NewRuntime(a.vm)
	var failed error
	u, err := a.run(func() (js.Value, bool) {
		v, thrown := a.vm.Run(reactBundle)
		if !thrown {
			failed = a.rt.Render(root)
		}
		return v, thrown
	})
	if failed != nil {
		return nil, nil, failed
	}
	return a, u, err
}

// Wake は、goroutineがstateを変えたことを知らせる。受け取ったらFlushを呼ぶ。
func (a *App) Wake() <-chan struct{} {
	if a.rt == nil {
		return nil
	}
	return a.rt.Wake()
}

// Flush は、goroutineが変えたstateを反映する。
func (a *App) Flush() (*Update, error) {
	var failed error
	u, err := a.run(func() (js.Value, bool) {
		defer func() {
			if r := recover(); r != nil {
				failed = fmt.Errorf("spa: stateを変えられない: %v", r)
			}
		}()
		a.rt.Flush()
		return js.Undefined, false
	})
	if failed != nil {
		return nil, failed
	}
	return u, err
}

// Boxes は、JSが持っているGoの値の数。
func (a *App) Boxes() int { return a.vm.Boxes() }
