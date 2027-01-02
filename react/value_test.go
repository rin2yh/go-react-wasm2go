package react

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

type (
	name  string
	flag  bool
	count int8
	page  func(*Ctx) Node
	view  func(*Ctx, int) Node
)

var (
	row     = Component(func(c *Ctx, n int) Node { return n })
	memoRow = Memo(Component(func(c *Ctx, n int) Node { return n }))
)

func init() { SetDisplayName(memoRow, "memoRow") }

func declared(*Ctx) Node { return nil }

func undeclared(*Ctx) Node { return nil }

func Test_writer_writeNode(t *testing.T) {
	t.Run("values and elements", func(t *testing.T) {
		f := newFake()
		for _, c := range []struct {
			v    any
			want string
		}{
			{nil, "null"},
			{"", `""`},
			{"abc", `"abc"`},
			{"é", `u"é"`},
			{"日本😀", `u"日本😀"`},
			{12, "12"},
			{true, "true"},
			{false, "false"},
			{name("n"), `"n"`},
			{flag(true), "true"},
			{count(-3), "-3"},
			{uint16(7), "7"},
			{float32(1.5), "1.5"},
			{2.5, "2.5"},
			{undefined, "undefined"},
			{[]Node{"a", 1, nil}, `["a" 1 null]`},
			{[]string{"a", "あ", "bcd", "い"}, `["a" u"あ" "bcd" u"い"]`},
			{[2]int{1, 2}, "[1 2]"},
			{(*Element)(nil), "null"},
			{CreateElement("p", Props{}), `<undefined "p" {}>`},
			{CreateElement("p", Props{}).Key("k"), `<"k" "p" {}>`},
			{CreateElement("p", Props{"key": 3, "id": "x", "a": nil}), `<3 "p" {"a":null "id":"x"}>`},
			{CreateElement("p", map[string]any{"key": "k", "id": "x"}), `<"k" "p" {"id":"x"}>`},
			{CreateElement("p", Props{}, "x"), `<undefined "p" {"children":"x"}>`},
			{CreateElement("p", Props{"id": "i"}, "x", 1), `<!undefined "p" {"id":"i" "children":["x" 1]}>`},
			{CreateElement("p", Props{"style": Props{"color": "red"}, "n": count(1)}), `<undefined "p" {"n":1 "style":{"color":"red"}}>`},
		} {
			want(t, f.written(func(w *writer) { w.writeNode(c.v) }), c.want)
		}
		panics(t, "react: cannot render struct {}", func() { f.written(func(w *writer) { w.writeNode(struct{}{}) }) })
		panics(t, "react: cannot pass struct {} to id", func() { f.written(func(w *writer) { w.writeProp("id", struct{}{}) }) })
		panics(t, "react: cannot pass struct {} to argument", func() { f.written(func(w *writer) { w.writeArg(callArgs{struct{}{}}) }) })
	})
	t.Run("components", func(t *testing.T) {
		f := newFake()
		write := func(e *Element) string { return f.written(func(w *writer) { w.writeNode(e) }) }

		f.replies = [][]any{{false, f.held(1)}}
		want(t, write(Fragment("a", "b")), `<!undefined held1 {"children":["a" "b"]}>`)
		want(t, f.took(), "15 []")
		want(t, write(Fragment()), `<undefined held1 {}>`)
		want(t, f.took(), "")

		f.replies = [][]any{{false, f.held(2)}}
		want(t, write(ErrorBoundary(func(err error) Node { return err.Error() }, "a")), `<undefined held2 {"fallback":fn0 "children":"a"}>`)
		want(t, f.took(), "16 []")
		want(t, f.rt.boxes[0].v.(jsFunc)([]any{boxed{errors.New("e")}}), any("e"))

		f.replies = [][]any{{false, f.held(3)}, {false, f.held(4)}}
		want(t, write(CreateElement(row, 7)), `<undefined held3 {"f":box2 "p":box3}>`)
		want(t, f.took(), `1 ["value_test.go:19" false fn1]`)
		want(t, write(CreateElement(row, 7)), `<undefined held3 {"f":box2 "p":box3}>`)
		want(t, f.took(), "")
		want(t, f.rt.boxes[1].v.(jsFunc)([]any{boxed{f.rt.boxes[2].v}, boxed{7}}), any(7))
		want(t, write(CreateElement(memoRow, 7)), `<undefined held4 {"f":box5 "p":box3}>`)
		want(t, f.took(), `1 ["memoRow" true fn4]`)
		want(t, write(CreateElement(memoRow, 7)), `<undefined held4 {"f":box5 "p":box3}>`)
		f.replies = [][]any{{false, f.held(6)}}
		want(t, write(CreateElement(Memo(Component(func(*Ctx, int) Node { return nil })), 7))[:16], "<undefined held6")
		f.took()
		panics(t, "react: cannot memoize value_test.go:19 after it is rendered", func() { Memo(row) })
		panics(t, "react: cannot name memoRow after it is rendered", func() { SetDisplayName(memoRow, "other") })
		SetDisplayName(Memo(memoRow), "memoRow")

		f.replies = [][]any{{false, f.held(5)}}
		c := CreateContext("default")
		want(t, write(c.Provider("value", "child")), `<undefined held5 {"value":box9 "children":"child"}>`)
		want(t, f.took(), "8 [box8]")
		want(t, write(c.Provider("value", "child")), `<undefined held5 {"value":box9 "children":"child"}>`)
		want(t, f.took(), "")

		f.replies = [][]any{{false, f.held(7)}}
		plain := Component(func(c *Ctx) Node { return "x" })
		want(t, write(CreateElement(plain, Props{}))[:16], "<undefined held7")
		want(t, write(CreateElement(plain, Props{"key": "k"}))[:10], `<"k" held7`)
		want(t, write(CreateElement(plain, map[string]any{"key": "k"}))[:10], `<"k" held7`)
		want(t, write(CreateElement(page(plain), Props{}))[:16], "<undefined held7")

		want(t, f.took(), `1 ["value_test.go:108" false fn10]`)
		f.replies = [][]any{{false, f.held(9)}}
		want(t, write(CreateElement(Component(declared), Props{}))[:16], "<undefined held9")
		want(t, f.took(), `1 ["declared" false fn13]`)
		panics(t, "react: undeclared is not a component. Create it with react.Component", func() { write(CreateElement(undeclared, Props{})) })
		const shape = ". Pass func(*react.Ctx) react.Node, or one that also takes props"
		panics(t, "react: cannot make a component from string"+shape, func() { Component("x") })
		panics(t, "react: cannot make a component from func() interface {}"+shape, func() { Component(func() Node { return nil }) })
		panics(t, "react: cannot make a component from func(int) interface {}"+shape, func() { Component(func(int) Node { return nil }) })
		panics(t, "react: cannot make a component from func(*react.Ctx, int, int) interface {}"+shape, func() { Component(func(*Ctx, int, int) Node { return nil }) })
		panics(t, "react: cannot make a component from func(*react.Ctx) string"+shape, func() { Component(func(*Ctx) string { return "" }) })
		panics(t, "react: cannot make a component from func(*react.Ctx)"+shape, func() { Component(func(*Ctx) {}) })
		panics(t, "react: cannot make a component from nil"+shape, func() { Component[func(*Ctx) Node](nil) })
		panics(t, "react: cannot make a component from interface {}"+shape, func() { Component[any](nil) })
		panics(t, "react: cannot make a component from func(*react.Ctx) (interface {}, error)"+shape, func() { Component(func(*Ctx) (Node, error) { return nil, nil }) })

		f.replies = [][]any{{false, f.held(8)}}
		want(t, write(CreateElement(Component(func(c *Ctx, p Props) Node { return nil }), Props{"key": "k"}))[:10], `<"k" held8`)

		f.replies = nil
		want(t, write(CreateElement(view(row), 7)), write(CreateElement(row, 7)))

		none := func(error) Node { return nil }
		for _, create := range []func(...Node) *Element{
			Fragment,
			func(children ...Node) *Element { return ErrorBoundary(none, children...) },
			func(children ...Node) *Element { return c.Provider("value", children...) },
		} {
			want(t, write(create())[:2], "<u")
			want(t, write(create("a"))[:2], "<u")
			want(t, write(create("a", "b"))[:2], "<!")
		}
	})
}

