//go:build js && wasm

package browser

import (
	_ "embed"
	"encoding/binary"
	"os"
	"runtime/debug"
	"strings"
	sys "syscall/js"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"github.com/rin2yh/goreact/internal/guest"
	"github.com/rin2yh/goreact/internal/wire"
	"github.com/rin2yh/goreact/react"
)

type ref uint64

func refOf(v sys.Value) ref { return *(*ref)(unsafe.Pointer(&v)) }

type host struct {
	m      *guest.Module
	buf    uint32
	values []sys.Value
	ids    map[ref]int
	free   []int
	weak   weak
	weakly int
	guests map[int]sys.Func
	forgot int
	alive  func()
	react  *react.Runtime
	caught *sys.Value
}

//go:embed weak.js
var weakJS string

type weak struct{ find, copyOf, functionOf, shown, show, copy, roots, tree, restore, weaken sys.Value }

func newWeak(drop, dropFunction func(a []sys.Value)) weak {
	fn := func(f func([]sys.Value)) sys.Func {
		return sys.FuncOf(func(_ sys.Value, a []sys.Value) any { f(a); return nil })
	}
	t := sys.Global().Get("Function").New("return "+weakJS[strings.Index(weakJS, "(drop"):]).Invoke().Invoke(fn(drop), fn(dropFunction))
	return weak{t.Get("find"), t.Get("copyOf"), t.Get("functionOf"), t.Get("shown"), t.Get("show"), t.Get("copy"), t.Get("roots"), t.Get("tree"), t.Get("restore"), t.Get("weaken")}
}

var (
	reflect = sys.Global().Get("Reflect")
	array   = sys.Global().Get("Array")
)

const (
	conformanceMemory = 1416 << 20
)

// Run runs converted JS. Apps do not use it.
func Run() {
	debug.SetGCPercent(10)
	open(wire.Memory, func() {})
	select {}
}

// RunConformance runs React's own tests. Apps do not use it.
func RunConformance() {
	now := sys.Global().Get("performance")
	debug.SetGCPercent(10)
	open(conformanceMemory, func() { sys.Global().Set("last", now.Call("now")) })
	select {}
}

func open(memory int, alive func()) *host {
	h := &host{alive: alive, ids: map[ref]int{}, guests: map[int]sys.Func{}}
	h.weak = newWeak(func(a []sys.Value) {
		h.free = append(h.free, a[0].Int())
		guest.Drop(h.m, 0, int32(a[0].Int()))
	}, func(a []sys.Value) {
		id := a[0].Int()
		h.guests[id].Release()
		delete(h.guests, id)
		guest.Drop(h.m, 1, int32(id))
	})
	h.id(sys.Global())
	h.m = guest.New(guest.NewWASI(guest.WASIConfig{Stdout: os.Stdout, Stderr: os.Stderr}), h, memory)
	guest.Initialize(h.m)
	h.buf = uint32(guest.Buf(h.m))
	guest.Init(h.m)
	h.function(-1).Invoke()
	if n := len(h.m.Memory); n > memory {
		println("not enough memory reserved for JS:", n>>20, "MB")
	}
	return h
}

func (h *host) id(v sys.Value) int {
	if i, ok := h.ids[refOf(v)]; ok {
		return i
	}
	switch t := h.weak.find.Invoke(v); t.Type() {
	case sys.TypeNumber:
		return t.Int()
	case sys.TypeObject:
		h.restore(t)
		if i, ok := h.ids[refOf(v)]; ok {
			return i
		}
		if t := h.weak.copyOf.Invoke(v); t.Type() == sys.TypeNumber {
			return t.Int()
		}
	}
	var i int
	if n := len(h.free); n > 0 {
		i, h.free = h.free[n-1], h.free[:n-1]
	} else {
		i, h.values = len(h.values), append(h.values, sys.Value{})
	}
	h.values[i], h.ids[refOf(v)] = v, i
	return i
}

func (h *host) slot(i int) []byte { return h.m.Memory[h.buf+uint32(i)*wire.SlotSize:][:wire.SlotSize] }

func (h *host) read(i int) any {
	tag, n, v := wire.Read(h.slot(i))
	switch tag {
	case wire.TagNull:
		return nil
	case wire.TagBool:
		return v != 0
	case wire.TagNumber:
		return v
	case wire.TagLatin1:
		return wire.DecodeLatin1(h.m.Memory[uint32(v):][:n])
	case wire.TagUTF16:
		return wire.DecodeUTF16(h.m.Memory[uint32(v):][:n*2])
	case wire.TagBigInt:
		return sys.Global().Call("BigInt", string(h.m.Memory[uint32(v):][:n]))
	case wire.TagObject, wire.TagFunction, wire.TagArray:
		return h.values[int(v)]
	case wire.TagGuest:
		return h.function(int(v))
	}
	return sys.Undefined()
}

