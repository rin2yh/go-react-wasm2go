// Package js は、Goに変換したQuickJSを、GoからJSエンジンとして使うためのもの。
// QuickJSの公開関数をそのまま呼ぶ。使う関数は build.sh がこのパッケージから拾って公開する。
package js

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"math"
	"time"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/quickjs"
)

// Value はJSの値。数えられている参照で、持ち主がFreeする。
// 引数の説明に「渡す」とあるものは持ち主が移り、「見せる」とあるものは移らない。
type Value uint64

// quickjs.h の JS_TAG_* 。32bitではNaN boxingで、上位32bitに種類が入る。
const (
	tagFirst       = -9
	tagString      = -7
	tagRope        = -6
	tagObject      = -1
	tagInt         = 0
	tagBool        = 1
	tagNull        = 2
	tagUndefined   = 3
	tagException   = 6
	tagShortBigInt = 7
	tagFloat       = 8

	floatAddend = uint64(0x7ff80000-tagFirst+1) << 32
)

const (
	Null      = Value(tagNull << 32)
	Undefined = Value(tagUndefined << 32)
	exception = Value(tagException << 32)
)

func Int(v int32) Value { return Value(uint32(v)) }

func Bool(v bool) Value {
	if v {
		return tagBool<<32 | 1
	}
	return tagBool << 32
}

func Float(v float64) Value {
	b := math.Float64bits(v)
	if v != v {
		b = 0x7ff8000000000000
	}
	return Value(b - floatAddend)
}

type Kind int

const (
	KindOther Kind = iota // Symbolなど
	KindBigInt
	KindUndefined
	KindNull
	KindBool
	KindNumber
	KindString
	KindObject
)

func (v Value) Kind() Kind {
	switch t := int32(v >> 32); {
	case uint32(t-tagFirst) >= tagFloat-tagFirst || t == tagInt:
		return KindNumber
	case t == tagFirst || t == tagShortBigInt:
		return KindBigInt
	case t == tagUndefined:
		return KindUndefined
	case t == tagNull:
		return KindNull
	case t == tagBool:
		return KindBool
	case t == tagString || t == tagRope:
		return KindString
	case t == tagObject:
		return KindObject
	}
	return KindOther
}

// counted は、参照を数える値か。quickjs.hと同じく、種類が負のもの。
func (v Value) counted() bool { t := int32(v >> 32); return t < 0 && t >= tagFirst }

func (v Value) Bool() bool { return uint32(v) != 0 }

// Number は、KindNumberの値を返す。
func (v Value) Number() float64 {
	if v>>32 == tagInt {
		return float64(int32(v))
	}
	return math.Float64frombits(uint64(v) + floatAddend)
}

// Func はJSから呼べるGoの関数。引数は見せるだけで、argsは戻るまで有効。戻り値は渡す。
// thrown が true なら、戻り値を例外として投げる。panicで抜けてはいけない（wasmのスタックが戻らない）。
type Func func(args []Value) (ret Value, thrown bool)

// VM は1つのJSの環境。並行に使えない。
type VM struct {
	m       *quickjs.Module
	rt, ctx int32
	buf     int32 // 読み書きにその場で使う領域
	bufCap  int
	atoms   map[string]int32
	names   map[Value]string // Nameの結果
	stack   []Value          // 呼び出し中のFuncの引数

	class  int32
	final  int32 // finalizeの番号
	goFunc int32
	host   hostState
	boxes  []box // 箱の番号 → Goの値
	unused []int32
	ids    map[any]int32 // key → 箱の番号

	start, deadline time.Time
}

type box struct {
	v, key any
	js     Value // 箱そのもの。参照は数えない
}

const (
	maxStack = 1 << 20 // build.sh の stack-size より小さくする
	propCWE  = 7       // JS_PROP_C_W_E
	bytecode = 1       // JS_READ_OBJ_BYTECODE
)

