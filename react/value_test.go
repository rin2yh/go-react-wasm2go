package react

import (
	"math"
	"reflect"
	"testing"
)

type (
	name  string
	flag  bool
	count int8
)

func TestWrite(t *testing.T) {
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
		{[]string{"a", "あ", "bcd", "い"}, `["a" u"あ" "bcd" u"い"]`}, // UTF-16は偶数の番地に置く
		{[2]int{1, 2}, "[1 2]"},
		{(*Element)(nil), "null"},
		{H("p", nil), `<undefined "p" {}>`},
		{H("p", nil).Key("k"), `<"k" "p" {}>`},
		{H("p", P{"key": 3, "id": "x", "a": nil}), `<3 "p" {"a":null "id":"x"}>`},
		{H("p", nil, "x"), `<undefined "p" {"children":"x"}>`},
		{H("p", P{"id": "i"}, "x", 1), `<undefined "p" {"id":"i" "children":["x" 1]}>`},
		{H("p", P{"style": P{"color": "red"}, "n": count(1)}), `<undefined "p" {"n":1 "style":{"color":"red"}}>`},
	} {
		want(t, f.written(func(w *writer) { w.writeNode(c.v) }), c.want)
	}
	panics(t, "react: struct {} は描画できない", func() { f.written(func(w *writer) { w.writeNode(struct{}{}) }) })
	panics(t, "react: id に struct {} は渡せない", func() { f.written(func(w *writer) { w.writeProp("id", struct{}{}) }) })
	panics(t, "react: 引数 に struct {} は渡せない", func() { f.written(func(w *writer) { w.writeArg(callArgs{struct{}{}}) }) })
}

func TestWriteArg(t *testing.T) {
	f := newFake()
	ref := &NodeRef{}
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
		{callArgs{"a", 1, P{"b": true}, f.held(5)}, `["a" 1 {"b":true} held5]`},
		{"x", `"x"`},
	} {
		want(t, f.written(func(w *writer) { w.writeArg(c.v) }), c.want)
	}
	panics(t, "react: イベントはハンドラの中でだけ使える", func() { f.written(func(w *writer) { w.writeArg(f.held(-1)) }) })
	want(t, f.written(func(w *writer) { w.writeArg(f.held(0)) }), "held0")
}

func TestRead(t *testing.T) {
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

	// JSのLatin-1の文字列は、1文字が1バイト
	for s, v := range map[string]string{"a\xe9b\xff": "aébÿ", "\x80": "\u0080", "\xe9\xe8": "éè", "a\x7f": "a\x7f"} {
		f.receive(s[:0])
		f.memory = append(f.memory, s...)
		f.memory[16+4] = byte(len(s))
		want(t, f.rt.received().value(), any(v))
	}
}

// 送っている途中で別のものを並べても混ざらず、使い終えたものは使い回す。
func TestWriterReuse(t *testing.T) {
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

func TestBoxes(t *testing.T) {
	f := newFake()
	box := func(v any) string { return f.written(func(w *writer) { w.writeBox(v) }) }
	fn := func() string { return f.written(func(w *writer) { w.writeFunc(func([]any) any { return nil }) }) }
	want(t, box("a"), "box0")
	want(t, box("b"), "box1")
	want(t, box("a"), "box0")
	want(t, fn(), "fn2")
	want(t, fn(), "fn3") // 関数は毎回別のもの
	want(t, f.rt.Boxes(), 4)
	f.rt.Forget(0)
	f.rt.Forget(2)
	want(t, f.rt.Boxes(), 2)
	want(t, f.rt.boxes[0].v, nil) // GoのGCが回収できる
	want(t, box("c"), "box2")     // 空いた番号を使う
	want(t, box("a"), "box0")
	want(t, box("a"), "box0")
	want(t, box("d"), "box4")
	want(t, f.rt.Boxes(), 5)
	want(t, f.rt.boxes[2].v, any("c"))
}

func TestProps(t *testing.T) {
	f := newFake()
	var got []string
	f.written(func(w *writer) {
		w.writeProp("onClick", func() { got = append(got, "click") })
		w.writeProp("onChange", func(e *Event) { got = append(got, e.Value()) })
	})
	call := func(id uint32, a ...any) any { return f.rt.boxes[id].v.(jsFunc)(a) }
	want(t, call(0), nil)
	e := f.held(9)
	f.replies = [][]any{{false, "入力"}}
	want(t, call(1, e), nil)
	want(t, len(got), 2)
	want(t, got[0]+got[1], "click入力")
	want(t, f.took(), "12 [held9 [\"target\" \"value\"]]\nletgo 9") // ハンドラが終われば手放す
	panics(t, "イベントはハンドラの中でだけ使える", func() { e.Get("type") })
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
	comp   struct{ f func() Node }
)

// Reactが前の値と比べるときに、等しいとみなすもの。
func TestIdent(t *testing.T) {
	s, m, p := []int{1, 2, 3}, map[string]int{}, &flat{}
	f := func() {}
	node := func() Node { return nil }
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
		{one, capture(1), false}, // 捕まえた変数が違う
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
		{component0{node}, component[int]{func(int) Node { return nil }}, false},
	} {
		if got := ident(c.a) == ident(c.b); got != c.want {
			t.Errorf("%d: %#v と %#v: got %v", i, c.a, c.b, got)
		}
	}
}
