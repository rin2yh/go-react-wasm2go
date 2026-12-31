//go:build js && wasm

//nolint:nocomment // doc comments, until go-rinlint can allow them: https://github.com/rin2yh/goreact/issues/70
package browser

import (
	"runtime/debug"
	sys "syscall/js"

	"github.com/rin2yh/goreact/internal/guest"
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
	if shared == nil {
		debug.SetGCPercent(10)
		shared = open(appMemory, func() {})
		rt := react.NewRuntime(link{shared})
		shared.react = rt
		go func() {
			for range rt.Wake() {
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

// Render renders n into the element with the given id. It does not return, so call it at the end of main.
func Render(id string, n react.Node) {
	Mount(id, n)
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
