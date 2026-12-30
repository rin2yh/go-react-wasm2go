package react

import (
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"slices"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"
)

// JSとの間で受け渡す値の種類。1つが16バイト（種類、長さ、値）で、配列などは中身があとに続く。dev/convert/bridge.cjs と揃える。
const (
	tagUndefined = 0
	tagNull      = 1
	tagBool      = 2
	tagNumber    = 3
	tagLatin1    = 4
	tagUTF16     = 5
	tagArray     = 12
	tagObject    = 13 // 名前と値の組
	tagElement   = 14 // key、型、props
	tagHeld      = 15 // Goが持っているJSの値
	tagBox       = 16 // Goの値
	tagFunc      = 17 // Goの関数
	tagError     = 18 // 文面、Goの値
)

// boxed は、JSから戻ってきたGoの値。
type boxed struct{ v any }

// reader は、JSから渡された値を前から読む。
type reader struct {
	rt     *Runtime
	memory []byte
	at     uint32
}

func (rt *Runtime) received() *reader {
	m, at := rt.link.Received()
	return &reader{rt, m, at}
}

func (r *reader) value() any {
	s := r.memory[r.at:][:16]
	r.at += 16
	n, v := binary.LittleEndian.Uint32(s[4:]), math.Float64frombits(binary.LittleEndian.Uint64(s[8:]))
	switch binary.LittleEndian.Uint32(s) {
	case tagBool:
		return v != 0
	case tagNumber:
		return v
	case tagLatin1:
		b := r.memory[uint32(v):][:n]
		for i, c := range b {
			if c >= utf8.RuneSelf {
				u := utf8.AppendRune(slices.Clone(b[:i]), rune(c))
				for _, c := range b[i+1:] {
					u = utf8.AppendRune(u, rune(c))
				}
				return string(u)
			}
		}
		return string(b)
	case tagUTF16:
		b, u := r.memory[uint32(v):][:n*2], make([]uint16, n)
		for i := range u {
			u[i] = binary.LittleEndian.Uint16(b[i*2:])
		}
		return string(utf16.Decode(u))
	case tagArray:
		a := make([]any, int(v))
		for i := range a {
			a[i] = r.value()
		}
		return a
	case tagHeld:
		return r.rt.object(uint32(v))
	case tagBox:
		return boxed{r.rt.boxes[uint32(v)].v}
	}
	return nil
}

// writer は、JSに渡す値を並べる。木をまとめて1回で渡すので、JSとの行き来が少なくて済む。
type writer struct {
	rt          *Runtime
	slots, text []byte
}

// writer は、使い終えたものを使い回す。値を並べている途中で、別のJSの関数を呼ぶことがある。
func (rt *Runtime) writer() *writer {
	if n := len(rt.writers); n > 0 {
		w := rt.writers[n-1]
		rt.writers = rt.writers[:n-1]
		w.reset()
		return w
	}
	return &writer{rt: rt}
}

func (w *writer) reset() { w.slots, w.text = w.slots[:0], w.text[:0] }

func (w *writer) send() {
	w.rt.link.Send(w.slots, w.text)
	w.rt.writers = append(w.rt.writers, w)
}

func (w *writer) writeSlot(tag, n uint32, v float64) {
	w.slots = binary.LittleEndian.AppendUint32(w.slots, tag)
	w.slots = binary.LittleEndian.AppendUint32(w.slots, n)
	w.slots = binary.LittleEndian.AppendUint64(w.slots, math.Float64bits(v))
}

func (w *writer) writeNumber(v float64) { w.writeSlot(tagNumber, 0, v) }
func (w *writer) writeArray(n int)      { w.writeSlot(tagArray, 0, float64(n)) }
func (w *writer) writeObject(n int)     { w.writeSlot(tagObject, 0, float64(n)) }

func (w *writer) writeBool(v bool) {
	n := 0.0
	if v {
		n = 1
	}
	w.writeSlot(tagBool, 0, n)
}

func (w *writer) writeString(s string) {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			if len(w.text)%2 != 0 {
				w.text = append(w.text, 0)
			}
			at := len(w.text)
			for _, c := range utf16.Encode([]rune(s)) {
				w.text = binary.LittleEndian.AppendUint16(w.text, c)
			}
			w.writeSlot(tagUTF16, uint32(len(w.text)-at)/2, float64(at))
			return
		}
	}
	w.writeSlot(tagLatin1, uint32(len(s)), float64(len(w.text)))
	w.text = append(w.text, s...)
}

