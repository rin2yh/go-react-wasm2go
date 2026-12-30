// Goに変換する前のwasmを、ブラウザで直接動かす。不具合がwasm2goの前か後かを切り分けるために使う。browser/browser.goと同じ働きをする。
startRaw = async (url) => {
  let x;
  const values = [window], ids = new Map([[window, 0]]), free = [];
  const table = weak((n) => { free.push(n); x.drop(0, n); }, (g) => x.drop(1, g));
  const view = () => new DataView(x.memory.buffer), at = (i) => x.buf() + 16 * i;
  const put = (i, t, n, v) => { const d = view(), o = at(i); d.setUint32(o, t, true); d.setUint32(o + 4, n, true); d.setFloat64(o + 8, v, true); };
  const restore = (g) => g.ids.forEach((n, i) => { values[n] = g.objects[i]; ids.set(g.objects[i], n); });
  const id = (v) => {
    const k = ids.get(v);
    if (k !== undefined) return k;
    const t = table.find(v);
    if (typeof t === "number") return t;
    if (t) { restore(t); const n = ids.get(v) ?? table.copyOf(v); if (n !== undefined) return n; }
    const n = free.pop() ?? values.length;
    values[n] = v; ids.set(v, n);
    return n;
  };
  const release = (n) => { if (values[n] === undefined) return; ids.delete(values[n]); values[n] = undefined; free.push(n); };
  const read = (i) => {
    const d = view(), o = at(i), t = d.getUint32(o, true), n = d.getUint32(o + 4, true), v = d.getFloat64(o + 8, true);
    if (t === 4) { let s = ""; const b = new Uint8Array(x.memory.buffer, v, n); for (let j = 0; j < n; j += 4096) s += String.fromCharCode(...b.subarray(j, j + 4096)); return s; }
    if (t === 11) return BigInt(decode.decode(new Uint8Array(x.memory.buffer, v, n)));
    if (t === 5) { let s = ""; const b = new Uint16Array(x.memory.buffer.slice(v, v + n * 2)); for (let j = 0; j < n; j += 4096) s += String.fromCharCode(...b.subarray(j, j + 4096)); return s; }
    return t === 0 ? undefined : t === 1 ? null : t === 2 ? v !== 0 : t === 3 ? v : t === 8 ? guest(v) : values[v];
  };
  const write = (i, v) => {
    const y = typeof v;
    if (v === null) put(i, 1, 0, 0);
    else if (y === "boolean") put(i, 2, 0, +v);
    else if (y === "number") put(i, 3, 0, v);
    else if (y === "string") { const p = x.alloc(v.length * 2 || 1) >>> 0, u = new Uint16Array(v.length); for (let j = 0; j < u.length; j++) u[j] = v.charCodeAt(j); new Uint8Array(x.memory.buffer).set(new Uint8Array(u.buffer), p); put(i, 5, v.length, p); }
    else if (y === "function") { const g = ids.has(v) ? undefined : table.functionOf(v); g === undefined ? put(i, 7, 0, id(v)) : put(i, 8, 0, g); }
    else if (y === "object") put(i, v instanceof Array ? 10 : 6, 0, id(v));
    else put(i, 0, 0, 0);
  };
  const guest = (g) => {
    return table.shown(g) ?? table.show(function (...a) { const t = table.find(table.shown(g)); if (t) restore(t); return enter(g, this, a); }, g);
  };
  const enter = (g, self, a) => { last = now(); write(0, self); a.forEach((v, i) => write(i + 1, v)); x.call(g, a.length + 1); last = now(); return read(0); };
  const now = performance.now.bind(performance), decode = new TextDecoder(), { get, set, has, deleteProperty, apply, construct } = Reflect;
  const run = (c, a) => {
    switch (c) {
      case 16: { const n = view().getFloat64(at(0) + 8, true); release(n); return; }
      case 98: case 99: if (globalThis.TRACE) { Error.stackTraceLimit = 25; log("THROW " + new Error().stack.split("\n").slice(3).map((l) => l.trim().replace(/\(?http.*/, "").replace("at a.wasm.", "")).join(" < ")); } return;
      case 1: return a[0][a[1]];
      case 2: a[0][a[1]] = a[2]; return;
      case 3: return has(a[0], a[1]);
      case 4: return deleteProperty(a[0], a[1]);
      case 5: return apply(a[0], a[1], a.slice(2));
      case 6: return construct(a[0], a.slice(2));
      case 8: return {};
      case 9: return [];
      case 10: return a[0] instanceof a[1];
      case 11: { const e = new (typeof window[a[0]] === "function" ? window[a[0]] : Error)(a[1]); e.stack = a[2]; if (e.name !== a[0]) e.name = a[0]; return e; }
    }
  };
  // 使い終えたものの解放（entry.c）
  const list = (i) => { const d = view(), o = at(i * 2); return new Int32Array(x.memory.buffer, d.getFloat64(o + 8, true), d.getFloat64(o + 24, true)); };
  const sweep = (c) => {
    const a = list(0);
    if (c === 12) a.forEach(release);
    if (c === 13) for (const n of a) { table.copy(values[n], n); ids.delete(values[n]); values[n] = undefined; }
    if (c === 14) {
      const { live, dead } = table.restore();
      restore(live);
      for (const n of dead) { free.push(n); if (n < a.length) a[n] = -3; }
      a.forEach((t, n) => { if (t === -2) release(n); if (t === 0) a[n] = table.tree(values[n]); });
      table.roots.clear();
    }
    if (c === 15) {
      const of = (l) => Array.from(l, (n) => values[n]);
      table.weaken([...a], of(a), list(1), list(2), of(list(2)), list(4), [...list(3), ...list(5)], list(6));
      for (const n of a) { ids.delete(values[n]); values[n] = undefined; }
    }
  };
  const wasi = {
    fd_write(fd, iov, k, o) { let t = 0, s = ""; for (let i = 0; i < k; i++) { const p = view().getUint32(iov + 8 * i, true), l = view().getUint32(iov + 8 * i + 4, true); s += decode.decode(new Uint8Array(x.memory.buffer, p, l)); t += l; } view().setUint32(o, t, true); log("panic: " + s); return 0; },
    clock_time_get(_, __, p) { view().setBigUint64(p, BigInt(Math.round((performance.timeOrigin + now()) * 1e6)), true); return 0; },
    proc_exit(c) { throw new Error("exit " + c); },
    random_get(p, l) { crypto.getRandomValues(new Uint8Array(x.memory.buffer, p, l)); return 0; },
  };
  const log = console.log.bind(console);
  const m = await WebAssembly.compileStreaming(fetch(url)), imports = { host: { unwind: () => 0, op(c, n) { if (c >= 12 && c <= 15) return sweep(c); const a = []; for (let i = 0; i < n; i++) a.push(read(i)); try { write(0, run(c, a)); } catch (e) { put(0, 9, 0, id(e)); } } }, wasi_snapshot_preview1: {} };
  for (const i of WebAssembly.Module.imports(m)) if (i.module !== "host") imports[i.module][i.name] = wasi[i.name] ?? ((...a) => { if (/sizes/.test(i.name)) for (const p of a) view().setUint32(p, 0, true); return /environ|args/.test(i.name) ? 0 : 8; });
  x = (await WebAssembly.instantiate(m, imports)).exports;
  document.querySelectorAll("script").forEach((s) => s.remove());
  x._initialize?.(); x.init();
  guest(-1)();
};
