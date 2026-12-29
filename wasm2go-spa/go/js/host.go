package js

import "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/quickjs"

// Host は、QuickJSの外にあるオブジェクト（ブラウザのDOMなど）の扱いを受け持つ。
// o はHostObjectに渡した値。Valueの引数は見せるだけで、戻り値は渡す。
type Host interface {
	Get(o any, k Key) (v Value, thrown bool)
	// Set の this は、代入の対象。oを原型に持つ別のオブジェクトへの代入でも呼ばれる。
	// handledがfalseなら、thisの普通のプロパティとして置く。ex が Undefined でなければ投げる。
	Set(o any, k Key, v, this Value) (handled bool, ex Value)
	Has(o any, k Key) bool
	Delete(o any, k Key) bool
	Own(o any, k Key) *Property
	// Define は Object.defineProperty。handledがfalseなら、普通のプロパティとして定義する。
	Define(o any, k Key, d Descriptor) (handled, ok bool)
	Keys(o any) []string
	Call(o any, this Value, args []Value, construct bool) (v Value, thrown bool)
	// Gone は、oを見せていたものがJSから消えたことを知らせる。GCの途中なので、JSには触れない。
	Gone(o any)
}

// Key はプロパティの名前。Symbolは、よく知られたもの（Symbol.iteratorなど）だけをSymbolとする。
type Key struct {
	Name   string
	Symbol bool
}

// Property は、オブジェクト自身が持つプロパティ。
type Property struct {
	Value, Get, Set                    Value
	Accessor                           bool
	Configurable, Writable, Enumerable bool
}

// Descriptor は、definePropertyで指定された項目。値は見せるだけ。
type Descriptor struct {
	Value, Get, Set                    Value
	Configurable, Writable, Enumerable bool
	flags                              int32
}

// Has* は、その項目が指定されたか。
func (d Descriptor) HasValue() bool        { return d.flags&(1<<13) != 0 }
func (d Descriptor) HasGet() bool          { return d.flags&(1<<11) != 0 }
func (d Descriptor) HasSet() bool          { return d.flags&(1<<12) != 0 }
func (d Descriptor) HasConfigurable() bool { return d.flags&(1<<8) != 0 }
func (d Descriptor) HasWritable() bool     { return d.flags&(1<<9) != 0 }
func (d Descriptor) HasEnumerable() bool   { return d.flags&(1<<10) != 0 }

type hostState struct {
	h       Host
	obj, fn int32 // クラスの番号
	keys    map[int32]Key
}

const (
	propGetSet   = 1 << 4  // JS_PROP_GETSET
	propNoExotic = 1 << 17 // JS_PROP_NO_EXOTIC
)

