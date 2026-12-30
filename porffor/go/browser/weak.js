// ブラウザの値を弱く持つための表。browser.goとraw.jsが使う。dropとdropFunctionは、番号の値が消えたときに呼ばれる。
(drop, dropFunction) => {
  const tags = new WeakMap(); // JSの関数を見せたもの → [番号]、オブジェクトの写し → 番号
  const owners = new WeakMap(), members = new WeakMap(); // 要素 → 組。ownersのどれかが生きている間は、組も生きている
  const groups = new Map(); // 組の番号 → { ids, ref }
  const gone = new FinalizationRegistry((n) => { const g = groups.get(n); groups.delete(n); g?.ids.forEach(drop); });
  const copied = new Map(); // 写しの番号 → WeakRef
  const copies = new FinalizationRegistry((id) => { copied.delete(id); drop(id); });
  const shown = new Map(); // 関数の番号 → 見せたもののWeakRef
  const functions = new FinalizationRegistry(({ id, ref }) => { if (shown.get(id) === ref) { shown.delete(id); dropFunction(id); } });
  const roots = new Map(); // 画面にない木の根 → 番号。使い終えたら空にする
  let last = 0;
  // 組と、そこから参照している組を、強く持ち直す。強く持つものの一覧をoutに入れる
  const restore = (g, out) => {
    for (const todo = [g]; (g = todo.pop());) {
      if (!groups.delete(g.n)) continue;
      gone.unregister(g);
      for (const o of g.owners) owners.delete(o);
      for (const o of g.objects) members.delete(o);
      out.ids.push(...g.ids); out.objects.push(...g.objects); todo.push(...g.refs);
    }
    out.left = groups.size;
    return out;
  };
  const copyOf = (v) => { const t = tags.get(v); return typeof t === "number" ? t : undefined; };
  return {
    // 表にない値が、弱く持っているものかを調べる。写しなら番号、組なら強く持ち直すものの一覧を返す
    find(v) { const g = owners.get(v) ?? members.get(v)?.deref(); return g ? restore(g, { ids: [], objects: [] }) : copyOf(v); },
    copyOf,
    functionOf: (v) => tags.get(v)?.[0],
    shown: (id) => shown.get(id)?.deref(),
    show(f, id) { const ref = new WeakRef(f); tags.set(f, [id]); shown.set(id, ref); functions.register(f, { id, ref }); return f; },
    copy(v, id) { tags.set(v, id); copied.set(id, new WeakRef(v)); copies.register(v, id); },
    roots,
    // 0: 画面にある。1以上: 画面にない木の番号。-1: 要素ではない
    tree(v) {
      let r;
      try {
        if (typeof v === "function" || v.isConnected === true) return 0;
        if (v.isConnected !== false || typeof v.getRootNode !== "function") return -1;
        r = v.getRootNode();
      } catch { return 0; } // Node.prototypeや、ほかのサイトのwindow
      let n = roots.get(r);
      if (n === undefined) { n = roots.size + 1; roots.set(r, n); }
      return n;
    },
    // すべての組を強く持ち直す。もう消えていた組の番号は、deadに入る
    restore() {
      const live = { ids: [], objects: [] }, dead = [];
      for (const [n, { ids, ref }] of [...groups]) {
        const g = ref.deref();
        if (g) restore(g, live); else if (groups.delete(n)) dead.push(...ids);
      }
      return { live, dead };
    },
    // 弱く持つ。objects[i]はidGroups[i]番の組に入り、ownerObjects[i]（写しなら、その番号のもの。後ろは、listenersの番号の関数）が生きている間はownerGroups[i]番の組が残る。edgesは、組から組への参照の並び
    weaken(ids, objects, idGroups, ownerIds, ownerObjects, listeners, ownerGroups, edges) {
      const made = new Map();
      const at = (n) => { let g = made.get(n); if (!g) made.set(n, (g = { n: ++last, ids: [], objects: [], owners: [], refs: [] })); return g; };
      ids.forEach((id, i) => { const g = at(idGroups[i]); g.ids.push(id); g.objects.push(objects[i]); });
      for (let i = 0; i < edges.length; i += 2) at(edges[i]).refs.push(at(edges[i + 1]));
      [...ownerObjects.map((o, i) => o ?? copied.get(ownerIds[i])?.deref()), ...Array.from(listeners, (id) => shown.get(id)?.deref())].forEach((o, i) => { const g = made.get(ownerGroups[i]); if (g && o) { g.owners.push(o); owners.set(o, g); } });
      for (const g of made.values()) {
        const ref = new WeakRef(g);
        for (const o of g.objects) members.set(o, ref);
        groups.set(g.n, { ids: g.ids, ref }); gone.register(g, g.n, g);
      }
      return groups.size;
    },
  };
}
