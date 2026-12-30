//go:build js && wasm

package browser

import (
	"math"
	"syscall/js"
	"testing"

	"github.com/rin2yh/go-react-wasm2go/internal/engine"
	"github.com/rin2yh/go-react-wasm2go/internal/page"
)

func echo(v js.Value) any {
	shared.write(1, v)
	return shared.read(1)
}

func readText(tag, n uint32, b string) any {
	p := engine.Alloc(shared.m, int32(len(b))+1)
	copy(shared.m.Memory[uint32(p):], b)
	shared.put(1, tag, n, float64(uint32(p)))
	return shared.read(1)
}

func tagOf(v js.Value) uint32 {
	shared.write(1, v)
	return uint32(shared.slot(1)[0])
}

func Test_host_read(t *testing.T) {
	page.Mount(t, Mount, "x")
	page.Want(t, readText(tagLatin1, 4, "a\xe9b\xff"), any("aébÿ"))
	page.Want(t, readText(tagLatin1, 1, "\x80"), any("\u0080"))
	page.Want(t, readText(tagLatin1, 2, "abc"), any("ab"))
	page.Want(t, readText(tagUTF16, 2, "B0a\x00"), any("あa"))
	const big = "12345678901234567890"
	page.Want(t, js.Global().Call("String", readText(tagBigInt, uint32(len(big)), big)).String(), big)
}

func Test_host_write(t *testing.T) {
	t.Run("読み直すと元の値になる", func(t *testing.T) {
		page.Mount(t, Mount, "x")
		want := func(got any, v js.Value) {
			t.Helper()
			if g := js.ValueOf(got); !g.Equal(v) && !(g.IsNaN() && v.IsNaN()) {
				t.Errorf("got %v, want %v", g, v)
			}
		}
		for _, v := range []any{nil, true, false, 0, -1.5, 1 << 40, math.NaN(), math.Inf(1), "", "abc", "\x7f", "é", "日本😀", "aあ", js.Undefined()} {
			want(echo(js.ValueOf(v)), js.ValueOf(v))
		}
		doc := js.Global().Get("document")
		el, list, f := doc.Call("createElement", "i"), js.Global().Get("Array").New(1, 2), doc.Get("createElement")
		for range 2 {
			for _, v := range []js.Value{el, list, f, js.Global()} {
				want(echo(v), v)
			}
		}
	})
	t.Run("種類", func(t *testing.T) {
		page.Mount(t, Mount, "x")
		g := js.Global()
		page.Want(t, tagOf(g.Get("Array").New()), tagArray)
		page.Want(t, tagOf(g.Get("Object").New()), tagObject)
		f := shared.function(-1)
		page.Want(t, tagOf(f), tagGuest)
		page.Want(t, echo(f).(js.Value).Equal(f), true)
	})
}

func Test_host_function(t *testing.T) {
	page.Mount(t, Mount, "x")
	f := shared.function(-1)
	page.Want(t, shared.function(-1).Equal(f), true)
}

func descend(n int) int {
	if n == 0 {
		return 0
	}
	if n%500 == 0 && shared.Unwind(shared.m) != 1 {
		return -1
	}
	return descend(n-1) + 1
}

func Test_host_Unwind(t *testing.T) {
	page.Mount(t, Mount, "x")
	page.Want(t, shared.Unwind(shared.m), int32(1))
	for range 3 {
		page.Want(t, descend(50000), 50000)
	}
}

func Test_host_do(t *testing.T) {
	page.Mount(t, Mount, "x")
	o := shared.do(opObject, nil)
	page.Want(t, o.Type(), js.TypeObject)
	shared.do(opSet, []any{o, "a", 1})
	shared.do(opSet, []any{o, "b", 2})
	shared.do(opDelete, []any{o, "a"})
	page.Want(t, js.Global().Get("JSON").Call("stringify", o).String(), `{"b":2}`)
	page.Want(t, js.Global().Get("Array").Call("isArray", shared.do(opArray, nil)).Bool(), true)
	date := js.Global().Get("Date")
	d := shared.do(opNew, []any{date, nil, 5})
	page.Want(t, d.Call("getTime").Int(), 5)
	page.Want(t, shared.do(opInstance, []any{d, date}).Bool(), true)
	page.Want(t, shared.do(opInstance, []any{o, date}).Bool(), false)
	for name, class := range map[string]string{"TypeError": "TypeError", "独自": "Error", "JSON": "Error"} {
		e := shared.do(opError, []any{name, "文面", "場所"})
		page.Want(t, e.InstanceOf(js.Global().Get(class)), true)
		page.Want(t, e.Get("name").String()+e.Get("message").String()+e.Get("stack").String(), name+"文面場所")
	}
}