// writeBox は、Goの値を中身の見えない箱として渡す。等しい値は同じ箱になる。
func (w *writer) writeBox(v any) { w.show(tagBox, v, ident(v)) }

// writeFunc は、Goの関数をJSの関数として渡す。
func (w *writer) writeFunc(f jsFunc) { w.show(tagFunc, f, nil) }

// show は、値に番号を付けて渡す。JSから消えると、Forgetで手放す。
func (w *writer) show(tag uint32, v, key any) {
	rt := w.rt
	id, ok := uint32(0), false
	if key != nil {
		id, ok = rt.ids[key]
	}
	if !ok {
		if n := len(rt.unused); n > 0 {
			id, rt.unused = rt.unused[n-1], rt.unused[:n-1]
			rt.boxes[id] = boxEntry{v, key}
		} else {
			id, rt.boxes = uint32(len(rt.boxes)), append(rt.boxes, boxEntry{v, key})
		}
		if key != nil {
			rt.ids[key] = id
		}
	}
	w.writeSlot(tag, 0, float64(id))
}

// Forget は、JSから消えた箱や関数のGoの値を手放す。
func (rt *Runtime) Forget(id uint32) {
	if k := rt.boxes[id].key; k != nil {
		delete(rt.ids, k)
	}
	rt.boxes[id] = boxEntry{}
	rt.unused = append(rt.unused, id)
}

// Boxes は、JSに見せているGoの値の数。
func (rt *Runtime) Boxes() int { return len(rt.boxes) - len(rt.unused) }

// writeArg は、JSの関数の引数を渡す。JSから受け取った値は、そのまま返す。
func (w *writer) writeArg(v any) {
	switch v := v.(type) {
	case boxed:
		w.writeBox(v.v)
	case *Object:
		if v.v < 0 {
			panic("react: イベントはハンドラの中でだけ使える")
		}
		w.writeSlot(tagHeld, 0, float64(v.v))
	case *NodeRef:
		w.writeBox(v)
	case Deps:
		if v == nil {
			w.writeSlot(tagUndefined, 0, 0)
			return
		}
		w.writeArray(len(v))
		for _, x := range v {
			w.writeBox(x)
		}
	case callArgs:
		w.writeArray(len(v))
		for _, x := range v {
			w.writeProp("引数", x)
		}
	default:
		w.writeNode(v)
	}
}

// writeNode は、描画できる値を渡す。
func (w *writer) writeNode(v any) {
	switch v := v.(type) {
	case nil:
		w.writeSlot(tagNull, 0, 0)
	case string:
		w.writeString(v)
	case int:
		w.writeNumber(float64(v))
	case bool:
		w.writeBool(v)
	case *Element:
		if v == nil {
			w.writeSlot(tagNull, 0, 0)
			return
		}
		w.writeSlot(tagElement, 0, 0)
		if v.key == nil {
			w.writeSlot(tagUndefined, 0, 0)
		} else {
			w.writeNode(v.key)
		}
		v.write(w)
	case []Node:
		w.writeArray(len(v))
		for _, x := range v {
			w.writeNode(x)
		}
	case undef:
		w.writeSlot(tagUndefined, 0, 0)
	case jsFunc:
		w.writeFunc(v)
	case box:
		w.writeBox(v.v)
	default:
		if !w.writeBasic(v) {
			panic(fmt.Sprintf("react: %T は描画できない", v))
		}
	}
}

