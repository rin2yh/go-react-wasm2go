package server

import (
	"encoding/binary"
	"io"
	"math"
	"unicode/utf16"

	"github.com/rin2yh/goreact/internal/engineserver"
	"github.com/rin2yh/goreact/internal/engineserver/base"
	"github.com/rin2yh/goreact/react"
)

const (
	tagUndefined = iota
	tagNull
	tagBool
	tagNumber
	tagLatin1
	tagUTF16
	tagObject
	tagFunction
)

const (
	opGet = 1 + iota
	opSet
	opHas
	opDelete
	opCall
	opNew
	_
	opObject
	opArray
	_
	opError
	opRelease
	opCopies
	opTrees
	opWeaken
	opFree
	opGone
	opGo
)

const (
	memory   = 224 << 20
	notANode = ^uint32(0)
)

type object struct {
	fields   map[string]any
	function bool
}

type undefined struct{}

type host struct {
	m      *base.Module
	buf    uint32
	values []*object
	free   []int
	gone   []int
	react  *react.Runtime
}

func open() *host {
	h := &host{}
	global := h.add(false)
	for _, class := range []string{"Object", "EventTarget"} {
		constructor := h.add(true)
		constructor.fields["prototype"] = h.add(false)
		global.fields[class] = constructor
	}
	target := global.fields["EventTarget"].(*object).fields["prototype"].(*object)
	target.fields["addEventListener"], target.fields["removeEventListener"] = h.add(true), h.add(true)
	global.fields["Function"] = h.add(true)
	console := h.add(false)
	for _, level := range []string{"error", "warn", "info", "log", "debug"} {
		console.fields[level] = h.add(true)
	}
	global.fields["console"] = console
	h.m = engine.NewWithWASIReserve(base.NewWASI(base.WASIConfig{Stdout: io.Discard, Stderr: io.Discard}), h, memory)
	engine.Initialize(h.m)
	h.buf = uint32(engine.Buf(h.m))
	engine.Init(h.m)
	engine.Call(h.m, -1, 0)
	h.react = react.NewRuntime(link{h})
	return h
}

func (h *host) close() {
	engine.ReleaseMemory(h.m)
	h.m, h.values, h.free, h.gone = nil, nil, nil, nil
}

func (h *host) add(function bool) *object {
	o := &object{fields: map[string]any{}, function: function}
	if n := len(h.free); n > 0 {
		h.values[h.free[n-1]], h.free = o, h.free[:n-1]
	} else {
		h.values = append(h.values, o)
	}
	return o
}

func (h *host) id(o *object) int {
	for i, v := range h.values {
		if v == o {
			return i
		}
	}
	h.values = append(h.values, o)
	return len(h.values) - 1
}

func (h *host) slot(i int) []byte { return h.m.Memory[h.buf+uint32(i)*16:][:16] }

func (h *host) number(i int) float64 {
	return math.Float64frombits(binary.LittleEndian.Uint64(h.slot(i)[8:]))
}

func (h *host) read(i int) any {
	s := h.slot(i)
	n, v := binary.LittleEndian.Uint32(s[4:]), h.number(i)
	switch binary.LittleEndian.Uint32(s) {
	case tagNull:
		return nil
	case tagBool:
		return v != 0
	case tagNumber:
		return v
	case tagLatin1:
		r := make([]rune, n)
		for i, c := range h.m.Memory[uint32(v):][:n] {
			r[i] = rune(c)
		}
		return string(r)
	case tagUTF16:
		b, u := h.m.Memory[uint32(v):][:n*2], make([]uint16, n)
		for i := range u {
			u[i] = binary.LittleEndian.Uint16(b[i*2:])
		}
		return string(utf16.Decode(u))
	case tagObject, tagFunction:
		if int(v) < len(h.values) && h.values[int(v)] != nil {
			return h.values[int(v)]
		}
	}
	return undefined{}
}

