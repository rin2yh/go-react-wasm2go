//go:build js && wasm

package browser

import (
	"runtime/debug"
	sys "syscall/js"

	"github.com/rin2yh/goreact/internal/guest"
	"github.com/rin2yh/goreact/internal/wire"
	"github.com/rin2yh/goreact/react"
)

type link struct{ *host }

func (l link) Enter() { l.alive(); guest.Enter(l.m) }
func (l link) Leave() { guest.Leave(l.m); l.alive() }
func (l link) Ask()   { guest.Ask(l.m) }

func (l link) Send(slots, text []byte) {
	p := uint32(guest.Send(l.m, int32(len(slots)), int32(len(text))))
	copy(l.m.Memory[p:], slots)
	copy(l.m.Memory[p+uint32(len(slots)):], text)
}

func (l link) Received() ([]byte, uint32) { return l.m.Memory, uint32(guest.Out(l.m)) }
func (l link) LetGo(held uint32)          { guest.LetGo(l.m, int32(held)) }

var shared *host

func Mount(id string, n react.Node) {
	start()
	apply(func() error { return shared.react.Render(id, n) })
}

func MountHydrated(id string, n react.Node) {
	start()
	apply(func() error { return shared.react.Hydrate(id, n) })
}

func start() {
	if shared == nil {
		debug.SetGCPercent(10)
		shared = open(wire.Memory, func() {})
		rt := react.NewRuntime(link{shared})
		shared.react = rt
		go func() {
			for range rt.Wake() {
				apply(rt.Apply)
			}
		}()
	}
}

func apply(f func() error) {
	rt := shared.react
	rt.Enter(func() {
		if err := f(); err != nil {
			rt.Report(err)
		}
	})
}

func Render(id string, n react.Node) {
	Mount(id, n)
	select {}
}

func Hydrate(id string, n react.Node) {
	MountHydrated(id, n)
	select {}
}

func ValueOf(o *react.Object) sys.Value { //nolint:funcname // same name as ValueOf in syscall/js
	if o == nil {
		return sys.Null()
	}
	v := sys.Undefined()
	shared.caught = &v
	o.Get("valueOf")
	return v
}
