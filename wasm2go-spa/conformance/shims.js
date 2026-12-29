// Nodeの標準モジュールとprocessの、テストに必要な分だけの代替。
globalThis.global = globalThis;
globalThis.__page = globalThis.__page ?? ((w) => (k, v) => (v === undefined ? w[k] : void Reflect.set(w, k, v)))(Object.getPrototypeOf(globalThis)); // 外側のページとのやり取り
{
  // setImmediateはブラウザにない。タイマーより先に動くものをMessageChannelで作る。
  const { port1, port2 } = new MessageChannel(), queue = [];
  port1.onmessage = () => { const t = queue.shift(); if (t && !t.off) t.f(...t.a); };
  globalThis.setImmediate = (f, ...a) => { const t = { f, a }; queue.push(t); port2.postMessage(0); return t; };
  globalThis.clearImmediate = (t) => { if (t) t.off = true; };
}
if (!globalThis.__scope) {
  // テストが差し替えたタイマーを、流し込まれた<script>も使う。-plainではwindowが同じなので要らない
  for (const k of ["setTimeout", "clearTimeout"]) { globalThis[k] = window[k]; __page(k, (...a) => globalThis[k](...a)); }
  Object.defineProperty(globalThis, "requestAnimationFrame", { configurable: true, get: () => __page("requestAnimationFrame"), set: (f) => __page("requestAnimationFrame", f) });
}
if (globalThis.__node) {
  // Nodeの環境。ブラウザのものは見えないようにし、タイマーとconsoleだけを残す。
  const w = window, keep = {}, perf = w.performance, log = w.console;
  for (const k of ["setTimeout", "clearTimeout", "setInterval", "clearInterval"]) { const f = w[k]; keep[k] = (...a) => f(...a); }
  keep.console = Object.fromEntries(["log", "info", "debug", "warn", "error"].map((k) => [k, (...a) => log[k](...a.map(String))]));
  keep.performance = { now: () => perf.now() };
  Object.setPrototypeOf(globalThis, Object.prototype);
  delete globalThis.window; delete globalThis.self; delete globalThis.requestAnimationFrame;
  Object.assign(globalThis, keep);
}
globalThis.__vendor = {};
globalThis.process = {
  env: { NODE_ENV: "production", RELEASE_CHANNEL: "stable" }, argv: [], platform: "linux", version: "v22.0.0", versions: { node: "22.0.0" },
  cwd: () => "/react", listeners_: [], nextTick: (f, ...a) => queueMicrotask(() => f(...a)), stdout: { isTTY: false, write() {} }, stderr: { isTTY: false, write() {} },
  on(type, f) { this.listeners_.push({ type, f }); return this; },
  off(type, f) { this.listeners_ = this.listeners_.filter((x) => x.type !== type || x.f !== f); return this; },
  emit(type, ...a) { const l = this.listeners_.filter((x) => x.type === type); l.forEach((x) => x.f(...a)); return l.length > 0; },
  emitWarning() {},
};
process.removeListener = process.off;
{
  const p = globalThis.performance, now = () => p.now();
  Object.defineProperty(globalThis, "performance", { configurable: true, writable: true, value: { now, get timeOrigin() { return 0; }, mark() {}, measure() {}, clearMarks() {}, clearMeasures() {}, getEntriesByType: () => [] } });
}
class Bytes extends Uint8Array { toString() { return new TextDecoder().decode(this); } }
globalThis.Buffer = { byteLength: (s) => (typeof s === "string" ? new TextEncoder().encode(s) : s).byteLength, from: (s) => new Bytes(typeof s === "string" ? new TextEncoder().encode(s) : s), concat: (l) => Buffer.from(l.map((b) => new TextDecoder().decode(b)).join("")), isBuffer: () => false };
// QuickJSにないWeb API。UTF-8のみ。
globalThis.TextEncoder = class {
  encode(s = "") { const e = unescape(encodeURIComponent(String(s).toWellFormed())); const b = new Uint8Array(e.length); for (let i = 0; i < e.length; i++) b[i] = e.charCodeAt(i); return b; }
  encodeInto(s, dst) { const b = this.encode(s).subarray(0, dst.length); dst.set(b); return { read: s.length, written: b.length }; }
};
globalThis.TextDecoder = class {
  constructor() { this.rest = []; }
  decode(b, o) {
    const u = [...this.rest, ...(b ? new Uint8Array(b.buffer ?? b, b.byteOffset ?? 0, b.byteLength) : [])];
    let cut = u.length;
    if (o?.stream) for (let i = 1; i <= 3 && i <= u.length; i++) { const c = u[u.length - i]; if (c >= 0xc0) { if ((c >= 0xf0 ? 4 : c >= 0xe0 ? 3 : 2) > i) cut = u.length - i; break; } if (c < 0x80) break; }
    this.rest = u.slice(cut);
    let s = "";
    for (let i = 0; i < cut; ) { const c = u[i], n = c < 0x80 ? 1 : c >= 0xf0 ? 4 : c >= 0xe0 ? 3 : 2; let p = n === 1 ? c : c & (0xff >> (n + 1)); for (let j = 1; j < n; j++) p = (p << 6) | (u[i + j] & 0x3f); s += String.fromCodePoint(p); i += n; }
    return s;
  }
};
globalThis.__shims = (() => {
  const norm = (p) => {
    const out = [];
    for (const s of p.split("/")) if (s === "..") out.pop(); else if (s && s !== ".") out.push(s);
    return (p.startsWith("/") ? "/" : "") + out.join("/");
  };
  const path = {
    sep: "/", join: (...a) => norm(a.filter(Boolean).join("/")), normalize: norm,
    resolve: (...a) => { let p = ""; for (const s of a.reverse()) { p = p ? s + "/" + p : s; if (s.startsWith("/")) break; } return norm(p.startsWith("/") ? p : "/react/" + p); },
    dirname: (p) => p.slice(0, Math.max(p.lastIndexOf("/"), 0)) || "/", basename: (p, e = "") => { p = p.slice(p.lastIndexOf("/") + 1); return e && p.endsWith(e) ? p.slice(0, -e.length) : p; },
    extname: (p) => /\.[^./]*$/.exec(p)?.[0] ?? "", relative: (_, b) => b, isAbsolute: (p) => p.startsWith("/"),
  };
  path.posix = path;
  const inspect = (v) => (typeof v === "string" ? v : __vendor["pretty-format"]().format(v));
  const util = {
    inspect, inherits: (C, B) => Object.setPrototypeOf(C.prototype, B.prototype), promisify: (f) => f, deprecate: (f) => f, types: {}, TextEncoder: class {}, TextDecoder: class {},
    format(f, ...a) {
      if (typeof f !== "string") return [f, ...a].map(inspect).join(" ");
      let i = 0;
      const s = f.replace(/%([sdifoOjc%])/g, (m, c) => {
        if (c === "%") return "%";
        if (i >= a.length) return m;
        const v = a[i++];
        return c === "s" ? (typeof v === "object" && v !== null && !(v instanceof Error) ? inspect(v) : String(v)) : c === "c" ? "" : c === "d" ? String(+v) : c === "i" ? String(parseInt(v)) : c === "f" ? String(parseFloat(v)) : c === "j" ? JSON.stringify(v) : inspect(v);
      });
      return [s, ...a.slice(i).map(inspect)].join(" ");
    },
  };
  const missing = (name) => new Proxy(function () {}, {
    get: (_, k) => k === "__esModule" || typeof k === "symbol" ? undefined : k === "prototype" ? {} : missing(`${name}.${String(k)}`),
    apply() { throw new Error(`${name} は使えない`); }, construct() { throw new Error(`${name} は使えない`); },
  });
  const exists = (p) => __modules.has(p.replace(/^\/react\//, ""));
  class EventEmitter {
    on(t, f) { ((this.on_ ??= {})[t] ??= []).push(f); return this; }
    once(t, f) { const g = (...a) => { this.off(t, g); f.apply(this, a); }; return this.on(t, g); }
    off(t, f) { const l = this.on_?.[t]; if (l) this.on_[t] = l.filter((x) => x !== f); return this; }
    emit(t, ...a) { const l = this.on_?.[t] ?? []; l.forEach((f) => f.apply(this, a)); return l.length > 0; }
  }
  Object.assign(EventEmitter.prototype, { addListener: EventEmitter.prototype.on, removeListener: EventEmitter.prototype.off });
  const later = (f) => __real.setImmediate(f);
  // 書き込みを1つずつ _write に渡すだけのストリーム。流量制御はしない。
  class Writable extends EventEmitter {
    constructor(options) { super(); this.options = options; this.destroyed = this.writableEnded = false; if (options?.write) this._write = options.write; }
    write(chunk, enc) { if (this.destroyed) return false; this._write(typeof chunk === "string" ? chunk : toText(chunk), enc ?? "utf8", (e) => { if (e) this.destroy(e); }); return true; }
    end(chunk) { if (chunk != null) this.write(chunk); this.writableEnded = true; this._final?.(() => {}); later(() => { this.emit("finish"); this.emit("close"); }); return this; }
    destroy(e) { if (this.destroyed) return this; this.destroyed = true; later(() => { if (e) this.emit("error", e); this.emit("close"); }); return this; }
    cork() {} uncork() {}
  }
  class PassThrough extends Writable {
    constructor(o) { super(o); this.q_ = []; }
    setEncoding() { return this; }
    _write(c, _, done) { if (this.on_?.data?.length) this.emit("data", c); else this.q_.push(c); done(); }
    on(t, f) { super.on(t, f); if (t === "data") { const q = this.q_; this.q_ = []; q.forEach((c) => this.emit("data", c)); } return this; }
    end(c) { super.end(c); later(() => this.emit("end")); return this; }
    pipe(d) { this.on("data", (c) => d.write(c)); this.on("end", () => d.end()); return d; }
    async *[Symbol.asyncIterator]() { const q = []; let wake, end = false; this.on("data", (c) => { q.push(c); wake?.(); }); this.on("end", () => { end = true; wake?.(); }); for (;;) { while (q.length) yield q.shift(); if (end) return; await new Promise((r) => { wake = r; }); } }
  }
  // read() は、読み手が付いてから1回だけ呼ぶ。流量制御はしない。
  class Readable extends PassThrough {
    on(t, f) { super.on(t, f); if (t === "data" && !this.reading) { this.reading = true; later(() => this.options?.read?.call(this)); } return this; }
    push(c) { if (c === null) this.end(); else this.write(c); return true; }
  }
  const toText = (b) => new TextDecoder().decode(b);
  util.TextEncoder = TextEncoder; util.TextDecoder = TextDecoder;
  const Stream = Object.assign(class extends EventEmitter {}, { Writable, PassThrough, Readable, Duplex: PassThrough, Transform: PassThrough, Stream: EventEmitter });
  const table = {
    stream: Stream, events: Object.assign(EventEmitter, { EventEmitter }),
    async_hooks: { AsyncLocalStorage: class { run(s, f, ...a) { const p = this.s; this.s = s; try { return f(...a); } finally { this.s = p; } } getStore() { return this.s; } enterWith(s) { this.s = s; } },
      createHook: () => ({ enable() {}, disable() {} }), executionAsyncId: () => 0 },
    path, util, process,
    fs: { existsSync: exists, statSync(p) { if (!exists(p)) throw Object.assign(new Error("ENOENT: " + p), { code: "ENOENT" }); return {}; } },
    tty: { isatty: () => false },
    url: { fileURLToPath: (u) => String(u).replace(/^file:\/\//, "") },
    module: { builtinModules: [], createRequire: () => () => ({}) },
    os: { EOL: "\n", platform: () => "linux", tmpdir: () => "/tmp", homedir: () => "/", cpus: () => [] },
    worker_threads: { MessageChannel: class {
      constructor() { const port1 = { onmessage: null, close() {} }; this.port1 = port1; this.port2 = { postMessage: (data) => __real.setImmediate(() => port1.onmessage?.({ data })), close() {} }; }
    } },
  };
  return (name) => table[name] ?? missing(name);
})();
globalThis.__modules = new Map();
globalThis.__real = { setTimeout, clearTimeout, setImmediate };
globalThis.DOMRect ??= class { constructor(x = 0, y = 0, width = 0, height = 0) { Object.assign(this, { x, y, width, height, left: x, top: y, right: x + width, bottom: y + height }); } };