// SetHost は、HostObjectを使えるようにする。
func (vm *VM) SetHost(h Host) {
	vm.host = hostState{h: h, keys: map[int32]Key{}}
	m := vm.m
	b2i := func(b bool) int32 {
		if b {
			return 1
		}
		return 0
	}
	// JSClassExoticMethods の順
	table := []any{
		func(_ *quickjs.Module, _, desc int32, o int64, a int32) int32 { // get_own_property
			p := h.Own(vm.hostOf(o), vm.key(a))
			if p == nil {
				return 0
			}
			if desc == 0 {
				vm.Free(p.Value)
				vm.Free(p.Get)
				vm.Free(p.Set)
				return 1
			}
			flags := b2i(p.Configurable) | b2i(p.Writable)<<1 | b2i(p.Enumerable)<<2
			if p.Accessor {
				flags |= propGetSet
			}
			vm.put32(desc, uint32(flags))
			vm.values(desc+8, []Value{p.Value, p.Get, p.Set})
			return 1
		},
		func(_ *quickjs.Module, _, tab, n int32, o int64) int32 { // get_own_property_names
			keys := h.Keys(vm.hostOf(o))
			p := m.JsMalloc(vm.ctx, int32(8*len(keys)+8))
			for i, k := range keys {
				a := m.JSDupAtom(vm.ctx, vm.atom(k))
				vm.put32(p+int32(8*i), 1)
				vm.put32(p+int32(8*i)+4, uint32(a))
			}
			vm.put32(tab, uint32(p))
			vm.put32(n, uint32(len(keys)))
			return 0
		},
		func(_ *quickjs.Module, _ int32, o int64, a int32) int32 {
			return b2i(h.Delete(vm.hostOf(o), vm.key(a)))
		},
		func(_ *quickjs.Module, _ int32, o int64, a int32, v, get, set int64, flags int32) int32 { // define_own_property
			d := Descriptor{Value(v), Value(get), Value(set), flags&1 != 0, flags&2 != 0, flags&4 != 0, flags}
			if handled, ok := h.Define(vm.hostOf(o), vm.key(a), d); handled {
				return b2i(ok)
			}
			return m.JSDefineProperty(vm.ctx, o, a, v, get, set, flags|propNoExotic)
		},
		func(_ *quickjs.Module, _ int32, o int64, a int32) int32 { return b2i(h.Has(vm.hostOf(o), vm.key(a))) },
		func(_ *quickjs.Module, _ int32, o int64, a int32, _ int64) int64 {
			return vm.ret(h.Get(vm.hostOf(o), vm.key(a)))
		},
		func(_ *quickjs.Module, _ int32, o int64, a int32, v, this int64, _ int32) int32 {
			handled, ex := h.Set(vm.hostOf(o), vm.key(a), Value(v), Value(this))
			if ex != Undefined {
				m.JSThrow(vm.ctx, int64(ex))
				return -1
			}
			if handled {
				return 1
			}
			return m.JSDefinePropertyValue(vm.ctx, this, a, int64(vm.Dup(Value(v))), propCWE)
		},
	}
	exotic := m.Malloc(int32(4 * len(table)))
	for i, f := range table {
		vm.put32(exotic+int32(4*i), uint32(m.AddFunc(f)))
	}
	call := m.AddFunc(func(_ *quickjs.Module, _ int32, f, this int64, argc, argv, flags int32) int64 {
		return vm.withArgs(argc, argv, func(a []Value) (Value, bool) { return h.Call(vm.hostOf(f), Value(this), a, flags&1 != 0) })
	})
	vm.host.obj = vm.newClass("Host", 0, exotic)
	vm.host.fn = vm.newClass("HostFunction", call, exotic)
	fp := vm.Get(vm.Global("Function"), "prototype") // callやbindを使えるようにする
	m.JSSetClassProto(vm.ctx, vm.host.fn, int64(fp))
}

func (vm *VM) hostOf(o int64) any { return vm.boxes[vm.opaque(Value(o))].v }

// key は、アトムを名前にする。よく知られていないSymbolは、名前を空にする。
func (vm *VM) key(a int32) Key {
	k, ok := vm.host.keys[a]
	if !ok {
		v := Value(vm.m.JSAtomToValue(vm.ctx, a))
		p := vm.m.JSAtomToCStringLen(vm.ctx, vm.buf, a)
		k.Name = string(vm.mem()[uint32(p):][:vm.get32(vm.buf)])
		vm.m.JSFreeCString(vm.ctx, p)
		if k.Symbol = v.Kind() == KindOther; k.Symbol {
			if len(k.Name) < 7 || k.Name[:7] != "Symbol." {
				k.Name = ""
			}
		}
		vm.Free(v)
		vm.m.JSDupAtom(vm.ctx, a) // 番号が使い回されないように持っておく
		vm.host.keys[a] = k
	}
	return k
}

// HostObject は、外のオブジェクトをJSに見せる。keyは同一性で、JSにある間はBoxedで取り出せる。
// protoは見せるだけ。
func (vm *VM) HostObject(v, key any, proto Value) Value {
	return vm.box(vm.m.JSNewObjectProtoClass(vm.ctx, int64(proto), vm.host.obj), v, key)
}

// HostFunction は、外の関数をJSに見せる。
func (vm *VM) HostFunction(v, key any) Value {
	f := vm.box(vm.m.JSNewObjectClass(vm.ctx, vm.host.fn), v, key)
	vm.m.JSSetConstructorBit(vm.ctx, int64(f), 1)
	return f
}

// Has は、keyの値がJSにあるか。
func (vm *VM) Has(key any) bool { _, ok := vm.ids[key]; return ok }

// Boxed は、keyの値がJSにあれば渡す。
func (vm *VM) Boxed(key any) (Value, bool) {
	id, ok := vm.ids[key]
	if !ok {
		return Undefined, false
	}
	return vm.Dup(vm.boxes[id].js), true
}

// FromHost は、見せた値がHostObjectならその中身を返す。
func (vm *VM) FromHost(v Value) (any, bool) {
	if v.Kind() != KindObject {
		return nil, false
	}
	if c := vm.m.JSGetClassID(int64(v)); c != vm.host.obj && c != vm.host.fn || c == 0 {
		return nil, false
	}
	return vm.hostOf(int64(v)), true
}