func (h *host) write(i int, v sys.Value) {
	tag, n, x := uint32(wire.TagUndefined), uint32(0), 0.0
	switch v.Type() {
	case sys.TypeNull:
		tag = wire.TagNull
	case sys.TypeBoolean:
		tag = wire.TagBool
		if v.Bool() {
			x = 1
		}
	case sys.TypeNumber:
		tag, x = wire.TagNumber, v.Float()
	case sys.TypeString:
		s := v.String()
		tag, n = wire.TagLatin1, uint32(len(s))
		for _, c := range []byte(s) {
			if c >= utf8.RuneSelf {
				tag = wire.TagUTF16
				break
			}
		}
		if tag == wire.TagLatin1 {
			p := uint32(guest.Alloc(h.m, int32(n)+1))
			copy(h.m.Memory[p:], s)
			x = float64(p)
		} else {
			u := utf16.Encode([]rune(s))
			n = uint32(len(u))
			p := uint32(guest.Alloc(h.m, int32(n*2)))
			for i, c := range u {
				binary.LittleEndian.PutUint16(h.m.Memory[p+uint32(i)*2:], c)
			}
			x = float64(p)
		}
	case sys.TypeObject:
		tag, x = wire.TagObject, float64(h.id(v))
		if v.InstanceOf(array) {
			tag = wire.TagArray
		}
	case sys.TypeFunction:
		tag = wire.TagFunction
		if i, ok := h.ids[refOf(v)]; ok {
			x = float64(i)
		} else if g := h.weak.functionOf.Invoke(v); g.Type() == sys.TypeNumber {
			tag, x = wire.TagGuest, g.Float()
		} else {
			x = float64(h.id(v))
		}
	}
	wire.Put(h.slot(i), tag, n, x)
}

func (h *host) function(g int) sys.Value {
	if old, ok := h.guests[g]; ok {
		if f := h.weak.shown.Invoke(g); f.Type() == sys.TypeFunction {
			return f
		}
		old.Release()
	}
	f := sys.FuncOf(func(this sys.Value, a []sys.Value) any {
		if h.weakly > 0 {
			if t := h.weak.find.Invoke(h.weak.shown.Invoke(g)); t.Type() == sys.TypeObject {
				h.restore(t)
			}
		}
		h.write(0, this)
		for i, v := range a {
			h.write(i+1, v)
		}
		h.alive()
		guest.Call(h.m, int32(g), int32(len(a)+1))
		h.alive()
		return h.read(0)
	})
	v := h.weak.show.Invoke(f.Value, g)
	f.Value = sys.Undefined()
	h.guests[g] = f
	return v
}

func (h *host) Unwind(*guest.Module) (done int32) { //nolint:funcname // the name is fixed by the interface that wasm2go generates in internal/engine
	defer func() {
		_ = recover()
		done = 1
	}()
	panic("browser: unwind")
}

func (h *host) Op(_ *guest.Module, op, n int32) { //nolint:funcname // the name is fixed by the interface that wasm2go generates in internal/engine
	if op == wire.OpGo {
		h.react.Execute(uint32(h.read(0).(float64)))
		return
	}
	if op >= wire.OpRelease {
		h.sweep(op)
		return
	}
	a := make([]any, n)
	for i := range a {
		a[i] = h.read(i)
	}
	defer func() {
		switch e := recover().(type) {
		case nil:
		case sys.Error:
			wire.Put(h.slot(0), wire.TagThrow, 0, float64(h.id(e.Value)))
		default:
			panic(e)
		}
	}()
	h.write(0, h.do(op, a))
}

func (h *host) do(op int32, a []any) sys.Value {
	switch op {
	case wire.OpGet:
		v := a[0].(sys.Value)
		if h.caught != nil {
			*h.caught, h.caught = v, nil
		}
		return v.Get(a[1].(string))
	case wire.OpSet:
		a[0].(sys.Value).Set(a[1].(string), a[2])
	case wire.OpHas:
		return reflect.Call("has", a...)
	case wire.OpDelete:
		a[0].(sys.Value).Delete(a[1].(string))
	case wire.OpCall:
		return reflect.Call("apply", a[0], a[1], sys.ValueOf(a[2:]))
	case wire.OpNew:
		return a[0].(sys.Value).New(a[2:]...)
	case wire.OpObject:
		return sys.Global().Get("Object").New()
	case wire.OpArray:
		return array.New()
	case wire.OpInstance:
		return sys.ValueOf(a[0].(sys.Value).InstanceOf(a[1].(sys.Value)))
	case wire.OpError:
		c := sys.Global().Get(a[0].(string))
		if c.Type() != sys.TypeFunction {
			c = sys.Global().Get("Error")
		}
		e := c.New(a[1])
		if e.Get("name").String() != a[0] {
			e.Set("name", a[0])
		}
		e.Set("stack", a[2])
		return e
	}
	return sys.Undefined()
}
