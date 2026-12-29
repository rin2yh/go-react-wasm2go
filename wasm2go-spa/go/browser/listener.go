//go:build js && wasm

package browser

import (
	"slices"
	sys "syscall/js"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/js"
)

// 要素に付けたQuickJSのリスナーは、たいていその要素を参照している。
//
//	要素（ブラウザ）→ リスナー（QuickJS）→ 要素を見せているもの（QuickJS）→ 要素（ブラウザ）
//
// この輪はGCが2つにまたがるので、放っておくと、画面から外した要素がいつまでも残る。
// そこで、画面から外れて使われていない要素については、リスナーを「要素を見せているもの」に持たせ、
// Goが持つ参照を手放す。輪がQuickJSの中だけになり、QuickJSのGCで回収できる。
//
// 画面にある要素のリスナーはGoが持ち続ける。QuickJSから参照がなくなっても、動き続ける必要があるため。
type target struct {
	node sys.Value
	on   js.Value // 要素を見せているもの。参照は数えない。0なら、もうない
	ids  []int    // リスナーの、sentの番号
	weak bool     // Goがリスナーの参照を手放している
	gone bool     // リスナーはもうない
}

// minSweep は、掃除を始める要素の数。掃除はQuickJSのGCを2回動かすので、頻繁には行わない。
var minSweep = 256

// listen は、this.addEventListener(type, fn) のあとに呼ばれる。
func (r *realm) listen(this, fn js.Value) {
	o, ok := r.vm.FromHost(this)
	id, sent := r.byValue[fn]
	if !ok || !sent || r.sent[id].shared {
		return // windowのリスナーや、ほかでも使われている関数は、Goが持ち続ける
	}
	h := o.(*hostValue)
	if t := r.owner[id]; t != nil {
		if !t.node.Equal(h.Value) { // 2つの要素で使われている
			r.share(id)
		}
		return
	}
	t := r.targets[refOf(h.Value)]
	if t == nil {
		if h.Get("isConnected").Type() != sys.TypeBoolean {
			return // Nodeではない
		}
		t = &target{node: h.Value}
		r.targets[refOf(h.Value)] = t
	}
	r.hold(t)
	t.on, h.target = this, t
	t.ids = append(t.ids, id)
	r.owner[id] = t
}

// share は、リスナーとして1か所で使うほかにも使われている関数を、Goが持ち続けるようにする。
func (r *realm) share(id int) {
	if t := r.owner[id]; t != nil {
		r.hold(t)
		r.disown(id, t)
	}
	s := r.sent[id]
	s.shared = true
	r.sent[id] = s
}

func (r *realm) disown(id int, t *target) {
	delete(r.owner, id)
	t.ids = slices.DeleteFunc(t.ids, func(i int) bool { return i == id })
	if len(t.ids) == 0 {
		delete(r.targets, refOf(t.node))
	}
}

func (r *realm) hold(t *target) {
	if t.weak {
		for _, id := range t.ids {
			r.vm.Dup(r.sent[id].v)
		}
		t.weak = false
	}
}

// release は、リスナーを見せた on に持たせ、Goが持つ参照を手放す。
func (r *realm) release(t *target, on js.Value) {
	if t.weak {
		return
	}
	o, _ := r.vm.FromHost(on)
	t.on, o.(*hostValue).target = on, t
	fns := make([]js.Value, len(t.ids))
	for i, id := range t.ids {
		fns[i] = r.sent[id].v // 持っていた参照を、そのまま渡す
	}
	a := r.vm.Array(fns)
	r.vm.Put(on, "_listeners", a)
	r.vm.Free(a)
	t.weak = true
}

// sweep は、画面から外れて使われていない要素のリスナーを手放し、使われているもののリスナーを持ち直す。
// 数が前回の倍になるまでは何もしない。
func (r *realm) sweep() {
	if len(r.targets) < r.nextSweep {
		return
	}
	trees := map[ref][]*target{} // 画面にない木の根 → その中の要素
	var roots []sys.Value
	for _, t := range r.targets {
		if t.node.Get("isConnected").Bool() {
			r.hold(t)
			continue
		}
		root := t.node.Call("getRootNode")
		if trees[refOf(root)] == nil {
			roots = append(roots, root)
		}
		trees[refOf(root)] = append(trees[refOf(root)], t)
	}
	if len(roots) > 0 {
		r.vm.GC() // QuickJSからは、要素がブラウザ側で占めるメモリが見えないので、ここで回収する
		for _, root := range roots {
			// GCや、前の木の回収で消えたものを除く
			ts := slices.DeleteFunc(trees[refOf(root)], func(t *target) bool { return t.gone })
			if r.inUse(root) {
				for _, t := range ts {
					r.hold(t)
				}
				continue
			}
			// DOMでは、1つの要素を持っていれば木全体が残る。それと同じになるように、互いに持たせる。
			on := make([]js.Value, len(ts))
			for i, t := range ts {
				on[i] = r.in(t.node)
			}
			all := r.vm.Array(on)
			for i, t := range ts {
				r.release(t, on[i])
				r.vm.Put(on[i], "_tree", all)
			}
			r.vm.Free(all)
		}
		r.vm.GC()
	}
	r.nextSweep = max(minSweep, 2*len(r.targets))
}

// inUse は、画面にない木のどこかをQuickJSが持っているか。
// リスナーを付けた要素は、リスナーのために残っているだけかもしれないので数えない。
func (r *realm) inUse(root sys.Value) bool {
	has := func(v sys.Value) bool { return r.targets[refOf(v)] == nil && r.vm.Has(refOf(v)) }
	if has(root) {
		return true
	}
	if root.Get("querySelectorAll").IsUndefined() {
		return false
	}
	all := root.Call("querySelectorAll", "*")
	for i := range all.Length() {
		if has(all.Index(i)) {
			return true
		}
	}
	return false
}

// Gone は、js.Host の一部。
func (r *realm) Gone(o any) {
	h, ok := o.(*hostValue)
	if !ok || h.target == nil {
		return
	}
	t := h.target
	t.on = 0
	if !t.weak {
		return
	}
	// リスナーも一緒に消える。ブラウザ側に残った関数が呼ばれても何もしない
	t.gone = true
	for _, id := range t.ids {
		s := r.sent[id]
		delete(r.byValue, s.v)
		delete(r.sent, id)
		delete(r.owner, id)
		s.f.Release()
	}
	delete(r.targets, refOf(t.node))
}
