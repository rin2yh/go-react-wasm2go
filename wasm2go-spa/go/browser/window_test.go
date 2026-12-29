//go:build js && wasm

package browser

import (
	sys "syscall/js"
	"testing"

	"github.com/rin2yh/react-go/wasm2go-spa/go/js"
)

// 値は、QuickJSからブラウザへ渡して戻しても同じ。
func TestRoundTrip(t *testing.T) {
	r := open()
	vm := r.vm
	f := vm.Func(func([]js.Value) (js.Value, bool) { return js.Int(1), false })
	for name, v := range map[string]js.Value{
		"関数": f, "オブジェクト": vm.Object([]string{"a"}, []js.Value{js.Int(1)}), "配列": vm.Array(nil), "例外": vm.Error("x", nil, nil),
		"数": js.Float(1.5), "null": js.Null, "真": js.Bool(true),
	} {
		w := sys.ValueOf(r.out(v))
		if w.InstanceOf(array) {
			continue // 配列は、両側とも写しを渡す
		}
		if got := r.in(w); got != v {
			t.Errorf("%s: %x -> %x", name, v, got)
		}
	}
	if w := r.outObject(f); !w.Equal(r.outObject(f)) {
		t.Error("同じ関数が別の関数になった") // removeEventListenerが効かなくなる
	}
	doc := r.in(window.Get("document"))
	if doc != r.in(window.Get("document")) || !r.outObject(doc).Equal(window.Get("document")) {
		t.Error("document")
	}
}

// サーバーが作るHTMLの中の<script>とReactは、_p、_reactRetry、__reactViewTransitionで進み具合を伝え合う。
func TestSharedWithScripts(t *testing.T) {
	r := open()
	vm := r.vm
	doc := window.Get("document")
	node := doc.Call("createElement", "link")
	n := r.in(node)
	key := func(name string) js.Key { return js.Key{Name: name} }
	f := vm.Func(func([]js.Value) (js.Value, bool) { return js.Int(7), false })
	h, _ := vm.FromHost(n)

	r.Set(h, key("_reactRetry"), f, n)
	if got := node.Get("_reactRetry"); got.Type() != sys.TypeFunction || got.Invoke().Int() != 7 {
		t.Error("_reactRetryが<script>から見えない")
	}
	node.Set("_p", 1)
	if v, _ := r.Get(h, key("_p")); v.Kind() != js.KindNumber || v.Number() != 1 {
		t.Error("_pがReactから見えない")
	}
	if handled, _ := r.Set(h, key("__reactFiber$x"), js.Int(1), n); handled || !node.Get("__reactFiber$x").IsUndefined() {
		t.Error("Reactの目印が、ブラウザ側に置かれた")
	}

	// 実行中のView Transitionは、documentの上で伝え合う
	d := r.in(doc)
	dh, _ := vm.FromHost(d)
	running := object.New()
	doc.Set("__reactViewTransition", running)
	defer doc.Delete("__reactViewTransition")
	if v, _ := r.Get(dh, key("__reactViewTransition")); v.Kind() != js.KindObject || !r.outObject(v).Equal(running) {
		t.Error("<script>が始めたView TransitionがReactから見えない")
	}
	if handled, _ := r.Set(dh, key("__reactViewTransition"), js.Null, d); !handled || !doc.Get("__reactViewTransition").IsNull() {
		t.Error("Reactが終えたView Transitionが<script>から見えない")
	}

	// Promiseは、ブラウザからも待てる
	p, thrown := vm.Call(vm.Get(vm.Global("Object"), "create"), vm.Object([]string{"then"}, []js.Value{vm.Dup(f)}))
	if thrown {
		t.Fatal(vm.Text(p))
	}
	if w := r.outObject(p); w.Get("then").Type() != sys.TypeFunction {
		t.Error("thenが渡らない")
	}

	// ほかのwindowのグローバル変数は、そこで動く<script>と共有する
	frame := doc.Call("createElement", "iframe")
	doc.Get("body").Call("appendChild", frame)
	defer frame.Call("remove")
	win := frame.Get("contentWindow")
	win.Set("__x", 3)
	w := r.in(win)
	wh, _ := vm.FromHost(w)
	if v, _ := r.Get(wh, key("__x")); v.Kind() != js.KindNumber || v.Number() != 3 {
		t.Error("iframeの変数が見えない")
	}
}

// 循環するオブジェクトを渡しても終わり、写しも同じ形になる。
func TestCyclic(t *testing.T) {
	r := open()
	vm := r.vm
	o := vm.Object([]string{"a"}, []js.Value{js.Int(1)})
	list := vm.Array([]js.Value{vm.Dup(o)})
	vm.Put(o, "self", o)
	vm.Put(o, "list", list)
	w := r.outObject(o)
	if !w.Get("self").Equal(w) || !w.Get("list").Index(0).Equal(w) {
		t.Error("写しの形が違う")
	}
	if len(r.copying) != 0 {
		t.Error("途中の写しが残った")
	}
}