func New() (*VM, error) {
	vm := &VM{atoms: map[string]int32{}, names: map[Value]string{}, boxes: make([]box, 1), ids: map[any]int32{}, start: time.Now()}
	m := quickjs.NewWithWASI(wasi{vm})
	vm.m = m
	m.Initialize()
	vm.scratch(256)
	if vm.rt = m.JSNewRuntime(); vm.rt == 0 {
		return nil, errors.New("js: QuickJSを初期化できない")
	}
	m.JSSetMaxStackSize(vm.rt, maxStack)
	m.JSSetInterruptHandler(vm.rt, m.AddFunc(vm.interrupt), 0)
	if vm.ctx = m.JSNewContext(vm.rt); vm.ctx == 0 {
		return nil, errors.New("js: QuickJSを初期化できない")
	}
	vm.final = m.AddFunc(vm.finalize)
	vm.class = vm.newClass("Go", 0, 0)
	vm.goFunc = m.AddFunc(vm.call)
	return vm, nil
}

// newClass は、箱と同じく番号を1つ持つオブジェクトの種類を作る。
func (vm *VM) newClass(name string, call, exotic int32) int32 {
	// JSClassDef{class_name, finalizer, gc_mark, call, exotic}
	def, s := vm.m.Malloc(20), vm.cstring(name)
	for i, v := range []int32{s, vm.final, 0, call, exotic} {
		vm.put32(def+int32(4*i), uint32(v))
	}
	vm.put32(vm.buf, 0)
	id := vm.m.JSNewClassID(vm.rt, vm.buf)
	vm.m.JSNewClass(vm.rt, id, def)
	vm.m.Free(def)
	vm.m.Free(s)
	return id
}

func (vm *VM) opaque(v Value) int32 {
	return vm.m.JSGetOpaque(int64(v), vm.m.JSGetClassID(int64(v)))
}

func (vm *VM) mem() []byte             { return vm.m.Memory() }
func (vm *VM) put32(p int32, v uint32) { binary.LittleEndian.PutUint32(vm.mem()[uint32(p):], v) }
func (vm *VM) get32(p int32) uint32    { return binary.LittleEndian.Uint32(vm.mem()[uint32(p):]) }
func (vm *VM) cstring(s string) int32  { p := vm.m.Malloc(int32(len(s) + 1)); vm.copy(p, s); return p }
func (vm *VM) copy(p int32, s string)  { b := vm.mem()[uint32(p):]; b[copy(b, s)] = 0 }

// scratch は、次に使うまでの間だけ有効な領域を返す。
func (vm *VM) scratch(n int) int32 {
	if n > vm.bufCap {
		vm.m.Free(vm.buf)
		vm.bufCap = n * 2
		vm.buf = vm.m.Malloc(int32(vm.bufCap))
	}
	return vm.buf
}

func (vm *VM) values(p int32, v []Value) {
	b := vm.mem()[uint32(p):]
	for i, x := range v {
		binary.LittleEndian.PutUint64(b[8*i:], uint64(x))
	}
}

func (vm *VM) value(p int32) Value { return Value(binary.LittleEndian.Uint64(vm.mem()[uint32(p):])) }

func (vm *VM) Dup(v Value) Value {
	if !v.counted() {
		return v
	}
	return Value(vm.m.JSDupValue(vm.ctx, int64(v)))
}

func (vm *VM) Free(v Value) {
	if v.counted() {
		vm.m.JSFreeValue(vm.ctx, int64(v))
	}
}

func (vm *VM) String(s string) Value {
	p := vm.scratch(len(s) + 1)
	vm.copy(p, s)
	return Value(vm.m.JSNewStringLen(vm.ctx, p, int32(len(s))))
}

// Text は、見せた値を文字列にする。変換が例外になる値では空文字列を返す。
func (vm *VM) Text(v Value) string {
	p := vm.m.JSToCStringLen2(vm.ctx, vm.buf, int64(v), 0)
	if p == 0 {
		vm.Free(vm.exception())
		return ""
	}
	n := vm.get32(vm.buf)
	s := string(vm.mem()[uint32(p):][:n])
	vm.m.JSFreeCString(vm.ctx, p)
	return s
}

