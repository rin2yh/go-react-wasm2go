package react

import (
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"slices"
	"unsafe"
)

// 値の種類。c/bridge.c と揃える。
const (
	tagUndefined = iota
	tagNull
	tagFalse
	tagTrue
	tagInt
	tagFloat
	tagString
	tagArray
	tagObject
	tagBox
	tagFunc
	tagRef
	tagElement
	tagError
)

// boxed は、JSから戻ってきたGoの値。
type boxed struct{ v any }

type reader struct {
	rt *Runtime
	b  []byte
}

func (r *reader) uint() int {
	v, n := binary.Uvarint(r.b)
	r.b = r.b[n:]
	return int(v)
}

func (r *reader) value() any {
	t := r.b[0]
	r.b = r.b[1:]
	switch t {
	case tagFalse, tagTrue:
		return t == tagTrue
	case tagFloat:
		v := math.Float64frombits(binary.LittleEndian.Uint64(r.b))
		r.b = r.b[8:]
		return v
	case tagString:
		n := r.uint()
		s := string(r.b[:n])
		r.b = r.b[n:]
		return s
	case tagArray:
		a := make([]any, r.uint())
		for i := range a {
			a[i] = r.value()
		}
		return a
	case tagBox:
		return boxed{r.rt.handles[r.uint()].v}
	case tagRef:
		return r.rt.object(r.uint())
	}
	return nil
}

type writer struct {
	rt *Runtime
	b  []byte
}

func (w *writer) tag(t byte)    { w.b = append(w.b, t) }
func (w *writer) uint(n int)    { w.b = binary.AppendUvarint(w.b, uint64(n)) }
func (w *writer) text(s string) { w.uint(len(s)); w.b = append(w.b, s...) }
func (w *writer) str(s string)  { w.tag(tagString); w.text(s) }
func (w *writer) array(n int)   { w.tag(tagArray); w.uint(n) }
func (w *writer) object(n int)  { w.tag(tagObject); w.uint(n) }

func (w *writer) bool(v bool) {
	if v {
		w.tag(tagTrue)
	} else {
		w.tag(tagFalse)
	}
}

func (w *writer) int(v int64) {
	if v != int64(int32(v)) {
		w.float(float64(v))
		return
	}
	w.tag(tagInt)
	w.b = binary.AppendUvarint(w.b, uint64(uint32(v<<1)^uint32(v>>31)))
}

func (w *writer) float(v float64) {
	w.tag(tagFloat)
	w.b = binary.LittleEndian.AppendUint64(w.b, math.Float64bits(v))
}

// box は、Goの値を中身の見えない箱として渡す。等しい値は同じ箱になる。
func (w *writer) box(v any) {
	k := ident(v)
	id, ok := w.rt.ids[k]
	if !ok {
		id = w.rt.add(handle{v: v, key: k})
		w.rt.ids[k] = id
	}
	w.rt.hold(id)
	w.tag(tagBox)
	w.uint(id)
}

// fn は、Goの関数をJSの関数として渡す。
func (w *writer) fn(f func(args []any) any) {
	id := w.rt.add(handle{fn: f})
	w.rt.hold(id)
	w.tag(tagFunc)
	w.uint(id)
}

// raw は、JSから受け取った値をそのまま返す。
func (w *writer) raw(v any) {
	switch v := v.(type) {
	case nil:
		w.tag(tagNull)
	case boxed:
		w.box(v.v)
	case *Object:
		if v.id < 0 {
			panic("react: イベントはハンドラの中でだけ使える")
		}
		w.tag(tagRef)
		w.uint(v.id)
	case *NodeRef:
		w.box(v)
	default:
		w.node(v)
	}
}

// node は、描画できる値を渡す。
func (w *writer) node(v any) {
	switch v := v.(type) {
	case nil:
		w.tag(tagNull)
	case string:
		w.str(v)
	case int:
		w.int(int64(v))
	case bool:
		w.bool(v)
	case *Element:
		if v == nil {
			w.tag(tagNull)
		} else {
			v.write(w)
		}
	case []Node:
		w.array(len(v))
		for _, x := range v {
			w.node(x)
		}
	case undef:
		w.tag(tagUndefined)
	case jsFunc:
		w.fn(v)
	case box:
		w.box(v.v)
	default:
		if !w.basic(v) {
			panic(fmt.Sprintf("react: %T は描画できない", v))
		}
	}
}

// basic は、名前付きの型も含めて、数、文字列、スライスを渡す。
func (w *writer) basic(v any) bool {
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.String:
		w.str(r.String())
	case reflect.Bool:
		w.bool(r.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		w.int(r.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		w.float(float64(r.Uint()))
	case reflect.Float32, reflect.Float64:
		w.float(r.Float())
	case reflect.Slice, reflect.Array:
		w.array(r.Len())
		for i := range r.Len() {
			w.node(r.Index(i).Interface())
		}
	default:
		return false
	}
	return true
}

// prop は、HTML要素のpropの値を渡す。
func (w *writer) prop(name string, v any) {
	switch v := v.(type) {
	case func():
		w.fn(func([]any) any { v(); return nil })
	case func(*Event):
		w.fn(func(a []any) any {
			o := a[0].(*Object)
			defer o.free()
			v(&Event{o})
			return nil
		})
	case *NodeRef:
		w.box(v)
	case *Object:
		w.raw(v)
	case P:
		w.props(v, 0)
	case nil, string, int, bool, *Element, []Node:
		w.node(v)
	default:
		if !w.basic(v) {
			panic(fmt.Sprintf("react: %s に %T は渡せない", name, v))
		}
	}
}

// props は、キーの順に渡す。mapの順番は毎回変わるため。
func (w *writer) props(p P, extra int) {
	keys := make([]string, 0, 8)
	for k := range p {
		if k != "key" {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	w.object(len(keys) + extra)
	for _, k := range keys {
		w.text(k)
		w.prop(k, p[k])
	}
}

var undefined undef

type (
	jsFunc func(args []any) any
	box    struct{ v any }
	funcID struct {
		t reflect.Type
		p unsafe.Pointer
	}
	sliceID struct {
		t   reflect.Type
		p   unsafe.Pointer
		len int
	}
	pair  struct{ a, b any }
	nan   struct{}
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
	case float64:
		if v != v {
			return nan{}
		}
		return v
	case renderer:
		return v.ident()
	}
	return identOf(reflect.ValueOf(v))
}

func identOf(r reflect.Value) any {
	t := r.Type()
	switch r.Kind() {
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
	case reflect.Interface, reflect.Float32, reflect.Float64: // NaNは自分自身と等しくない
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