func Test_writer_writeArg(t *testing.T) {
	f := newFake()
	ref := &NodeRef{f.rt}
	for _, c := range []struct {
		v    any
		want string
	}{
		{f.held(4), "held4"},
		{boxed{"a"}, "box0"},
		{ref, "box1"},
		{boxed{ref}, "box1"},
		{Deps(nil), "undefined"},
		{Deps{}, "[]"},
		{Deps{"a", "b"}, "[box0 box2]"},
		{callArgs{"a", 1, Props{"b": true}, f.held(5)}, `["a" 1 {"b":true} held5]`},
		{"x", `"x"`},
	} {
		want(t, f.written(func(w *writer) { w.writeArg(c.v) }), c.want)
	}
	panics(t, "react: a NodeRef must come from UseNodeRef in the same render", func() { f.rt.writer().writeArg(&NodeRef{}) })
	panics(t, "react: an event is valid only inside its handler", func() { f.written(func(w *writer) { w.writeArg(f.held(-1)) }) })
	want(t, f.written(func(w *writer) { w.writeArg(f.held(0)) }), "held0")
}

func Test_reader_value(t *testing.T) {
	f := newFake()
	b := &struct{ int }{1}
	f.receive(undefined, nil, true, false, 1.5, "abc", "", "日本😀", []Node{"a", []Node{2, "い"}}, boxed{b}, f.held(6))
	r := f.rt.received()
	for _, v := range []any{nil, nil, true, false, 1.5, "abc", "", "日本😀", []any{"a", []any{2.0, "い"}}, boxed{b}} {
		if got := r.value(); !reflect.DeepEqual(got, v) {
			t.Errorf("got %#v, want %#v", got, v)
		}
	}
	want(t, r.value().(*Object).v, 6)

	f.receive("い")
	want(t, f.rt.received().value(), any("い"))

	for s, v := range map[string]string{"a\xe9b\xff": "aébÿ", "\x80": "\u0080", "\xe9\xe8": "éè", "a\x7f": "a\x7f"} {
		f.receive(s[:0])
		f.memory = append(f.memory, s...)
		f.memory[16+4] = byte(len(s))
		want(t, f.rt.received().value(), any(v))
	}
}