// writeBasic は、名前付きの型も含めて、数、文字列、スライスを渡す。
func (w *writer) writeBasic(v any) bool {
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.String:
		w.writeString(r.String())
	case reflect.Bool:
		w.writeBool(r.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		w.writeNumber(float64(r.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		w.writeNumber(float64(r.Uint()))
	case reflect.Float32, reflect.Float64:
		w.writeNumber(r.Float())
	case reflect.Slice, reflect.Array:
		w.writeArray(r.Len())
		for i := range r.Len() {
			w.writeNode(r.Index(i).Interface())
		}
	default:
		return false
	}
	return true
}

// writeProp は、HTML要素のpropの値を渡す。
func (w *writer) writeProp(name string, v any) {
	switch v := v.(type) {
	case func():
		w.writeFunc(func([]any) any { v(); return nil })
	case func(*Event):
		w.writeFunc(func(a []any) any {
			o := a[0].(*Object)
			defer o.free()
			v(&Event{o})
			return nil
		})
	case *NodeRef, *Object:
		w.writeArg(v)
	case P:
		w.writeProps(v, nil)
	case nil, string, int, bool, *Element, []Node:
		w.writeNode(v)
	default:
		if !w.writeBasic(v) {
			panic(fmt.Sprintf("react: %s に %T は渡せない", name, v))
		}
	}
}

// writeProps は、キーの順に渡す。mapの順番は毎回変わるため。childrenがあれば最後に足す。
func (w *writer) writeProps(p P, c []Node) {
	keys := make([]string, 0, len(p))
	for k := range p {
		if k != "key" {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	n := len(keys)
	if len(c) > 0 {
		n++
	}
	w.writeObject(n)
	for _, k := range keys {
		w.writeString(k)
		w.writeProp(k, p[k])
	}
	if len(c) > 0 {
		w.writeChildren(c)
	}
}

func (w *writer) writeChildren(c []Node) {
	w.writeString("children")
	if len(c) == 1 {
		w.writeNode(c[0])
	} else {
		w.writeNode(c)
	}
}

var undefined undef

type (
	jsFunc   func(args []any) any
	box      struct{ v any }
	callArgs []any // メソッドの引数
	funcID   struct {
		t reflect.Type
		p unsafe.Pointer
	}
	sliceID struct {
		t   reflect.Type
		p   unsafe.Pointer
		len int
	}
	pair  struct{ a, b any }
	undef struct{}
	empty struct{ t reflect.Type }
)

// ident は、JSの Object.is にあたる比較をGoの == で行うための値を返す。
// 数や文字列は中身で、ポインタ、スライス、map、関数は指している先で比べる。
// 構造体はフィールドごとに比べるので、JSのオブジェクトと違い、作り直しても中身が同じなら等しい。
func ident(v any) any {
	switch v := v.(type) {
	case nil:
		return empty{}
	case string, int, bool:
		return v
	case renderer:
		return v.ident()
	}
	return identOf(reflect.ValueOf(v))
}

func identOf(r reflect.Value) any {
	t := r.Type()
	switch r.Kind() {
	case reflect.Float32, reflect.Float64:
		if f := r.Float(); f != f { // NaNは自分自身と等しくない
			return empty{t}
		}
	case reflect.Func:
		return funcID{t, closure(r)}
	case reflect.Map:
		return funcID{t, r.UnsafePointer()}
	case reflect.Slice:
		if r.IsNil() {
			return empty{t}
		}
		return sliceID{t, r.UnsafePointer(), r.Len()}
	case reflect.Interface:
		if r.IsNil() {
			return empty{t}
		}
		return identOf(r.Elem())
	case reflect.Struct, reflect.Array:
		if t.Comparable() && !hasInterface(t) {
			if r.CanInterface() {
				return r.Interface()
			}
		}
		if !r.CanAddr() {
			c := reflect.New(t).Elem()
			c.Set(r)
			r = c
		}
		var k any = empty{t}
		n := 0
		if r.Kind() == reflect.Struct {
			n = r.NumField()
		} else {
			n = r.Len()
		}
		for i := range n {
			var f reflect.Value
			if r.Kind() == reflect.Struct {
				f = r.Field(i)
			} else {
				f = r.Index(i)
			}
			if !f.CanInterface() { // 非公開フィールド
				f = reflect.NewAt(f.Type(), f.Addr().UnsafePointer()).Elem()
			}
			k = pair{k, identOf(f)}
		}
		return k
	}
	return r.Interface()
}

func hasInterface(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Interface, reflect.Float32, reflect.Float64: // floatは、NaNかもしれない
		return true
	case reflect.Array:
		return hasInterface(t.Elem())
	case reflect.Struct:
		for i := range t.NumField() {
			if hasInterface(t.Field(i).Type) {
				return true
			}
		}
	}
	return false
}

// closure は、関数の値が指すクロージャの番地。Value.Pointerはコードの番地なので、捕まえた変数の違いが分からない。
func closure(r reflect.Value) unsafe.Pointer {
	v := r.Interface()
	return (*[2]unsafe.Pointer)(unsafe.Pointer(&v))[1]
}
