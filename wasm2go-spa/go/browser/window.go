//go:build js && wasm

// Package browser は、Goに変換したQuickJSとReactを、ブラウザの本物のwindowとDOMの上で動かす。
package browser

import (
	"strings"
	sys "syscall/js"
	"unsafe"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/js"
)

var (
	window  = sys.Global()
	reflect = window.Get("Reflect")
	object  = window.Get("Object")
	symbol  = window.Get("Symbol")
	array   = window.Get("Array")
	none    = sys.Undefined()
)

// realm は、QuickJSの中の値とブラウザの値を行き来させる。
//
// ブラウザのオブジェクトは、QuickJSからは読み書きがそのまま本物に届くオブジェクトに見える。
// 名前が _ で始まるプロパティだけはQuickJSの中に置く。Reactが要素に付ける目印がこれにあたり、
// QuickJSのオブジェクトを指すので、中に置けばQuickJSのGCで回収できる。例外はlocalにある。
//
// QuickJSの関数は、ブラウザからは普通の関数に見える。そのほかのオブジェクトは写しを渡す。
type realm struct {
	vm       *js.VM
	global   js.Value
	depth    int                 // ブラウザ→QuickJSの呼び出しの深さ
	enter    func(f func())      // QuickJSを動かす前後の処理
	uncaught func(js.Value) bool // 捕まらなかった例外。falseならreportErrorに送る

	protos   map[ref]*proto
	base     ref             // Object.prototype
	replaced map[string]bool // QuickJSが差し替えたことのあるメソッド。覚えずに毎回取り出す

	// QuickJSの値からブラウザに渡したもの
	sent      map[int]sent
	byValue   map[js.Value]int // 関数とError。同じものには同じものを渡す
	seq       int
	targets   map[ref]*target // リスナーを付けた要素
	owner     map[int]*target // sentの番号 → そのリスナーを付けた要素
	nextSweep int
	add       sys.Value              // addEventListener
	copying   map[js.Value]sys.Value // 作っている途中の写し。循環していても終わるように覚えておく
	tags      sys.Value              // WeakMap: ブラウザに渡したもの → sentの番号
	objects   bool                   // 関数以外を渡したことがあるか
	gone      sys.Value              // FinalizationRegistry

	keys    js.Value // Object.getOwnPropertyNames。ReactはenumerableでないgetterでpassiveListenerへの対応を調べる
	plain   js.Value // Object.prototype
	fnProto js.Value // Function.prototype
}

type sent struct {
	v      js.Value
	f      sys.Func
	weak   sys.Value
	shared bool // リスナーとして1か所で使うほかにも、使われている
}

// ref はsys.Valueの同一性。Goがそのオブジェクトを持っている間だけ有効。
type ref uint64

func refOf(v sys.Value) ref { return *(*ref)(unsafe.Pointer(&v)) }

// hostValue は、QuickJSに見せているブラウザのオブジェクト。
type hostValue struct {
	sys.Value
	function bool
	target   *target // リスナーを付けた要素なら、その情報
	proto    *proto
}

// proto は、同じ種類のオブジェクトに共通のメソッド。何度も取り出さないように覚えておく。
type proto struct {
	v       sys.Value // refが使い回されないように持っておく
	js      js.Value  // vをQuickJSに見せたもの。0ならまだない
	methods map[string]js.Value
	window  bool // iframeなど、ほかのwindowのもの
}