func TestRuntime_writer(t *testing.T) {
	f := newFake()
	a := f.rt.writer()
	a.writeString("a")
	b := f.rt.writer()
	b.writeString("bc")
	want(t, a != b, true)
	b.send()
	a.send()
	want(t, f.took(), "\"bc\"\n\"a\"")
	want(t, f.rt.writer(), a)
	c := f.rt.writer()
	want(t, c, b)
	c.writeNumber(1)
	c.send()
	want(t, f.took(), "1")
	want(t, len(f.rt.writers), 1)
}

func TestRuntime_Boxes(t *testing.T) {
	f := newFake()
	box := func(v any) string { return f.written(func(w *writer) { w.writeBox(v) }) }
	fn := func() string { return f.written(func(w *writer) { w.writeFunc(func([]any) any { return nil }) }) }
	want(t, box("a"), "box0")
	want(t, box("b"), "box1")
	want(t, box("a"), "box0")
	want(t, fn(), "fn2")
	want(t, fn(), "fn3")
	want(t, f.rt.Boxes(), 4)
	f.rt.Forget(0)
	f.rt.Forget(2)
	want(t, f.rt.Boxes(), 2)
	want(t, f.rt.boxes[0].v, nil)
	want(t, box("c"), "box2")
	want(t, box("a"), "box0")
	want(t, box("a"), "box0")
	want(t, box("d"), "box4")
	want(t, f.rt.Boxes(), 5)
	want(t, f.rt.boxes[2].v, any("c"))
}

