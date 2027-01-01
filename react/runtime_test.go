package react

import (
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestRuntime_Enter(t *testing.T) {
	a, b := newFake(), newFake()
	a.rt.unref(3)
	a.rt.unref(4)
	a.rt.Enter(func() {
		want(t, a.took(), "enter\nletgo 3\nletgo 4")
		b.rt.Enter(func() { want(t, b.took(), "enter") })
		want(t, b.took(), "leave")
	})
	want(t, a.took(), "leave")
	a.rt.Enter(func() {})
	want(t, a.took(), "enter\nleave")
}

func woken(rt *Runtime) bool {
	select {
	case <-rt.Wake():
		return true
	default:
		return false
	}
}

func TestRuntime_Post(t *testing.T) {
	rt := newFake().rt
	log := ""
	want(t, woken(rt), false)
	rt.Post(func() { log += "a"; rt.Post(func() { log += "c" }) })
	rt.Post(func() { log += "b" })
	want(t, log, "")
	rt.Flush()
	want(t, log, "abc")
	want(t, woken(rt), false)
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

func TestRuntime_Apply(t *testing.T) {
	rt := newFake().rt
	want(t, rt.Apply(), nil)
	boom := errors.New("boom")
	rt.Post(func() { panic(boom) })
	want(t, rt.Apply(), boom)
	rt.Post(func() { panic("text") })
	want(t, rt.Apply().Error(), "text")
}

func TestRuntime_Render(t *testing.T) {
	f := newFake()
	want(t, f.rt.Render("root", CreateElement("p", Props{})), nil)
	want(t, f.took(), `11 ["root" <undefined "p" {}>]`)
	f.replies = [][]any{{true, "failed"}}
	want(t, f.rt.Render("root", nil).Error(), "failed")
	f.took()
	f.rt.Report(errors.New("x"))
	want(t, f.took(), `0 ["x"]`)
}

func TestRuntime_Close(t *testing.T) {
	f := newFake()
	f.written(func(w *writer) { w.writeBox("held") })
	want(t, f.rt.Boxes(), 1)
	f.rt.Close()
	want(t, f.rt.Boxes(), 0)
	f.rt.Post(func() {})
	want(t, woken(f.rt), true)
}

func TestRuntime_Execute(t *testing.T) {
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
		f.rt.Post(func() { flushed = true })
		return a[1]
	}, "a", "b"), `false "b"`)
	want(t, flushed, true)

	boom := errors.New("boom")
	want(t, called(func([]any) any { panic(boom) }), `true error("boom" box2)`)
	e := f.rt.boxes[2].v.(*PanicError)
	want(t, errors.Is(e, boom), true)
	want(t, strings.Contains(string(e.Stack), "TestRuntime_Execute"), true)
	want(t, called(func([]any) any { panic(e) }), `true error("boom" box2)`)
	want(t, called(func([]any) any { panic(jsError{f.held(8)}) }), "true held8")
	want(t, called(func([]any) any { return []any{1, struct{}{}} })[:43], `true error("react: cannot render struct {}"`)
}

func Test_jsError_Error(t *testing.T) {
	f := newFake()
	f.replies = [][]any{{true, f.held(1)}, {false, "JS message"}, {false, nil}}
	panics(t, "JS message", func() { f.held(0).Get("x") })
	want(t, f.took(), "12 [held0 [\"x\"]]\n12 [held1 [\"message\"]]")
	want(t, jsError{boxed{"box"}}.Error(), "box")
	want(t, jsError{1.5}.Error(), "1.5")
}

func Test_wrapPanic(t *testing.T) {
	want(t, wrapPanic(nil), nil)
	want(t, wrapPanic(1).Error(), "1")
}

func TestPanicError_Unwrap(t *testing.T) {
	want(t, errors.Unwrap(&PanicError{Value: 1}), nil)
}

func TestObject_Call(t *testing.T) {
	f := newFake()
	f.replies = [][]any{{false, 3}, {false, boxed{"go"}}}
	want(t, f.held(2).Call("add", 1, "a"), any(3.0))
	want(t, f.held(2).Call("get"), any("go"))
	want(t, f.took(), "13 [held2 \"add\" [1 \"a\"]]\n13 [held2 \"get\" []]")
}

func Test_as(t *testing.T) {
	want(t, as[int](boxed{3}), 3)
	want(t, as[error](boxed{nil}), nil)
	panics(t, "react: want int, got string (did the order of hooks change?)", func() { as[int](boxed{"a"}) })
}

func TestRuntime_release(t *testing.T) {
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
	for range 3 {
		runtime.GC()
		time.Sleep(time.Millisecond)
	}
	f.rt.release()
	want(t, f.took(), "")
}

func TestRuntime_Hydrate(t *testing.T) {
	f := newFake()
	want(t, f.rt.Hydrate("root", CreateElement("p", Props{})), nil)
	want(t, f.took(), `18 ["root" <undefined "p" {}>]`)
	f.replies = [][]any{{true, "failed"}}
	want(t, f.rt.Hydrate("root", nil).Error(), "failed")
}

func TestRuntime_Start(t *testing.T) {
	f := newFake()
	f.replies = [][]any{{false, nil}}
	_, err := f.rt.Start(CreateElement("p", Props{}))
	want(t, err, nil)
	want(t, f.took(), `19 [<undefined "p" {}>]`)
	f.replies = [][]any{{true, "failed"}}
	_, err = f.rt.Start(nil)
	want(t, err.Error(), "failed")
	panics(t, "react: cannot render struct {}", func() { _, _ = f.rt.Start(struct{}{}) })
}

func TestRuntime_Pump(t *testing.T) {
	f := newFake()
	stream := f.rt.object(7)
	f.replies = [][]any{{false, []any{"<p>\u00c3\u00a9</p>", true, 2.0, nil}}}
	html, done, ran, err := f.rt.Pump(stream)
	want(t, string(html), "<p>é</p>")
	want(t, done, true)
	want(t, ran, 2)
	want(t, err, nil)
	want(t, f.took(), `20 [held7]`)
	f.replies = [][]any{{false, []any{"", true, 0.0, "failed"}}}
	_, _, _, err = f.rt.Pump(stream)
	want(t, err.Error(), "failed")
	f.replies = [][]any{{true, "stopped"}}
	_, _, _, err = f.rt.Pump(stream)
	want(t, err.Error(), "stopped")
}

func Test_copyError(t *testing.T) {
	f := newFake()
	boom := errors.New("boom")
	want(t, copyError(jsError{"text"}).Error(), "text")
	cause := &PanicError{Value: boom}
	f.replies = [][]any{{false, box{cause}}}
	want(t, copyError(jsError{f.held(4)}), error(cause))
	want(t, f.took(), "12 [held4 [\"go\"]]\nletgo 4")
	f.replies = [][]any{{false, nil}, {false, "message"}}
	want(t, copyError(jsError{f.held(5)}).Error(), "message")
	want(t, f.took(), "12 [held5 [\"go\"]]\n12 [held5 [\"message\"]]\nletgo 5")
}