func newRealm(vm *js.VM) *realm {
	r := &realm{vm: vm, enter: func(f func()) { f() }, protos: map[ref]*proto{}, replaced: map[string]bool{}, targets: map[ref]*target{}, owner: map[int]*target{}, nextSweep: minSweep, sent: map[int]sent{}, byValue: map[js.Value]int{}, copying: map[js.Value]sys.Value{}}
	r.add = window.Get("EventTarget").Get("prototype").Get("addEventListener")
	r.base = refOf(object.Get("prototype"))
	r.tags = window.Get("WeakMap").New()
	r.gone = window.Get("FinalizationRegistry").New(sys.FuncOf(func(_ sys.Value, a []sys.Value) any {
		r.forget(a[0].Int())
		return nil
	}))
	r.global = vm.GlobalObject()
	o := vm.Global("Object")
	r.keys, r.plain = vm.Get(o, "getOwnPropertyNames"), vm.Get(o, "prototype")
	r.fnProto = vm.Get(vm.Global("Function"), "prototype")
	vm.SetHost(r)
	// 見つからない変数は本物のwindowから探す。documentもsetTimeoutもFormDataも、これで使える。
	w := vm.HostObject(&hostValue{Value: window}, refOf(window), r.plain)
	vm.SetPrototype(r.global, w)
	vm.Free(w)
	vm.SetGlobal("window", vm.Dup(r.global))
	vm.SetGlobal("self", vm.Dup(r.global))
	vm.Delete(r.global, "performance") // event.timeStampと基準を揃えるため、本物を使う
	return r
}

func (r *realm) forget(id int) {
	s, ok := r.sent[id]
	if !ok {
		return
	}
	delete(r.sent, id)
	if r.byValue[s.v] == id {
		delete(r.byValue, s.v)
	}
	if t := r.owner[id]; t == nil {
		r.vm.Free(s.v)
	} else {
		if !t.weak {
			r.vm.Free(s.v)
		}
		r.disown(id, t)
	}
	s.f.Release()
}

// in は、ブラウザの値をQuickJSの値にして渡す。
func (r *realm) in(v sys.Value) js.Value {
	function := false
	switch v.Type() {
	case sys.TypeUndefined:
		return js.Undefined
	case sys.TypeNull:
		return js.Null
	case sys.TypeBoolean:
		return js.Bool(v.Bool())
	case sys.TypeNumber:
		return js.Float(v.Float())
	case sys.TypeString:
		return r.vm.String(v.String())
	case sys.TypeSymbol:
		return js.Undefined
	case sys.TypeFunction:
		function = true
	}
	k := refOf(v)
	if k == refOf(window) {
		return r.vm.Dup(r.global)
	}
	if function || r.objects {
		if id := r.tags.Call("get", v); id.Type() == sys.TypeNumber {
			return r.vm.Dup(r.sent[id.Int()].v)
		}
	}
	if o, ok := r.vm.Boxed(k); ok {
		return o
	}
	if !function && v.InstanceOf(array) { // JSON.stringifyなどが配列として扱えるように、写しを渡す
		a := make([]js.Value, v.Length())
		for i := range a {
			a[i] = r.in(v.Index(i))
		}
		return r.vm.Array(a)
	}
	if k == r.base {
		return r.vm.Dup(r.plain)
	}
	if function {
		return r.vm.HostFunction(&hostValue{Value: v, function: true}, k)
	}
	h := &hostValue{Value: v}
	p := r.protoOf(h)
	if p.js == 0 { // 原型の連鎖もたどれるようにする
		p.js = r.in(p.v)
	}
	return r.vm.HostObject(h, k, p.js)
}

// out は、見せられたQuickJSの値をブラウザの値にする。
func (r *realm) out(v js.Value) any {
	switch v.Kind() {
	case js.KindNull:
		return nil
	case js.KindBool:
		return v.Bool()
	case js.KindNumber:
		return v.Number()
	case js.KindString:
		return r.vm.Text(v)
	case js.KindBigInt:
		return window.Call("BigInt", r.vm.Text(v))
	case js.KindObject:
		return r.outObject(v)
	}
	return none
}

