package react_test

import (
	"fmt"
	"time"

	"github.com/rin2yh/go-react-wasm2go/react"
)

// コンポーネントは、propsを受け取り、描画するものを返す関数。
func ExampleC() {
	type props struct{ Name string }
	greeting := func(p props) react.Node {
		return react.H("p", nil, "こんにちは、", p.Name, "さん")
	}
	_ = react.C(greeting, props{Name: "Gopher"})
}

// Setで変えると、新しい値で描画し直す。
func ExampleUseState() {
	counter := func() react.Node {
		n, setN := react.UseState(0)
		return react.H("button", react.P{"onClick": func() { setN.Set(n + 1) }}, "count: ", n)
	}
	_ = react.C0(counter)
}

// 入力欄の値は、イベントから受け取る。
func ExampleEvent_Value() {
	form := func() react.Node {
		name, setName := react.UseState("")
		return react.H("label", nil, "名前",
			react.H("input", react.P{
				"value":    name,
				"onChange": func(e *react.Event) { setName.Set(e.Value()) },
			}))
	}
	_ = react.C0(form)
}

// 関数を返すと、画面から外れるときに呼ばれる。空のDepsは、最初だけ実行する。
func ExampleUseEffect() {
	clock := func() react.Node {
		now, setNow := react.UseState(time.Now())
		react.UseEffect(func() func() {
			t, done := time.NewTicker(time.Second), make(chan struct{})
			go func() {
				for {
					select {
					case v := <-t.C:
						setNow.Set(v)
					case <-done:
						return
					}
				}
			}()
			return func() { t.Stop(); close(done) }
		}, react.Deps{})
		return react.H("time", nil, now.Format(time.TimeOnly))
	}
	_ = react.C0(clock)
}

// 一覧の要素には、見分けるためのKeyを付ける。
func ExampleElement_Key() {
	list := func(names []string) react.Node {
		items := make([]react.Node, len(names))
		for i, n := range names {
			items[i] = react.H("li", nil, n).Key(n)
		}
		return react.H("ul", nil, items)
	}
	_ = react.C(list, []string{"a", "b"})
}

// panicは、いちばん近いErrorBoundaryで受け止める。
func ExampleErrorBoundary() {
	broken := func() react.Node { panic("壊れた") }
	_ = react.ErrorBoundary(func(err error) react.Node {
		return react.H("p", nil, fmt.Sprint("表示できません: ", err))
	}, react.C0(broken))
}
