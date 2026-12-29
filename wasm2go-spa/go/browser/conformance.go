//go:build js && wasm

package browser

import (
	"time"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/js"
)

// RunConformance は、conformance/ のReact本体のテストを動かす。戻らない。
// 結果は send(種類, JSON) で送られる。limit は、1回のJS実行の上限。
func RunConformance(scripts [][]byte, limit time.Duration, send func(kind, data string)) {
	r := open()
	alive := func() { window.Set("last", window.Get("performance").Call("now")) } // まだ動いていることを知らせる
	r.enter = func(f func()) {
		if r.depth == 1 {
			r.vm.Limit(limit)
			defer alive()
		}
		f()
	}
	r.vm.SetGlobal("__send", r.vm.Func(func(a []js.Value) (js.Value, bool) {
		send(r.vm.Text(a[0]), r.vm.Text(a[1]))
		return js.Undefined, false
	}))
	// __asUser(f) は、f が起こすイベントをユーザー操作と同じ扱いにする。
	// ブラウザは、ユーザー操作のリスナーを1つ呼ぶたびにmicrotaskを流す。
	r.vm.SetGlobal("__asUser", r.vm.Func(func(a []js.Value) (js.Value, bool) {
		d := r.depth
		r.depth = 0
		defer func() { r.depth = d }()
		return r.vm.Call(a[0])
	}))
	r.uncaught = func(e js.Value) bool {
		f := r.vm.Global("__uncaught") // Nodeの環境だけにある
		defer r.vm.Free(f)
		if !r.vm.IsFunction(f) {
			return false
		}
		v, _ := r.vm.Call(f, r.vm.Dup(e))
		r.vm.Free(v)
		return true
	}
	for _, s := range scripts {
		r.load(s)
	}
	select {}
}