func (r *realm) outObject(v js.Value) sys.Value {
	if h, ok := r.vm.FromHost(v); ok {
		return h.(*hostValue).Value
	}
	if v == r.global {
		return window
	}
	if id, ok := r.byValue[v]; ok {
		if w := r.sent[id].weak.Call("deref"); !w.IsUndefined() {
			return w
		}
		r.forget(id)
	}
	if w, ok := r.copying[v]; ok {
		return w
	}
	switch {
	case r.vm.IsFunction(v):
		f := sys.FuncOf(func(this sys.Value, a []sys.Value) any { return r.called(v, this, a) })
		w := f.Value
		f.Value = none // Goが持つと回収されない。Releaseは番号だけで動く
		r.send(v, w, f)
		return w
	case r.vm.IsError(v):
		c := window.Get(r.text(v, "name"))
		if c.Type() != sys.TypeFunction {
			c = window.Get("Error")
		}
		w := c.New(r.text(v, "message"))
		if s := r.text(v, "stack"); s != "" {
			w.Set("stack", r.vm.Text(v)+"\n"+s)
		}
		r.objects = true
		r.send(v, w, sys.Func{})
		return w
	case r.vm.IsArray(v):
		w := array.New()
		r.copying[v] = w
		defer delete(r.copying, v)
		for i, x := range r.vm.Items(v) {
			w.SetIndex(i, r.out(x))
			r.vm.Free(x)
		}
		r.copied(v, w)
		return w
	}
	w := object.New()
	r.copying[v] = w
	defer delete(r.copying, v)
	keys, thrown := r.vm.Call(r.keys, r.vm.Dup(v))
	if !thrown {
		for _, k := range r.vm.Items(keys) {
			name := r.vm.Text(k)
			x := r.vm.Get(v, name)
			w.Set(name, r.out(x))
			r.vm.Free(x)
			r.vm.Free(k)
		}
	}
	r.vm.Free(keys)
	r.copied(v, w)
	p := r.vm.Prototype(v)
	defer r.vm.Free(p)
	if p != r.plain && p.Kind() == js.KindObject { // クラスのtoStringは、ブラウザが文字列にするときに使う。thenがあれば、Promiseとして待てる
		for _, name := range []string{"toString", "then"} {
			f := r.vm.Get(v, name)
			if r.vm.IsFunction(f) {
				w.Set(name, r.out(f))
			}
			r.vm.Free(f)
		}
	}
	return w
}

func (r *realm) text(v js.Value, name string) string {
	x := r.vm.Get(v, name)
	defer r.vm.Free(x)
	if x.Kind() != js.KindString {
		return ""
	}
	return r.vm.Text(x)
}

// copied は、写しがQuickJSに戻ってきたときに元のオブジェクトになるようにする。
func (r *realm) copied(v js.Value, w sys.Value) {
	r.objects = true
	r.seq++
	r.sent[r.seq] = sent{v: r.vm.Dup(v)}
	r.tags.Call("set", w, r.seq)
	r.gone.Call("register", w, r.seq)
}

func (r *realm) send(v js.Value, w sys.Value, f sys.Func) {
	r.seq++
	r.sent[r.seq] = sent{v: r.vm.Dup(v), f: f, weak: window.Get("WeakRef").New(w)}
	r.byValue[v] = r.seq
	r.tags.Call("set", w, r.seq)
	r.gone.Call("register", w, r.seq)
}

// called は、ブラウザがQuickJSの関数を呼んだときの処理。
func (r *realm) called(f js.Value, this sys.Value, a []sys.Value) (ret any) {
	args := make([]js.Value, len(a))
	for i, x := range a {
		args[i] = r.in(x)
	}
	t := r.in(this)
	r.run(func() {
		v, thrown := r.vm.CallThis(f, t, args...)
		if thrown {
			r.report(v)
			return
		}
		ret = r.out(v)
		r.vm.Free(v)
	})
	r.vm.Free(t)
	return ret
}

// run は f でQuickJSを動かし、いちばん外側ならmicrotaskを流し切る。
func (r *realm) run(f func()) {
	r.depth++
	r.enter(f)
	r.depth--
	if r.depth > 0 {
		return
	}
	r.depth++
	r.enter(func() {
		for {
			e, ok := r.vm.Jobs()
			if ok {
				return
			}
			r.report(e)
		}
	})
	r.depth--
	r.sweep()
}