func (h *host) write(v any) {
	tag, x := uint32(tagUndefined), 0.0
	switch v := v.(type) {
	case nil:
		tag = tagNull
	case bool:
		tag = tagBool
		if v {
			x = 1
		}
	case float64:
		tag, x = tagNumber, v
	case *object:
		tag, x = tagObject, float64(h.id(v))
		if v.function {
			tag = tagFunction
		}
	}
	h.put(0, tag, x)
}

func (h *host) put(i int, tag uint32, x float64) {
	s := h.slot(i)
	binary.LittleEndian.PutUint32(s, tag)
	binary.LittleEndian.PutUint32(s[4:], 0)
	binary.LittleEndian.PutUint64(s[8:], math.Float64bits(x))
}

func (h *host) Unwind(*base.Module) int32 { return 1 } //nolint:funcname // the name is fixed by the interface that wasm2go generates in internal/engineserver

func (h *host) Op(_ *base.Module, op, n int32) { //nolint:funcname // the name is fixed by the interface that wasm2go generates in internal/engineserver
	switch {
	case op == opGo:
		h.react.Execute(uint32(h.number(0)))
	case op >= opRelease:
		h.sweep(op)
	default:
		a := make([]any, n)
		for i := range a {
			a[i] = h.read(i)
		}
		h.write(h.do(op, a))
	}
}

func (h *host) do(op int32, a []any) any {
	switch op {
	case opObject, opArray, opError, opNew:
		return h.add(op == opNew)
	case opCall:
		return nil
	}
	if len(a) < 2 {
		return undefined{}
	}
	o, _ := a[0].(*object)
	if o == nil {
		return undefined{}
	}
	name, _ := a[1].(string)
	switch op {
	case opGet:
		if v, ok := o.fields[name]; ok {
			return v
		}
	case opSet:
		if len(a) > 2 {
			o.fields[name] = a[2]
		}
	case opHas:
		_, ok := o.fields[name]
		return ok
	case opDelete:
		delete(o.fields, name)
	}
	return undefined{}
}

func (h *host) list(i int) []byte {
	return h.m.Memory[uint32(h.number(i*2)):][:uint32(h.number(i*2+1))*4]
}

func visit(b []byte, f func(i, n int)) {
	for i := 0; i < len(b); i += 4 {
		f(i/4, int(int32(binary.LittleEndian.Uint32(b[i:]))))
	}
}

func (h *host) release(i int) bool {
	if i <= 0 || i >= len(h.values) || h.values[i] == nil {
		return false
	}
	h.values[i] = nil
	h.free = append(h.free, i)
	return true
}

func (h *host) sweep(op int32) {
	switch op {
	case opFree:
		h.release(int(h.number(0)))
	case opGone:
		visit(h.list(0), func(_, n int) { h.react.Forget(uint32(n)) })
	case opRelease:
		visit(h.list(0), func(_, n int) { h.release(n) })
	case opCopies, opWeaken:
		visit(h.list(0), func(_, n int) { h.gone = append(h.gone, n) })
	case opTrees:
		a := h.list(0)
		visit(a, func(i, n int) {
			switch n {
			case -2:
				h.release(i)
			case 0:
				binary.LittleEndian.PutUint32(a[i*4:], notANode)
			}
		})
	}
}

func (h *host) drop() {
	for _, n := range h.gone {
		if h.release(n) {
			engine.Drop(h.m, 0, int32(n))
		}
	}
	h.gone = h.gone[:0]
}

type link struct{ *host }

func (l link) Enter() { l.drop(); engine.Enter(l.m) }
func (l link) Leave() { engine.Leave(l.m) }
func (l link) Ask()   { engine.Ask(l.m) }

func (l link) Send(slots, text []byte) {
	p := uint32(engine.Send(l.m, int32(len(slots)), int32(len(text))))
	copy(l.m.Memory[p:], slots)
	copy(l.m.Memory[p+uint32(len(slots)):], text)
}

func (l link) Received() ([]byte, uint32) { return l.m.Memory, uint32(engine.Out(l.m)) }
func (l link) LetGo(held uint32)          { engine.Letgo(l.m, int32(held)) }
