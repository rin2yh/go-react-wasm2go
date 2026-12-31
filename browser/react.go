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

// Mount renders n into the element with the given id and returns. However many times it is called on one page, the same React is used.
func Mount(id string, n react.Node) {
	start()
	apply(func() error { return shared.react.Render(id, n) })
}

// MountHydrated does what [Hydrate] does, and returns.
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

// Render renders n into the element with the given id. It does not return, so call it at the end of main.
func Render(id string, n react.Node) {
	Mount(id, n)
	select {}
}

// Hydrate takes over the HTML that package server rendered into the element with the given id, keeping its elements. Pass the same node as on the server. When the element is empty, it renders as [Render] does. It does not return, so call it at the end of main.
//
// Input made before the wasm starts is not passed to the components.
func Hydrate(id string, n react.Node) {
	MountHydrated(id, n)
	select {}
}

// ValueOf returns the [syscall/js] value of o, for drawing on a canvas or passing an element to a library loaded in the page. For nil it returns [syscall/js.Null], so ValueOf(ref.Node()) is null while the element is not on the screen.
//
// Call it where [react.Object.Call] is allowed, such as in an effect or a handler.
func ValueOf(o *react.Object) sys.Value { //nolint:funcname // same name as ValueOf in syscall/js
	if o == nil {
		return sys.Null()
	}
	v := sys.Undefined()
	shared.caught = &v
	o.Get("valueOf")
	return v
}
