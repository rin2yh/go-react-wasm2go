package react

import (
	"fmt"
	"reflect"
	"slices"
	"unsafe"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/js"
)

// boxed は、JSから戻ってきたGoの値。
type boxed struct{ v any }

// peek は、見せられたJSの値をGoの値にする。
func (rt *Runtime) peek(v js.Value) any {
	switch v.Kind() {
	case js.KindBool:
		return v.Bool()
	case js.KindNumber:
		return v.Number()
	case js.KindString:
		return rt.vm.Text(v)
	case js.KindObject:
		if x, ok := rt.vm.Unbox(v); ok {
			return boxed{x}
		}
		if rt.vm.IsArray(v) {
			a := rt.vm.Items(v)
			r := make([]any, len(a))
			for i, x := range a {
				r[i] = rt.take(x)
			}
			return r
		}
		return rt.object(rt.vm.Dup(v))
	case js.KindOther: // SymbolやBigInt
		return rt.object(rt.vm.Dup(v))
	}
	return nil
}

// take は、渡されたJSの値をGoの値にする。
func (rt *Runtime) take(v js.Value) any {
	r := rt.peek(v)
	rt.vm.Free(v)
	return r
}

// 以下は、Goの値をJSの値にする。

func (rt *Runtime) int(v int64) js.Value {
	if v != int64(int32(v)) {
		return js.Float(float64(v))
	}
	return js.Int(int32(v))
}

// box は、Goの値を中身の見えない箱として渡す。等しい値は同じ箱になる。
func (rt *Runtime) box(v any) js.Value { return rt.vm.Box(v, ident(v)) }

// fn は、Goの関数をJSの関数として渡す。
func (rt *Runtime) fn(f func(args []any) any) js.Value {
	return rt.vm.Func(func(args []js.Value) (js.Value, bool) {
		return rt.enter(func() any {
			a := make([]any, len(args))
			for i, x := range args {
				a[i] = rt.peek(x)
			}
			return f(a)
		})
	})
}

// raw は、JSから受け取った値をそのまま返す。
func (rt *Runtime) raw(v any) js.Value {
	switch v := v.(type) {
	case boxed:
		return rt.box(v.v)
	case *Object:
		if v.v == js.Undefined {
			panic("react: イベントはハンドラの中でだけ使える")
		}
		return rt.vm.Dup(v.v)
	case *NodeRef:
		return rt.box(v)
	}
	return rt.node(v)
}

func (rt *Runtime) list(n int, at func(int) any) js.Value {
	a := make([]js.Value, n)
	for i := range a {
		a[i] = rt.node(at(i))
	}
	return rt.vm.Array(a)
}

// node は、描画できる値を渡す。
func (rt *Runtime) node(v any) js.Value {
	switch v := v.(type) {
	case nil:
		return js.Null
	case string:
		return rt.vm.String(v)
	case int:
		return rt.int(int64(v))
	case bool:
		return js.Bool(v)
	case *Element:
		if v == nil {
			return js.Null
		}
		return v.build(rt)
	case []Node:
		return rt.list(len(v), func(i int) any { return v[i] })
	case undef:
		return js.Undefined
	case jsFunc:
		return rt.fn(v)
	case box:
		return rt.box(v.v)
	}
	r, ok := rt.basic(v)
	if !ok {
		panic(fmt.Sprintf("react: %T は描画できない", v))
	}
	return r
}

// basic は、名前付きの型も含めて、数、文字列、スライスを渡す。
func (rt *Runtime) basic(v any) (js.Value, bool) {
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.String:
		return rt.vm.String(r.String()), true
	case reflect.Bool:
		return js.Bool(r.Bool()), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rt.int(r.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return js.Float(float64(r.Uint())), true
	case reflect.Float32, reflect.Float64:
		return js.Float(r.Float()), true
	case reflect.Slice, reflect.Array:
		return rt.list(r.Len(), func(i int) any { return r.Index(i).Interface() }), true
	}
	return js.Undefined, false
}

// prop は、HTML要素のpropの値を渡す。
func (rt *Runtime) prop(name string, v any) js.Value {
	switch v := v.(type) {
	case func():
		return rt.fn(func([]any) any { v(); return nil })
	case func(*Event):
		return rt.fn(func(a []any) any {
			o := a[0].(*Object)
			defer o.free()
			v(&Event{o})
			return nil
		})
	case *NodeRef, *Object:
		return rt.raw(v)
	case P:
		return rt.props(v, nil)
	case nil, string, int, bool, *Element, []Node:
		return rt.node(v)
	}
	r, ok := rt.basic(v)
	if !ok {
		panic(fmt.Sprintf("react: %s に %T は渡せない", name, v))
	}
	return r
}

// props は、キーの順に渡す。mapの順番は毎回変わるため。childrenがあれば最後に足す。
func (rt *Runtime) props(p P, c []Node) js.Value {
	keys := make([]string, 0, len(p)+1)
	for k := range p {
		if k != "key" {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	v := make([]js.Value, 0, len(p)+1)
	for _, k := range keys {
		v = append(v, rt.prop(k, p[k]))
	}
	if len(c) > 0 {
		keys, v = append(keys, "children"), append(v, rt.children(c))
	}
	return rt.vm.Object(keys, v)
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