// maxNames は、Nameが覚えておく数。
const maxNames = 1024

// Name はTextと同じだが、結果を覚えておく。タグ名のように、JSのコードに直接書かれた文字列に使う。
func (vm *VM) Name(v Value) string {
	s, ok := vm.names[v]
	if !ok {
		s = vm.Text(v)
		if len(vm.names) < maxNames {
			vm.names[vm.Dup(v)] = s // 参照を持っている間、同じ番地が別の文字列になることはない
		}
	}
	return s
}

func (vm *VM) atom(s string) int32 {
	a, ok := vm.atoms[s]
	if !ok {
		p := vm.scratch(len(s) + 1)
		vm.copy(p, s)
		a = vm.m.JSNewAtomLen(vm.ctx, p, int32(len(s)))
		vm.atoms[s] = a
	}
	return a
}

// Array は、渡した値の配列を作る。
func (vm *VM) Array(v []Value) Value {
	p := vm.scratch(8 * len(v))
	vm.values(p, v)
	return Value(vm.m.JSNewArrayFrom(vm.ctx, int32(len(v)), p))
}

// Object は、渡した値をプロパティに持つオブジェクトを作る。
func (vm *VM) Object(keys []string, v []Value) Value {
	for _, k := range keys {
		vm.atom(k) // scratchを使うので先に済ませる
	}
	p := vm.scratch(12*len(v) + 8)
	vm.values(p, v)
	k := p + int32(8*len(v))
	for i, s := range keys {
		vm.put32(k+int32(4*i), uint32(vm.atoms[s]))
	}
	return Value(vm.m.JSNewObjectFrom(vm.ctx, int32(len(v)), k, p))
}

// Error は、渡した値を props に持つErrorを作る。
func (vm *VM) Error(message string, keys []string, v []Value) Value {
	e := vm.m.JSNewError(vm.ctx)
	vm.m.JSDefinePropertyValue(vm.ctx, e, vm.atom("message"), int64(vm.String(message)), propCWE)
	for i, k := range keys {
		vm.m.JSDefinePropertyValue(vm.ctx, e, vm.atom(k), int64(v[i]), propCWE)
	}
	return Value(e)
}

func (vm *VM) IsArray(v Value) bool { return vm.m.JSIsArray(int64(v)) != 0 }

// Items は、見せた配列の要素を渡す。
func (vm *VM) Items(v Value) []Value {
	vm.m.JSGetLength(vm.ctx, int64(v), vm.buf)
	a := make([]Value, vm.get32(vm.buf))
	for i := range a {
		a[i] = Value(vm.m.JSGetPropertyInt64(vm.ctx, int64(v), int64(i)))
	}
	return a
}

func (vm *VM) exception() Value { return Value(vm.m.JSGetException(vm.ctx)) }

// result は、例外なら投げられた値を取り出す。
func (vm *VM) result(v int64) (Value, bool) {
	if Value(v) == exception {
		return vm.exception(), true
	}
	return Value(v), false
}

// Call は f を呼ぶ。f は見せるだけで、引数は渡す。
func (vm *VM) Call(f Value, args ...Value) (ret Value, thrown bool) {
	return vm.CallThis(f, Undefined, args...)
}

// CallThis は、thisを見せてfを呼ぶ。
func (vm *VM) CallThis(f, this Value, args ...Value) (ret Value, thrown bool) {
	p := vm.m.Malloc(int32(8*len(args) + 8)) // 呼んでいる間に別の呼び出しが入るのでscratchは使えない
	vm.values(p, args)
	r := vm.m.JSCall(vm.ctx, int64(f), int64(this), int32(len(args)), p)
	vm.m.Free(p)
	for _, a := range args {
		vm.Free(a)
	}
	return vm.result(r)
}

// Get は、見せた値のプロパティを渡す。取り出しに失敗したらUndefinedを返す。
func (vm *VM) Get(o Value, name string) Value {
	v, thrown := vm.result(vm.m.JSGetProperty(vm.ctx, int64(o), vm.atom(name)))
	if thrown {
		vm.Free(v)
		return Undefined
	}
	return v
}

