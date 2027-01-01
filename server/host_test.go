package server

import (
	"encoding/binary"
	"slices"
	"testing"

	"github.com/rin2yh/goreact/internal/engineserver"
	"github.com/rin2yh/goreact/internal/wire"
)

func Test_open(t *testing.T) {
	h := open()
	console, _ := h.values[0].fields["console"].(*object)
	if console == nil || !console.fields["error"].(*object).function {
		t.Error("React could not report errors to the console")
	}
	if h.react == nil || h.buf == 0 {
		t.Error("the converted React did not start")
	}
}

func Test_host_close(t *testing.T) {
	h := open()
	h.react.Enter(func() { h.react.Start("x") })
	h.close()
	if h.m != nil || h.values != nil || h.react.Boxes() != 0 {
		t.Error("the converted React is still held")
	}
}

func Test_host_add(t *testing.T) {
	h := &host{}
	a, b := h.add(false), h.add(true)
	h.release(1)
	c := h.add(false)
	if a.function || !b.function || !slices.Equal(h.values, []*object{a, c}) || len(h.free) != 0 {
		t.Errorf("got %v, free %v", h.values, h.free)
	}
}

func Test_host_id(t *testing.T) {
	h := &host{}
	a, b := h.add(false), h.add(false)
	if got := []int{h.id(a), h.id(b), h.id(&object{}), len(h.values)}; !slices.Equal(got, []int{0, 1, 2, 3}) {
		t.Errorf("got %v", got)
	}
}

func Test_host_read(t *testing.T) {
	h := open()
	o := h.add(false)
	tests := []struct {
		name string
		tag  uint32
		x    float64
		want any
	}{
		{"undefined", wire.TagUndefined, 0, undefined{}},
		{"null", wire.TagNull, 0, nil},
		{"true", wire.TagBool, 1, true},
		{"number", wire.TagNumber, 1.5, 1.5},
		{"object", wire.TagObject, float64(h.id(o)), o},
		{"function", wire.TagFunction, float64(h.id(o)), o},
		{"released object", wire.TagObject, 1e6, undefined{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h.put(2, tt.tag, tt.x)
			if got := h.read(2); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
	t.Run("strings", func(t *testing.T) {
		p := uint32(engine.Alloc(h.m, 8))
		copy(h.m.Memory[p:], []byte{'a', 0xe9, 0x42, 0x30, 0x3d, 0xd8, 0x00, 0xde})
		h.put(0, wire.TagLatin1, float64(p))
		binary.LittleEndian.PutUint32(h.slot(0)[4:], 2)
		h.put(1, wire.TagUTF16, float64(p+2))
		binary.LittleEndian.PutUint32(h.slot(1)[4:], 3)
		if a, b := h.read(0), h.read(1); a != "aé" || b != "あ😀" {
			t.Errorf("got %q %q", a, b)
		}
	})
}

func Test_host_write(t *testing.T) {
	h := open()
	o, f := h.add(false), h.add(true)
	tests := []struct {
		name string
		v    any
		tag  uint32
		x    float64
	}{
		{"undefined", undefined{}, wire.TagUndefined, 0},
		{"null", nil, wire.TagNull, 0},
		{"true", true, wire.TagBool, 1},
		{"false", false, wire.TagBool, 0},
		{"number", 2.5, wire.TagNumber, 2.5},
		{"object", o, wire.TagObject, float64(h.id(o))},
		{"function", f, wire.TagFunction, float64(h.id(f))},
		{"string, which the converted React never asks for", "s", wire.TagUndefined, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h.write(tt.v)
			if tag, x := binary.LittleEndian.Uint32(h.slot(0)), h.number(0); tag != tt.tag || x != tt.x {
				t.Errorf("got %d %v, want %d %v", tag, x, tt.tag, tt.x)
			}
		})
	}
}

func Test_host_Unwind(t *testing.T) {
	if got := (&host{}).Unwind(nil); got != 1 {
		t.Errorf("got %d", got)
	}
}

func Test_host_do(t *testing.T) {
	h := &host{}
	o := h.add(false)
	o.fields["a"] = 1.0
	tests := []struct {
		name string
		op   int32
		args []any
		want any
	}{
		{"get", wire.OpGet, []any{o, "a"}, 1.0},
		{"get a missing field", wire.OpGet, []any{o, "b"}, undefined{}},
		{"get from something that is not an object", wire.OpGet, []any{undefined{}, "a"}, undefined{}},
		{"has", wire.OpHas, []any{o, "a"}, true},
		{"has not", wire.OpHas, []any{o, "b"}, false},
		{"set", wire.OpSet, []any{o, "b", "x"}, undefined{}},
		{"get what was set", wire.OpGet, []any{o, "b"}, "x"},
		{"delete", wire.OpDelete, []any{o, "b"}, undefined{}},
		{"get what was deleted", wire.OpGet, []any{o, "b"}, undefined{}},
		{"call returns null", wire.OpCall, []any{o, nil}, nil},
		{"get with no arguments", wire.OpGet, nil, undefined{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := h.do(tt.op, tt.args); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
	for _, op := range []int32{wire.OpObject, wire.OpArray, wire.OpError, wire.OpNew} {
		made, _ := h.do(op, nil).(*object)
		if made == nil || made == o || made.function != (op == wire.OpNew) {
			t.Errorf("op %d made %v", op, made)
		}
	}
}

func Test_host_sweep(t *testing.T) {
	h := open()
	list := func(numbers ...int32) []byte {
		p := uint32(engine.Alloc(h.m, int32(len(numbers)*4)))
		for i, n := range numbers {
			binary.LittleEndian.PutUint32(h.m.Memory[p+uint32(i)*4:], uint32(n))
		}
		h.put(0, wire.TagNumber, float64(p))
		h.put(1, wire.TagNumber, float64(len(numbers)))
		return h.m.Memory[p:][:len(numbers)*4]
	}
	at := func(o *object) int32 { return int32(h.id(o)) }
	a, b, c, d := h.add(false), h.add(false), h.add(false), h.add(false)
	h.put(0, wire.TagObject, float64(at(a)))
	h.sweep(wire.OpFree)
	list(at(b))
	h.sweep(wire.OpRelease)
	list(at(c))
	h.sweep(wire.OpCopies)
	if got := []bool{slices.Contains(h.values, a), slices.Contains(h.values, b), slices.Contains(h.values, c)}; !slices.Equal(got, []bool{false, false, true}) {
		t.Errorf("a, b and c are held: %v", got)
	}
	h.drop()
	if slices.Contains(h.values, c) || len(h.gone) != 0 {
		t.Error("a copy that nothing here uses is still held")
	}
	trees := make([]int32, len(h.values))
	trees[at(d)] = -2
	trees[1] = -4
	got := list(trees...)
	h.sweep(wire.OpTrees)
	if slices.Contains(h.values, d) || int32(binary.LittleEndian.Uint32(got)) != -1 || int32(binary.LittleEndian.Uint32(got[4:])) != -4 {
		t.Errorf("trees became % x", got)
	}
}
