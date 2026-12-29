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