// Put は、見せた o の普通のプロパティに、見せた v を置く。
func (vm *VM) Put(o Value, name string, v Value) {
	vm.m.JSDefinePropertyValue(vm.ctx, int64(o), vm.atom(name), int64(vm.Dup(v)), propCWE)
}

// Global はグローバル変数の値を渡す。
func (vm *VM) Global(name string) Value {
	g := vm.m.JSGetGlobalObject(vm.ctx)
	v := vm.Get(Value(g), name)
	vm.Free(Value(g))
	return v
}

func (vm *VM) IsFunction(v Value) bool { return vm.m.JSIsFunction(vm.ctx, int64(v)) != 0 }

func (vm *VM) IsError(v Value) bool { return vm.m.JSIsError(int64(v)) != 0 }

// GlobalObject はグローバルオブジェクトを見せる。
func (vm *VM) GlobalObject() Value {
	g := Value(vm.m.JSGetGlobalObject(vm.ctx))
	vm.Free(g) // vmが持っている
	return g
}

// SetPrototype は、見せた o の原型を、見せた p にする。
func (vm *VM) SetPrototype(o, p Value) { vm.m.JSSetPrototype(vm.ctx, int64(o), int64(p)) }

// Prototype は、見せた o の原型を渡す。
func (vm *VM) Prototype(o Value) Value { return Value(vm.m.JSGetPrototype(vm.ctx, int64(o))) }

// Delete は、見せた o のプロパティを消す。
func (vm *VM) Delete(o Value, name string) {
	vm.m.JSDeleteProperty(vm.ctx, int64(o), vm.atom(name), 0)
}

// SetGlobal は、渡した値をグローバル変数に入れる。
func (vm *VM) SetGlobal(name string, v Value) {
	g := vm.m.JSGetGlobalObject(vm.ctx)
	vm.m.JSSetProperty(vm.ctx, g, vm.atom(name), int64(v))
	vm.Free(Value(g))
}

// Run は、qjscが出力したバイトコードを実行する。
func (vm *VM) Run(code []byte) (ret Value, thrown bool) {
	p := vm.m.Malloc(int32(len(code)))
	copy(vm.mem()[uint32(p):], code)
	f := vm.m.JSReadObject(vm.ctx, p, int32(len(code)), bytecode)
	vm.m.Free(p)
	if Value(f) != exception {
		f = vm.m.JSEvalFunction(vm.ctx, f)
	}
	return vm.result(f)
}

// Jobs は溜まっているmicrotaskを流し切る。例外が起きたら、投げられた値を返す。
func (vm *VM) Jobs() (thrown Value, ok bool) {
	for {
		switch n := vm.m.JSExecutePendingJob(vm.rt, vm.buf); {
		case n == 0:
			return Undefined, true
		case n < 0:
			return vm.exception(), false
		}
	}
}

// GC は、循環しているものを回収する。普段はメモリの量に応じて自動で動く。
func (vm *VM) GC() { vm.m.JSRunGC(vm.rt) }

// Limit は、いまから d を過ぎたJSの実行を例外で止める。0以下なら無制限に戻す。
func (vm *VM) Limit(d time.Duration) {
	vm.deadline = time.Time{}
	if d > 0 {
		vm.deadline = time.Now().Add(d)
	}
}

func (vm *VM) interrupt(_ *quickjs.Module, _, _ int32) int32 {
	if !vm.deadline.IsZero() && time.Now().After(vm.deadline) {
		return 1
	}
	return 0
}

// Box は、Goの値をJSからは中身の見えない箱に入れて渡す。
// key がnilでなければ、同じkeyの箱がJSにある間はそれを使う。
func (vm *VM) Box(v, key any) Value {
	if key != nil {
		if id, ok := vm.ids[key]; ok {
			return vm.Dup(vm.boxes[id].js)
		}
	}
	return vm.box(vm.m.JSNewObjectClass(vm.ctx, vm.class), v, key)
}

