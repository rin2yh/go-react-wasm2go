//go:build js && wasm

package browser

import (
	"runtime/debug"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine"
	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/react"
)

// link は、Goのコンポーネントと、変換したReact（../../web/runtime.js）との出入り口。
type link struct{ *host }

func (l link) Enter() { l.alive(); engine.Enter(l.m) }
func (l link) Leave() { engine.Leave(l.m); l.alive() }
func (l link) Ask()   { engine.Ask(l.m) }

func (l link) Send(slots, text []byte) {
	p := uint32(engine.Send(l.m, int32(len(slots)), int32(len(text))))
	copy(l.m.Memory[p:], slots)
	copy(l.m.Memory[p+uint32(len(slots)):], text)
}

func (l link) Received() ([]byte, uint32) { return l.m.Memory, uint32(engine.Out(l.m)) }
func (l link) LetGo(held uint32)          { engine.Letgo(l.m, int32(held)) }

var shared *host // 1ページに1つ。いくつ描画しても、同じReactを使う

// Mount は、id の要素の中に n を描画する。
func Mount(id string, n react.Node) {
	if shared == nil {
		debug.SetGCPercent(10)
		shared = open(appMemory, func() {})
		rt := react.NewRuntime(link{shared})
		shared.react = rt
		go func() {
			for range rt.Wake() { // goroutineがstateを変えた
				apply(rt.Apply)
			}
		}()
	}
	apply(func() error { return shared.react.Render(id, n) })
}

func apply(f func() error) {
	rt := shared.react
	rt.Enter(func() {
		if err := f(); err != nil {
			rt.Report(err)
		}
	})
}

// Render はMountと同じだが、戻らない。mainで使う。
func Render(id string, n react.Node) {
	Mount(id, n)
	select {}
}
