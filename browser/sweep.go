//go:build js && wasm

package browser

import (
	"encoding/binary"
	"math"
	"runtime"
	sys "syscall/js"
)

// list は、entry.cのhost_listが渡したi番目の番号の並び。
func (h *host) list(i int) []byte {
	at := func(i int) uint32 { return uint32(math.Float64frombits(binary.LittleEndian.Uint64(h.slot(i)[8:]))) }
	return h.m.Memory[at(i*2):][:at(i*2+1)*4]
}

func visit(b []byte, f func(i, n int)) {
	for i := 0; i < len(b); i += 4 {
		f(i/4, int(int32(binary.LittleEndian.Uint32(b[i:]))))
	}
}

// forget は、番号の値を強く持つのをやめる。
func (h *host) forget(i int) {
	delete(h.ids, refOf(h.values[i]))
	h.values[i] = sys.Undefined()
	h.forgot++
}

func (h *host) release(i int) {
	if !h.values[i].IsUndefined() {
		h.forget(i)
		h.free = append(h.free, i)
	}
}

// restore は、弱く持っていたものを強く持ち直す。
func (h *host) restore(group sys.Value) {
	ids, objects := group.Get("ids"), group.Get("objects")
	h.weakly = group.Get("left").Int()
	for i := range ids.Length() {
		n, v := ids.Index(i).Int(), objects.Index(i)
		h.values[n], h.ids[refOf(v)] = v, n
	}
}

// sweep は、使い終えたものを手放す。何を手放すかは、dev/convert/entry.cが決める。
func (h *host) sweep(op int32) {
	if op == opFree {
		h.release(int(math.Float64frombits(binary.LittleEndian.Uint64(h.slot(0)[8:]))))
		return
	}
	a := h.list(0)
	switch op {
	case opGone:
		visit(a, func(_, n int) { h.react.Forget(uint32(n)) })
	case opRelease:
		visit(a, func(_, n int) { h.release(n) })
	case opCopies:
		visit(a, func(_, n int) {
			h.weak.copy.Invoke(h.values[n], n)
			h.forget(n)
		})
	case opTrees:
		r := h.weak.restore.Invoke()
		live, dead := r.Get("live"), r.Get("dead")
		live.Set("left", 0)
		h.restore(live)
		for i := range dead.Length() {
			n := dead.Index(i).Int()
			h.free = append(h.free, n)
			binary.LittleEndian.PutUint32(a[n*4:], ^uint32(2)) // -3
		}
		visit(a, func(i, n int) {
			switch {
			case n == -2 && i < len(h.values):
				h.release(i)
			case n == 0:
				binary.LittleEndian.PutUint32(a[i*4:], uint32(h.weak.tree.Invoke(h.values[i]).Int()))
			}
		})
		h.weak.roots.Call("clear")
	case opWeaken:
		var ids, objects, owners []any
		visit(a, func(_, n int) { ids, objects = append(ids, n), append(objects, h.values[n]) })
		visit(h.list(2), func(_, n int) { owners = append(owners, h.values[n]) })
		numbers := func(i ...int) (l []any) {
			for _, i := range i {
				visit(h.list(i), func(_, n int) { l = append(l, n) })
			}
			return l
		}
		h.weakly = h.weak.weaken.Invoke(ids, objects, numbers(1), numbers(2), owners, numbers(4), numbers(3, 5), numbers(6)).Int()
		visit(a, func(_, n int) { h.forget(n) })
	}
	if h.forgot > 500+len(h.ids)/2 {
		h.forgot = 0
		go runtime.GC() // ブラウザの値は、GoのGCが動いて初めて手放される
	}
}
