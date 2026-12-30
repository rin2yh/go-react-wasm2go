package react

import (
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestEnter(t *testing.T) {
	a, b := newFake(), newFake()
	panics(t, "react: コンポーネントの外でhookが呼ばれた", func() { UseID() })
	a.rt.unref(3)
	a.rt.unref(4)
	a.rt.Enter(func() {
		want(t, a.took(), "enter\nletgo 3\nletgo 4")
		want(t, current(), a.rt)
		b.rt.Enter(func() { want(t, current(), b.rt) })
		want(t, current(), a.rt)
	})
	want(t, cur, nil)
	want(t, a.took(), "leave")
	a.rt.Enter(func() {})
	want(t, a.took(), "enter\nleave") // 手放すのは1回だけ
}

func woken(rt *Runtime) bool {
	select {
	case <-rt.Wake():
		return true
	default:
		return false
	}
}

func TestPost(t *testing.T) {
	rt := newFake().rt
	log := ""
	want(t, woken(rt), false)
	rt.Post(func() { log += "a"; rt.Post(func() { log += "c" }) })
	rt.Post(func() { log += "b" })
	want(t, log, "")
	rt.Flush()
	want(t, log, "abc")
	want(t, woken(rt), false) // もう知らせなくてよい
	rt.Flush()
	want(t, log, "abc")
	rt.Post(func() {})
	rt.Post(func() {})
	rt.Flush()
	want(t, woken(rt), false)
	rt.Post(func() {})
	want(t, woken(rt), true)
	want(t, woken(rt), false)
}

func TestApply(t *testing.T) {
	rt := newFake().rt
	want(t, rt.Apply(), nil)
	boom := errors.New("boom")
	rt.Post(func() { panic(boom) })
	want(t, rt.Apply(), boom)
	rt.Post(func() { panic("文字列") })
	want(t, rt.Apply().Error(), "文字列")
}

func TestRender(t *testing.T) {
	f := newFake()
	want(t, f.rt.Render("root", H("p", nil)), nil)
	want(t, f.took(), `11 ["root" <undefined "p" {}>]`)
	f.replies = [][]any{{true, "だめ"}}
	want(t, f.rt.Render("root", nil).Error(), "だめ")
	f.took()
	f.rt.Report(errors.New("x"))
	want(t, f.took(), `0 ["x"]`)
}

func TestExecute(t *testing.T) {
	f := newFake()
	called := func(fn jsFunc, a ...Node) string {
		w := &writer{rt: f.rt}
		w.writeFunc(fn)
		id := uint32(len(f.rt.boxes) - 1)
		f.receive([]Node(a))
		f.rt.Execute(id)
		return f.took()
	}
	flushed := false
	want(t, called(func(a []any) any {
		want(t, current(), f.rt)
		f.rt.Post(func() { flushed = true })
		return a[1]
	}, "a", "b"), `false "b"`)
	want(t, flushed, true)
	want(t, cur, nil)

	// panicは、JSの例外にする
	boom := errors.New("boom")
	want(t, called(func([]any) any { panic(boom) }), `true error("boom" box2)`)
	e := f.rt.boxes[2].v.(*PanicError)
	want(t, errors.Is(e, boom), true)
	want(t, strings.Contains(string(e.Stack), "TestExecute"), true)
	want(t, called(func([]any) any { panic(e) }), `true error("boom" box2)`)
	want(t, called(func([]any) any { panic(jsError{f.held(8)}) }), "true held8") // JSの例外は、元の値のまま
	// 結果を並べている途中のpanicでも、途中の分は残らない
	want(t, called(func([]any) any { return []any{1, struct{}{}} })[:26], `true error(u"react: struct`)
}

func TestErrors(t *testing.T) {
	f := newFake()
	f.replies = [][]any{{true, f.held(1)}, {false, "JSの文面"}, {false, nil}}
	panics(t, "JSの文面", func() { f.held(0).Get("x") })
	want(t, f.took(), "12 [held0 [\"x\"]]\n12 [held1 [\"message\"]]")
	want(t, jsError{boxed{"箱"}}.Error(), "箱")
	want(t, jsError{1.5}.Error(), "1.5")
	want(t, wrapPanic(nil), nil)
	want(t, wrapPanic(1).Error(), "1")
	want(t, errors.Unwrap(&PanicError{Value: 1}), nil)
}

func TestCall(t *testing.T) {
	f := newFake()
	f.replies = [][]any{{false, 3}, {false, boxed{"go"}}}
	want(t, f.held(2).Call("add", 1, "a"), any(3.0))
	want(t, f.held(2).Call("get"), any("go"))
	want(t, f.took(), "13 [held2 \"add\" [1 \"a\"]]\n13 [held2 \"get\" []]")
}

func TestAs(t *testing.T) {
	want(t, as[int](boxed{3}), 3)
	want(t, as[error](boxed{nil}), nil)
	panics(t, "react: int が必要なところに string がある（hookの順番が変わった？）", func() { as[int](boxed{"a"}) })
}

// Goから参照されなくなったJSの値は、次にJSを動かすときに手放す。
func TestObjectGC(t *testing.T) {
	f := newFake()
	f.rt.object(5)
	freed := f.rt.object(6)
	freed.free()
	want(t, f.took(), "letgo 6")
	for range 300 {
		runtime.GC()
		time.Sleep(time.Millisecond)
		f.rt.release()
		if len(f.log) > 0 {
			break
		}
	}
	want(t, f.took(), "letgo 5")
	runtime.KeepAlive(freed)
	freed = nil
	for range 3 { // freeで手放した6は、もう一度手放さない
		runtime.GC()
		time.Sleep(time.Millisecond)
	}
	f.rt.release()
	want(t, f.took(), "")
}

func row(n int) Node { return n }

func TestElements(t *testing.T) {
	f := newFake()
	write := func(e *Element) string { return f.written(func(w *writer) { w.writeNode(e) }) }

	f.replies = [][]any{{false, f.held(1)}}
	want(t, write(Fragment("a", "b")), `<undefined held1 {"children":["a" "b"]}>`)
	want(t, f.took(), "15 []")
	want(t, write(Fragment()), `<undefined held1 {}>`)
	want(t, f.took(), "") // 1つを使い回す

	f.replies = [][]any{{false, f.held(2)}}
	want(t, write(ErrorBoundary(func(err error) Node { return err.Error() }, "a")), `<undefined held2 {"fallback":fn0 "children":"a"}>`)
	want(t, f.took(), "16 []")
	want(t, f.rt.boxes[0].v.(jsFunc)([]any{boxed{errors.New("e")}}), any("e"))

	// 関数ごとに1つのコンポーネントを作る
	f.replies = [][]any{{false, f.held(3)}, {false, f.held(4)}}
	want(t, write(C(row, 7)), `<undefined held3 {"f":box2 "p":box3}>`)
	want(t, f.took(), `1 ["row" false fn1]`)
	want(t, write(C(row, 7)), `<undefined held3 {"f":box2 "p":box3}>`)
	want(t, f.took(), "")
	want(t, f.rt.boxes[1].v.(jsFunc)([]any{boxed{f.rt.boxes[2].v}, boxed{7}}), any(7))
	memo := Memo(row)
	want(t, write(C(memo, 7)), `<undefined held4 {"f":box5 "p":box3}>`)
	want(t, f.took(), `1 ["row" true fn4]`)
	want(t, write(C(memo, 7)), `<undefined held4 {"f":box5 "p":box3}>`)
	f.replies = [][]any{{false, f.held(6)}}
	want(t, write(C(Memo(func(int) Node { return nil }), 7))[:16], "<undefined held6") // Memoごとに別のもの
	f.took()

	f.replies = [][]any{{false, f.held(5)}}
	c := CreateContext("既定")
	want(t, write(c.Provider("値", "子")), `<undefined held5 {"value":box9 "children":u"子"}>`)
	want(t, f.took(), "8 [box8]")
	want(t, write(c.Provider("値", "子")), `<undefined held5 {"value":box9 "children":u"子"}>`)
	want(t, f.took(), "")
}