// report は、渡された例外をreportErrorに送る。ふつうはwindowのerrorイベントになる。
func (r *realm) report(e js.Value) {
	if r.uncaught != nil && r.uncaught(e) {
		r.vm.Free(e)
		return
	}
	f := r.vm.Global("reportError")
	if v, thrown := r.vm.Call(f, r.vm.Dup(e)); thrown {
		window.Call("reportError", r.out(e))
		r.vm.Free(v)
	}
	r.vm.Free(e)
	r.vm.Free(f)
}

// ---- js.Host ----

// local は、QuickJSの中に置くプロパティか。
//
// sharedは、サーバーが作るHTMLの中の<script>とReactが、読み込みやhydrationの進み具合を伝え合うのに使う。
// ほかのwindowのグローバル変数も、そこで動く<script>と共有するもの。
func (r *realm) local(h *hostValue, k js.Key) bool {
	return k.Name == "" || k.Name[0] == '_' && !shared[k.Name] && (h.function || !r.protoOf(h).window)
}

var shared = map[string]bool{"_p": true, "_reactRetry": true, "__reactViewTransition": true}

func realKey(k js.Key) any {
	if k.Symbol {
		return symbol.Get(strings.TrimPrefix(k.Name, "Symbol."))
	}
	return k.Name
}

func (r *realm) protoOf(h *hostValue) *proto {
	if h.proto == nil {
		p := reflect.Call("getPrototypeOf", h.Value)
		k := refOf(p)
		if h.proto = r.protos[k]; h.proto == nil {
			h.proto = &proto{v: p, methods: map[string]js.Value{}, window: !h.Equal(window) && strings.HasPrefix(tag(h.Value), "[object Window")}
			r.protos[k] = h.proto
		}
	}
	return h.proto
}

// tag は、別のwindowのオブジェクトでも種類が分かる名前。
func tag(v sys.Value) string { return object.Get("prototype").Get("toString").Call("call", v).String() }

func (r *realm) try(f func() js.Value) (v js.Value, thrown bool) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case sys.Error:
			v, thrown = r.in(p.Value), true
		default:
			panic(p)
		}
	}()
	return f(), false
}

func (r *realm) Get(o any, k js.Key) (js.Value, bool) {
	h := o.(*hostValue)
	if r.local(h, k) {
		return js.Undefined, false
	}
	if k.Symbol {
		return r.try(func() js.Value { return r.in(reflect.Call("get", h.Value, realKey(k))) })
	}
	if h.function && (k.Name == "call" || k.Name == "apply" || k.Name == "bind") {
		return r.vm.Get(r.fnProto, k.Name), false // argumentsを配列として扱えるよう、QuickJSのものを使う
	}
	p := r.protoOf(h)
	if m, ok := p.methods[k.Name]; ok {
		return r.vm.Dup(m), false
	}
	return r.try(func() js.Value {
		x := h.Value.Get(k.Name)
		v := r.in(x)
		if x.Type() == sys.TypeFunction && k.Name != "constructor" && !r.replaced[k.Name] && !object.Call("hasOwn", h.Value, k.Name).Bool() && !strings.HasPrefix(k.Name, "on") {
			p.methods[k.Name] = r.vm.Dup(v)
		}
		return v
	})
}

func (r *realm) Set(o any, k js.Key, v, this js.Value) (bool, js.Value) {
	h := o.(*hostValue)
	if r.local(h, k) {
		return false, js.Undefined
	}
	if t, ok := r.vm.FromHost(this); ok {
		h = t.(*hostValue)
	} else if this != r.global || !settable[k.Name] && !strings.HasPrefix(k.Name, "on") {
		return false, js.Undefined // 新しいグローバル変数や、ブラウザのオブジェクトを原型に持つもの
	}
	if v.Kind() == js.KindObject && r.vm.IsFunction(v) {
		r.forgetMethod(k.Name)
	}
	ex, thrown := r.try(func() js.Value {
		if k.Symbol {
			reflect.Call("set", h.Value, realKey(k), r.out(v))
		} else {
			h.Value.Set(k.Name, r.out(v))
		}
		return js.Undefined
	})
	if thrown {
		return true, ex
	}
	return true, js.Undefined
}

