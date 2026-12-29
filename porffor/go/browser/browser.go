//go:build js && wasm

// Package browser は、Goに変換したReactを、ブラウザの本物のDOMにつなぐ。host.jsの相手。
package browser

import (
	"encoding/binary"
	"math"
	"os"
	sys "syscall/js"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"github.com/rin2yh/react-go/porffor/go/engine"
	"github.com/rin2yh/react-go/porffor/go/engine/base"
)

// 受け渡す値の種類。host.jsのenumと同じ並び。
const (
	tagUndefined = iota
	tagNull
	tagBool
	tagNumber
	tagLatin1
	tagUTF16
	tagObject
	tagFunction
	tagGuest // JSの関数
	tagThrow
)

const (
	opGet = 1 + iota
	opSet
	opHas
	opDelete
	opCall
	opNew
	opProto
	opObject
	opArray
	opInstance
	opError
)

type ref uint64

func refOf(v sys.Value) ref { return *(*ref)(unsafe.Pointer(&v)) }

type host struct {
	m      *base.Module
	buf    uint32
	values []sys.Value // 番号 -> ブラウザの値。まだ手放さない
	ids    map[ref]int
	guests map[int]sys.Value // JSの関数 -> ブラウザに見せた関数
	guest  map[ref]int
}

var reflect = sys.Global().Get("Reflect")

// Run は、変換したアプリを動かす。以後はブラウザのイベントで動く。
func Run() {
	h := &host{ids: map[ref]int{}, guests: map[int]sys.Value{}, guest: map[ref]int{}}
	h.id(sys.Global())
	h.m = engine.NewWithWASIReserve(base.NewWASI(base.WASIConfig{Stdout: os.Stdout, Stderr: os.Stderr}), h, 192<<20)
	engine.Initialize(h.m)
	h.buf = uint32(engine.Buf(h.m))
	engine.Init(h.m)
}

func (h *host) id(v sys.Value) int {
	r := refOf(v)
	i, ok := h.ids[r]
	if !ok {
		i = len(h.values)
		h.values, h.ids[r] = append(h.values, v), i
	}
	return i
}

func (h *host) slot(i int) []byte { return h.m.Memory[h.buf+uint32(i)*16:][:16] }

func (h *host) read(i int) any {
	s := h.slot(i)
	n, v := binary.LittleEndian.Uint32(s[4:]), math.Float64frombits(binary.LittleEndian.Uint64(s[8:]))
	switch binary.LittleEndian.Uint32(s) {
	case tagNull:
		return nil
	case tagBool:
		return v != 0
	case tagNumber:
		return v
	case tagLatin1:
		b := h.m.Memory[uint32(v):][:n]
		for _, c := range b {
			if c >= utf8.RuneSelf {
				r := make([]rune, n)
				for i, c := range b {
					r[i] = rune(c)
				}
				return string(r)
			}
		}
		return string(b)
	case tagUTF16:
		b, u := h.m.Memory[uint32(v):][:n*2], make([]uint16, n)
		for i := range u {
			u[i] = binary.LittleEndian.Uint16(b[i*2:])
		}
		return string(utf16.Decode(u))
	case tagObject, tagFunction:
		return h.values[int(v)]
	case tagGuest:
		return h.function(int(v))
	}
	return sys.Undefined()
}

func (h *host) write(i int, v sys.Value) {
	tag, n, x := uint32(tagUndefined), uint32(0), 0.0
	switch v.Type() {
	case sys.TypeNull:
		tag = tagNull
	case sys.TypeBoolean:
		tag = tagBool
		if v.Bool() {
			x = 1
		}
	case sys.TypeNumber:
		tag, x = tagNumber, v.Float()
	case sys.TypeString:
		s := v.String()
		tag, n = tagLatin1, uint32(len(s))
		for _, c := range []byte(s) {
			if c >= utf8.RuneSelf {
				tag = tagUTF16
				break
			}
		}
		if tag == tagLatin1 {
			p := uint32(engine.Alloc(h.m, int32(n)+1))
			copy(h.m.Memory[p:], s)
			x = float64(p)
		} else {
			u := utf16.Encode([]rune(s))
			n = uint32(len(u))
			p := uint32(engine.Alloc(h.m, int32(n*2)))
			for i, c := range u {
				binary.LittleEndian.PutUint16(h.m.Memory[p+uint32(i)*2:], c)
			}
			x = float64(p)
		}
	case sys.TypeObject:
		tag, x = tagObject, float64(h.id(v))
	case sys.TypeFunction:
		if g, ok := h.guest[refOf(v)]; ok {
			tag, x = tagGuest, float64(g)
		} else {
			tag, x = tagFunction, float64(h.id(v))
		}
	}
	h.put(i, tag, n, x)
}

func (h *host) put(i int, tag, n uint32, x float64) {
	s := h.slot(i)
	binary.LittleEndian.PutUint32(s, tag)
	binary.LittleEndian.PutUint32(s[4:], n)
	binary.LittleEndian.PutUint64(s[8:], math.Float64bits(x))
}

// function は、JSの関数をブラウザの関数にする。同じ関数には同じものを返すので、removeEventListenerも効く。
func (h *host) function(g int) sys.Value {
	if f, ok := h.guests[g]; ok {
		return f
	}
	f := sys.FuncOf(func(this sys.Value, a []sys.Value) any {
		h.write(0, this)
		for i, v := range a {
			h.write(i+1, v)
		}
		engine.Call(h.m, int32(g), int32(len(a)+1))
		return h.read(0)
	}).Value
	h.guests[g], h.guest[refOf(f)] = f, g
	return f
}

// Op は、変換したReactからの頼み。例外はpanicのまま通さず、JSの例外として返す。
func (h *host) Op(_ *base.Module, op, n int32) {
	a := make([]any, n)
	for i := range a {
		a[i] = h.read(i)
	}
	defer func() {
		switch e := recover().(type) {
		case nil:
		case sys.Error:
			h.put(0, tagThrow, 0, float64(h.id(e.Value)))
		default:
			panic(e)
		}
	}()
	h.write(0, h.do(op, a))
}

func (h *host) do(op int32, a []any) sys.Value {
	switch op {
	case opGet:
		return a[0].(sys.Value).Get(a[1].(string))
	case opSet:
		a[0].(sys.Value).Set(a[1].(string), a[2])
	case opHas:
		return reflect.Call("has", a...)
	case opDelete:
		a[0].(sys.Value).Delete(a[1].(string))
	case opCall:
		return reflect.Call("apply", a[0], a[1], sys.ValueOf(a[2:]))
	case opNew:
		return a[0].(sys.Value).New(a[2:]...)
	case opObject:
		return sys.Global().Get("Object").New()
	case opArray:
		return sys.Global().Get("Array").New()
	case opInstance:
		return sys.ValueOf(a[0].(sys.Value).InstanceOf(a[1].(sys.Value)))
	case opError:
		e := sys.Global().Get("Error").New(a[1])
		e.Set("name", a[0])
		e.Set("stack", a[2])
		return e
	}
	return sys.Undefined()
}
