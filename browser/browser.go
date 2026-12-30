//go:build js && wasm

// Package browser は、Goに変換したReactを、ブラウザの本物のDOMにつなぐ。dev/convert/bridge.cjsの相手。
package browser

import (
	_ "embed"
	"encoding/binary"
	"math"
	"os"
	"runtime/debug"
	"strings"
	sys "syscall/js"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"github.com/rin2yh/go-react-wasm2go/internal/engine"
	"github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	"github.com/rin2yh/go-react-wasm2go/react"
)

// 受け渡す値の種類。dev/convert/bridge.cjsのenumと同じ並び。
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
	tagArray
	tagBigInt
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
	// 使い終えたものの解放（dev/convert/entry.c）
	opRelease
	opCopies
	opTrees
	opWeaken
	opFree
	// Goのコンポーネント（react）
	opGone // JSから消えた、Goの値
	opGo   // Goの関数を呼ぶ
)

type ref uint64

func refOf(v sys.Value) ref { return *(*ref)(unsafe.Pointer(&v)) }

type host struct {
	m      *base.Module
	buf    uint32
	values []sys.Value // 番号 -> ブラウザの値。弱く持っているものはundefined
	ids    map[ref]int
	free   []int
	weak   weak
	weakly int              // 弱く持っている組の数。0なら、関数が呼ばれるたびに調べなくてよい
	guests map[int]sys.Func // JSの関数 -> ブラウザに見せた関数。関数そのものは、weak.jsが弱く持つ
	forgot int              // 前のGoのGCのあとに手放した数
	alive  func()           // JSを動かすたびに呼ぶ
	react  *react.Runtime
}

//go:embed weak.js
var weakJS string

// weak は、weak.jsの表。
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

const appMemory = 208 << 20

// Run は、JSXで書いて変換したアプリを動かす。戻らない。
func Run() {
	debug.SetGCPercent(10)
	open(appMemory, func() {})
	select {}
}

// RunConformance は、React本体のテストを動かす（dev/conformance）。どれを動かすかは、ページのtestNameで決まる。戻らない。
func RunConformance() {
	now := sys.Global().Get("performance")
	debug.SetGCPercent(10)                                               // JSのメモリの予約が大きいので、割合が既定のままだと、GoのGCがほとんど動かない
	open(1400<<20, func() { sys.Global().Set("last", now.Call("now")) }) // まだ動いていることを知らせる
	select {}
}

// open は、JSを読み込んで始める。memoryは、JSのメモリの上限（c.shのARENA）に、スタックとGCの表を足した大きさ。足りないと、倍の領域を取り直す。
func open(memory int, alive func()) *host {
	h := &host{alive: alive, ids: map[ref]int{}, guests: map[int]sys.Func{}}
	h.weak = newWeak(func(a []sys.Value) {
		h.free = append(h.free, a[0].Int())
		engine.Drop(h.m, 0, int32(a[0].Int()))
	}, func(a []sys.Value) {
		id := a[0].Int()
		h.guests[id].Release()
		delete(h.guests, id)
		engine.Drop(h.m, 1, int32(id))
	})
	h.id(sys.Global())
	h.m = engine.NewWithWASIReserve(base.NewWASI(base.WASIConfig{Stdout: os.Stdout, Stderr: os.Stderr}), h, memory)
	engine.Initialize(h.m)
	h.buf = uint32(engine.Buf(h.m))
	engine.Init(h.m)
	h.function(-1).Invoke()
	if n := len(h.m.Memory); n > memory {
		println("JSのメモリの予約が足りない:", n>>20, "MB")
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
	case tagBigInt:
		return sys.Global().Call("BigInt", string(h.m.Memory[uint32(v):][:n]))
	case tagObject, tagFunction, tagArray:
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
		if v.InstanceOf(array) {
			tag = tagArray
		}
	case sys.TypeFunction:
		tag = tagFunction
		if i, ok := h.ids[refOf(v)]; ok {
			x = float64(i)
		} else if g := h.weak.functionOf.Invoke(v); g.Type() == sys.TypeNumber {
			tag, x = tagGuest, g.Float()
		} else {
			x = float64(h.id(v))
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
		engine.Call(h.m, int32(g), int32(len(a)+1))
		h.alive()
		return h.read(0)
	})
	v := h.weak.show.Invoke(f.Value, g)
	f.Value = sys.Undefined() // 強く持たない
	h.guests[g] = f
	return v
}

// Op は、変換したReactからの頼み。例外はpanicのまま通さず、JSの例外として返す。
func (h *host) Op(_ *base.Module, op, n int32) { //nolint:funcname // 名前は、wasm2goがinternal/engineに作るインターフェースで決まる
	if op == opGo {
		h.react.Execute(uint32(h.read(0).(float64)))
		return
	}
	if op >= opRelease {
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
		return array.New()
	case opInstance:
		return sys.ValueOf(a[0].(sys.Value).InstanceOf(a[1].(sys.Value)))
	case opError:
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