// forgetMethod は、メソッドが差し替えられたかもしれないときに呼ぶ。
func (r *realm) forgetMethod(name string) {
	if r.replaced[name] {
		return
	}
	r.replaced[name] = true
	for _, p := range r.protos {
		if m, ok := p.methods[name]; ok {
			r.vm.Free(m)
			delete(p.methods, name)
		}
	}
}

// settable は、代入に意味があるwindowのプロパティ。
var settable = map[string]bool{"location": true, "name": true, "status": true, "opener": true}

func (r *realm) Has(o any, k js.Key) bool {
	return !r.local(o.(*hostValue), k) && reflect.Call("has", o.(*hostValue).Value, realKey(k)).Bool()
}

func (r *realm) Delete(o any, k js.Key) bool {
	if r.local(o.(*hostValue), k) {
		return true
	}
	r.forgetMethod(k.Name)
	return reflect.Call("deleteProperty", o.(*hostValue).Value, realKey(k)).Bool()
}

func (r *realm) Own(o any, k js.Key) *js.Property {
	if r.local(o.(*hostValue), k) {
		return nil
	}
	d := reflect.Call("getOwnPropertyDescriptor", o.(*hostValue).Value, realKey(k))
	if d.IsUndefined() {
		return nil
	}
	p := &js.Property{Value: js.Undefined, Get: js.Undefined, Set: js.Undefined, Configurable: d.Get("configurable").Bool(), Enumerable: d.Get("enumerable").Bool()}
	if g, s := d.Get("get"), d.Get("set"); !g.IsUndefined() || !s.IsUndefined() {
		p.Accessor, p.Get, p.Set = true, r.in(g), r.in(s)
	} else {
		p.Value, p.Writable = r.in(d.Get("value")), d.Get("writable").Bool()
	}
	return p
}

func (r *realm) Define(o any, k js.Key, d js.Descriptor) (handled, ok bool) {
	if r.local(o.(*hostValue), k) {
		return false, false
	}
	r.forgetMethod(k.Name)
	w := object.New()
	for _, f := range []struct {
		has  bool
		name string
		v    any
	}{
		{d.HasConfigurable(), "configurable", d.Configurable}, {d.HasWritable(), "writable", d.Writable}, {d.HasEnumerable(), "enumerable", d.Enumerable},
		{d.HasValue(), "value", d.Value}, {d.HasGet(), "get", d.Get}, {d.HasSet(), "set", d.Set},
	} {
		if v, ok := f.v.(js.Value); f.has && ok {
			w.Set(f.name, r.out(v))
		} else if f.has {
			w.Set(f.name, f.v)
		}
	}
	return true, reflect.Call("defineProperty", o.(*hostValue).Value, realKey(k), w).Bool()
}

func (r *realm) Keys(o any) []string {
	a := object.Call("keys", o.(*hostValue).Value)
	s := make([]string, a.Length())
	for i := range s {
		s[i] = a.Index(i).String()
	}
	return s
}

func (r *realm) Call(o any, this js.Value, args []js.Value, construct bool) (js.Value, bool) {
	f := o.(*hostValue).Value
	a := make([]any, len(args))
	listening := !construct && f.Equal(r.add) && len(args) > 1 && args[1].Kind() == js.KindObject
	for i, x := range args {
		if x.Kind() == js.KindObject && !(listening && i == 1) {
			if id, ok := r.byValue[x]; ok { // removeEventListenerなど。ほかの使い方もありうる
				r.share(id)
			}
		}
		a[i] = r.out(x)
	}
	if listening {
		defer r.listen(this, args[1])
	}
	return r.try(func() js.Value {
		if construct {
			return r.in(f.New(a...))
		}
		return r.in(r.apply(f, this, a))
	})
}

func (r *realm) apply(f sys.Value, this js.Value, a []any) sys.Value {
	if len(a) <= 3 { // 配列を作らずに済ませる
		return f.Call("call", append([]any{r.out(this)}, a...)...)
	}
	return reflect.Call("apply", f, r.out(this), a)
}