func Test_writer_writeProp(t *testing.T) {
	f := newFake()
	var got []string
	f.written(func(w *writer) {
		w.writeProp("onClick", func() { got = append(got, "click") })
		w.writeProp("onChange", func(e *Event) { got = append(got, e.Value()) })
	})
	call := func(id uint32, a ...any) any { return f.rt.boxes[id].v.(jsFunc)(a) }
	want(t, call(0), nil)
	e := f.held(9)
	f.replies = [][]any{{false, "input"}}
	want(t, call(1, e), nil)
	want(t, len(got), 2)
	want(t, got[0]+got[1], "clickinput")
	want(t, f.took(), "12 [held9 [\"target\" \"value\"]]\nletgo 9")
	panics(t, "an event is valid only inside its handler", func() { e.Get("type") })
}

type (
	flat   struct{ A, B int }
	hidden struct {
		a any
		s []int
	}
	nested struct{ H [2]hidden }
	real   struct{ F float64 }
	deep   struct{ R [1]real }
	comp   struct{ f func(*Ctx) Node }
)

func Test_ident(t *testing.T) {
	s, m, p := []int{1, 2, 3}, map[string]int{}, &flat{}
	f := func() {}
	node := Component(func(c *Ctx) Node { return nil })
	capture := func(i int) func() int { return func() int { return i } }
	one := capture(1)
	hid := func() hidden { return hidden{a: s, s: s} }
	nan := math.NaN()
	for i, c := range []struct {
		a, b any
		want bool
	}{
		{nil, nil, true},
		{nil, 0, false},
		{1, 1, true},
		{1, 2, false},
		{1, int8(1), false},
		{"a", "a", true},
		{"a", name("a"), false},
		{true, true, true},
		{1.5, 1.5, true},
		{1.5, 2.5, false},
		{nan, nan, true},
		{nan, 1.0, false},
		{float32(nan), float32(nan), true},
		{float32(1), float32(2), false},
		{s, s, true},
		{s, s[:2], false},
		{s, []int{1, 2, 3}, false},
		{[]int(nil), []int(nil), true},
		{[]int(nil), []string(nil), false},
		{[]int(nil), []int{}, false},
		{m, m, true},
		{m, map[string]int{}, false},
		{p, p, true},
		{p, &flat{}, false},
		{f, f, true},
		{one, one, true},
		{one, capture(1), false},
		{flat{1, 2}, flat{1, 2}, true},
		{flat{1, 2}, flat{1, 3}, false},
		{flat{1, 2}, flat{3, 2}, false},
		{[2]int{1, 2}, [2]int{1, 2}, true},
		{[2]int{1, 2}, [2]int{1, 3}, false},
		{hid(), hid(), true},
		{hid(), hidden{a: s}, false},
		{hid(), hidden{s: s}, false},
		{hidden{a: 1}, hidden{a: 1}, true},
		{hidden{a: 1}, hidden{a: 2}, false},
		{hidden{}, hidden{}, true},
		{nested{[2]hidden{hid(), {}}}, nested{[2]hidden{hid(), {}}}, true},
		{nested{[2]hidden{hid(), {}}}, nested{[2]hidden{hid(), hid()}}, false},
		{nested{[2]hidden{hid(), {}}}, nested{[2]hidden{{}, {}}}, false},
		{real{nan}, real{nan}, true},
		{real{1}, real{2}, false},
		{deep{[1]real{{nan}}}, deep{[1]real{{nan}}}, true},
		{[1]any{s}, [1]any{s}, true},
		{[1]any{s}, [1]any{s[:1]}, false},
		{comp{node}, comp{node}, true},
		{component0{node}, component0{node}, true},
		{component0{node}, component[int]{func(*Ctx, int) Node { return nil }}, false},
	} {
		if got := ident(c.a) == ident(c.b); got != c.want {
			t.Errorf("%d: %#v and %#v: got %v", i, c.a, c.b, got)
		}
	}
}
