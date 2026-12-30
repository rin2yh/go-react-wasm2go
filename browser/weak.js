(drop, dropFunction) => {
  const tags = new WeakMap();
  const owners = new WeakMap(), members = new WeakMap();
  const groups = new Map();
  const gone = new FinalizationRegistry((n) => { const g = groups.get(n); groups.delete(n); g?.ids.forEach(drop); });
  const copied = new Map();
  const copies = new FinalizationRegistry((id) => { copied.delete(id); drop(id); });
  const shown = new Map();
  const functions = new FinalizationRegistry(({ id, ref }) => { if (shown.get(id) === ref) { shown.delete(id); dropFunction(id); } });
  const roots = new Map();
  let last = 0;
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
    find(v) { const g = owners.get(v) ?? members.get(v)?.deref(); return g ? restore(g, { ids: [], objects: [] }) : copyOf(v); },
    copyOf,
    functionOf: (v) => tags.get(v)?.[0],
    shown: (id) => shown.get(id)?.deref(),
    show(f, id) { const ref = new WeakRef(f); tags.set(f, [id]); shown.set(id, ref); functions.register(f, { id, ref }); return f; },
    copy(v, id) { tags.set(v, id); copied.set(id, new WeakRef(v)); copies.register(v, id); },
    roots,
    tree(v) {
      let r;
      try {
        if (typeof v === "function" || v.isConnected === true) return 0;
        if (v.isConnected !== false || typeof v.getRootNode !== "function") return -1;
        r = v.getRootNode();
      } catch { return 0; }
      let n = roots.get(r);
      if (n === undefined) { n = roots.size + 1; roots.set(r, n); }
      return n;
    },
    restore() {
      const live = { ids: [], objects: [] }, dead = [];
      for (const [n, { ids, ref }] of [...groups]) {
        const g = ref.deref();
        if (g) restore(g, live); else if (groups.delete(n)) dead.push(...ids);
      }
      return { live, dead };
    },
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