// box は、oに番号を付けてvを結びつける。
func (vm *VM) box(o int64, v, key any) Value {
	var id int32
	if n := len(vm.unused); n > 0 {
		id, vm.unused = vm.unused[n-1], vm.unused[:n-1]
	} else {
		id = int32(len(vm.boxes))
		vm.boxes = append(vm.boxes, box{})
	}
	vm.m.JSSetOpaque(o, id)
	vm.boxes[id] = box{v, key, Value(o)}
	if key != nil {
		vm.ids[key] = id
	}
	return Value(o)
}

// Unbox は、見せた値が箱なら中身を返す。
func (vm *VM) Unbox(v Value) (any, bool) {
	if v.Kind() != KindObject || vm.m.JSGetClassID(int64(v)) != vm.class {
		return nil, false
	}
	return vm.boxes[vm.m.JSGetOpaque(int64(v), vm.class)].v, true
}

// Boxes は、JSにある箱の数。
func (vm *VM) Boxes() int { return len(vm.boxes) - 1 - len(vm.unused) }

// finalize は、箱がJSから消えたときに呼ばれる。
func (vm *VM) finalize(_ *quickjs.Module, _ int32, v int64) {
	id := vm.opaque(Value(v))
	if k := vm.boxes[id].key; k != nil {
		delete(vm.ids, k)
	}
	o := vm.boxes[id].v
	vm.boxes[id] = box{}
	vm.unused = append(vm.unused, id)
	if vm.host.h != nil {
		vm.host.h.Gone(o)
	}
}

// Func は、Goの関数をJSの関数にして渡す。JSから消えるとGoからも手放される。
func (vm *VM) Func(f Func) Value {
	b := vm.Box(f, nil)
	vm.values(vm.buf, []Value{b})
	v := vm.m.JSNewCFunctionData(vm.ctx, vm.goFunc, 0, 0, 1, vm.buf)
	vm.Free(b)
	return Value(v)
}

func (vm *VM) call(_ *quickjs.Module, _ int32, _ int64, argc, argv, _, data int32) int64 {
	f := vm.boxes[vm.m.JSGetOpaque(int64(vm.value(data)), vm.class)].v.(Func)
	return vm.withArgs(argc, argv, f)
}

func (vm *VM) withArgs(argc, argv int32, f Func) int64 {
	n := len(vm.stack)
	for i := range argc {
		vm.stack = append(vm.stack, vm.value(argv+8*i))
	}
	v, thrown := f(vm.stack[n:len(vm.stack):len(vm.stack)])
	vm.stack = vm.stack[:n]
	return vm.ret(v, thrown)
}

func (vm *VM) ret(v Value, thrown bool) int64 {
	if thrown {
		return vm.m.JSThrow(vm.ctx, int64(v))
	}
	return int64(v)
}

// wasi はQuickJSが必要とする分だけのWASI実装。
type wasi struct{ vm *VM }

const (
	ok    = 0
	ebadf = 8
)

func (w wasi) Clock_time_get(_ *quickjs.Module, id int32, _ int64, p int32) int32 {
	t := time.Now().UnixNano()
	if id != 0 {
		t = int64(time.Since(w.vm.start))
	}
	binary.LittleEndian.PutUint64(w.vm.mem()[uint32(p):], uint64(t))
	return ok
}

func (w wasi) Random_get(_ *quickjs.Module, p, n int32) int32 {
	rand.Read(w.vm.mem()[uint32(p):][:uint32(n)])
	return ok
}

func (wasi) Fd_close(_ *quickjs.Module, _ int32) int32                     { return ebadf }
func (wasi) Fd_fdstat_get(_ *quickjs.Module, _, _ int32) int32             { return ebadf }
func (wasi) Fd_seek(_ *quickjs.Module, _ int32, _ int64, _, _ int32) int32 { return ebadf }
func (wasi) Fd_write(_ *quickjs.Module, _, _, _, _ int32) int32            { return ebadf }
