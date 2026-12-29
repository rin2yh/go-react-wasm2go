package js

import (
	"math"
	"testing"
)

func newVM(t *testing.T) *VM {
	t.Helper()
	vm, err := New()
	if err != nil {
		t.Fatal(err)
	}
	return vm
}

func TestNumbers(t *testing.T) {
	for _, f := range []float64{0, 1.5, -1, 1 << 40, math.Inf(1), math.Inf(-1), math.MaxFloat64, math.SmallestNonzeroFloat64, math.Copysign(0, -1)} {
		if v := Float(f); v.Kind() != KindNumber || math.Float64bits(v.Number()) != math.Float64bits(f) {
			t.Errorf("%v -> %v", f, v.Number())
		}
	}
	if v := Float(math.NaN()); v.Kind() != KindNumber || v.Number() == v.Number() {
		t.Error("NaN")
	}
	if v := Int(math.MinInt32); v.Number() != math.MinInt32 {
		t.Error(v.Number())
	}
}

func TestStrings(t *testing.T) {
	vm := newVM(t)
	long := string(make([]byte, 100_000))
	for _, s := range []string{"", "日本語🍣", "a\x00b", long} {
		v := vm.String(s)
		if got := vm.Text(v); got != s {
			t.Errorf("%d文字 -> %d文字", len(s), len(got))
		}
		vm.Free(v)
	}
}

// 箱は、keyが同じ間は1つで、JSから消えるとGoからも消える。
func TestBox(t *testing.T) {
	vm := newVM(t)
	n := vm.Boxes()
	a, b, c := vm.Box("x", 1), vm.Box("x", 1), vm.Box("x", nil)
	if a != b || a == c || vm.Boxes() != n+2 {
		t.Fatal(a, b, c, vm.Boxes())
	}
	if v, ok := vm.Unbox(a); !ok || v != "x" {
		t.Fatal(v, ok)
	}
	arr := vm.Array([]Value{a, b})
	vm.Free(c)
	if vm.Boxes() != n+1 {
		t.Fatal("配列が持っている箱が消えた")
	}
	vm.Free(arr)
	if vm.Boxes() != n {
		t.Fatal("箱が残っている")
	}
}

func TestCallAndThrow(t *testing.T) {
	vm := newVM(t)
	n := vm.Boxes()
	f := vm.Func(func(a []Value) (Value, bool) {
		if len(a) == 0 {
			return vm.Error("だめ", []string{"code"}, []Value{Int(7)}), true
		}
		return vm.Object([]string{"sum"}, []Value{Float(a[0].Number() + a[1].Number())}), false
	})
	r, thrown := vm.Call(f, Int(2), Float(0.5))
	if s := vm.Get(r, "sum"); thrown || s.Number() != 2.5 {
		t.Fatal(thrown, s.Number())
	}
	vm.Free(r)
	e, thrown := vm.Call(f)
	if !thrown || vm.Text(e) != "Error: だめ" || vm.Get(e, "code").Number() != 7 {
		t.Fatal(thrown, vm.Text(e))
	}
	vm.Free(e)
	vm.Free(f)
	if vm.Boxes() != n {
		t.Fatal("関数が残っている")
	}
}
