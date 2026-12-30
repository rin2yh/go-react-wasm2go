// jestの代わり。モジュールの管理と、describe / it の実行を受け持つ。
(() => {
  const { expect } = __vendor.expect();
  const { ModuleMocker } = __vendor["jest-mock"]();
  const { LegacyFakeTimers } = __vendor["@jest/fake-timers"]();
  const { format, plugins } = __vendor["pretty-format"]();
  const real = __real;
  const send = (kind, data) => globalThis.__send(kind, JSON.stringify(data));

  // ---- モジュール ----
  let registry = new Map(), mocked = new Map();
  const factories = new Map(), plain = new Map();
  const vendorCache = new Map();
  const chalk = new Proxy(function (...a) { return a.join(" "); }, { get: (t, k) => (k === "supportsColor" || typeof k === "symbol" ? false : chalk) });
  // jsdomの代わり。documentを1つ作るたびに、本物のiframeを1つ使う。流し込まれた<script>はブラウザが実行する。
  const page = __page("document"), Parser = __page("DOMParser"); // Nodeの環境のテストからも使えるように、外側から取る
  let frames = []; // 動いているテストが作ったもの。終わったら外す
  class JSDOM {
    constructor(html = "", { runScripts } = {}) {
      const frame = page.createElement("iframe"), inert = runScripts !== "dangerously"; // 中の<script>は動かさない
      if (inert) frame.setAttribute("sandbox", "allow-same-origin");
      page.documentElement.appendChild(frame);
      frames.push(frame);
      this.window = frame.contentWindow;
      const { document: doc, reportError } = this.window;
      // jestの中のjsdomは、documentのタイマーもjestの偽タイマーで動かす
      for (const k of ["setTimeout", "setInterval"]) this.window[k] = (f, ms, ...a) => globalThis[k](() => { try { f(...a); } catch (e) { reportError(e); } }, ms);
      for (const k of ["clearTimeout", "clearInterval"]) this.window[k] = (id) => globalThis[k](id);
      doc.startViewTransition = undefined; // jsdomにはない
      // 解析を先に済ませてから移し、<script>を順に入れ直して動かす。documentに直接書くと、CSSの読み込みを待って解析が止まる。
      const parsed = new Parser().parseFromString(html, "text/html");
      doc.open(); if (parsed.doctype) doc.write("<!DOCTYPE html>"); doc.close();
      doc.replaceChildren();
      for (const n of [...parsed.childNodes]) doc.appendChild(n);
      if (inert) return;
      for (const old of [...doc.querySelectorAll("script")]) {
        const s = doc.createElement("script");
        for (const { name, value } of [...old.attributes]) s.setAttribute(name, value);
        s.textContent = old.textContent;
        old.replaceWith(s);
      }
    }
  }
  const node = { chalk, ansi: {} };
  function resolve(from, spec) {
    const name = spec.replace(/^node:/, "");
    if (__vendor[name] || node[name] || /^(fs|path|util|os|worker_threads|child_process|async_hooks|stream|events|crypto|url|jsdom)$/.test(name)) return "npm:" + name;
    let id = spec.startsWith("/react/") ? spec.slice(7) : spec.startsWith(".") ? __shims("path").join(from, "..", spec) : "packages/" + spec;
    for (const x of [id, id + ".js", id + ".json", id + "/index.js"]) if (__modules.has(x)) return x;
    return "missing:" + spec;
  }
  function loadNpm(name) {
    if (name === "jsdom") return { JSDOM }; // ReactJSDOM.jsが書き換えるので、毎回新しいものを渡す
    if (!vendorCache.has(name)) vendorCache.set(name, node[name] ?? (__vendor[name] ? __vendor[name]() : __shims(name)));
    return vendorCache.get(name);
  }
  function actual(id) {
    if (id.startsWith("npm:")) return loadNpm(id.slice(4));
    if (id.startsWith("missing:")) throw Object.assign(new Error(`Cannot find module '${id.slice(8)}'`), { code: "MODULE_NOT_FOUND" });
    let m = registry.get(id);
    if (!m) {
      registry.set(id, (m = { exports: {}, id }));
      const require = (spec) => load(resolve(id, spec));
      require.resolve = (spec) => { const r = resolve(id, spec); return r.startsWith("npm:") ? r.slice(4) : "/react/" + r; };
      require.requireActual = (spec) => actual(resolve(id, spec));
      try { __modules.get(id).call(m.exports, m, m.exports, require, jestFor(id), "/react/" + id, "/react/" + id.slice(0, id.lastIndexOf("/"))); }
      catch (e) { registry.delete(id); throw e; }
      patch[id]?.(m.exports);
    }
    return m.exports;
  }
  function load(id) {
    if (!factories.has(id)) return actual(id);
    if (!mocked.has(id)) mocked.set(id, factories.get(id)());
    return mocked.get(id);
  }
  // jsdomの内部に依存する部品を、ユーザー操作と同じ経路で送るものに差し替える。
  // isTrustedなイベントでは、リスナーを1つ呼ぶたびにmicrotaskが流れる。
  const userEvent = async (node, type) => {
    if (!node.isConnected) return;
    __asUser(() => node.dispatchEvent(new Event(type, { bubbles: true })));
  };
  const replace = { "packages/internal-test-utils/simulateBrowserEventDispatch.js": () => ({ __esModule: true, default: null }) };
  const patch = {
    "packages/internal-test-utils/ReactInternalTestUtils.js": (e) => { e.simulateEventDispatch = userEvent; },
    // 流し込んだ<script>のmicrotaskはブラウザ側にあり、変換したJSのmicrotaskとは別に流れる。先に進む前に流し切る。
    "packages/react-dom/src/test-utils/FizzTestUtils.js": (e) => {
      const insert = e.insertNodesAndExecuteScripts;
      e.insertNodesAndExecuteScripts = async (...a) => { await insert(...a); await new Promise((ok) => real.setImmediate(ok)); };
    },
  };
  globalThis.__requireReact = (spec) => load(resolve("", spec));
  globalThis.__define = (id, f) => __modules.set(id, replace[id] ? (m) => { m.exports = replace[id](); } : f);

  const { AbortController, AbortSignal } = loadNpm("abortcontroller-polyfill/dist/cjs-ponyfill");
  globalThis.AbortController ??= AbortController;
  globalThis.AbortSignal ??= AbortSignal;

  // ---- jest オブジェクト ----
  // jest-mockは、名前のあるモックを new Function で作る。文字列をコードとして動かせないときは、同じ働きの関数を返す
  const NamedFunction = function (arg, body) {
    try { return new Function(arg, body); } catch {}
    const [, name, bound] = /^return function (\S+)\(\) \{.*\}(\.bind\(null\))?$/.exec(body);
    return (mockConstructor) => {
      const f = function () { return mockConstructor.apply(this, arguments); };
      Object.defineProperty(f, "name", { value: name, configurable: true });
      return bound ? f.bind(null) : f;
    };
  };
  NamedFunction.prototype = Function.prototype;
  const mocker = new ModuleMocker({ Array, Object, RegExp, Symbol, Promise, Function: NamedFunction });
  const makeTimers = () => new LegacyFakeTimers({
    config: { rootDir: "/react", testMatch: [] }, global: globalThis, moduleMocker: mocker, timerConfig: { idToRef: (id) => id, refToId: (ref) => ref },
  });
  let timers = makeTimers();
  const jestBase = {
    fn: mocker.fn.bind(mocker), spyOn: mocker.spyOn.bind(mocker), isMockFunction: mocker.isMockFunction.bind(mocker),
    restoreAllMocks: () => mocker.restoreAllMocks(), clearAllMocks: () => mocker.clearAllMocks(), resetAllMocks: () => mocker.resetAllMocks(),
    resetModules() { registry = new Map(); mocked = new Map(); return this; },
    isolateModules(f) { const a = registry, b = mocked; registry = new Map(); mocked = new Map(); try { f(); } finally { registry = a; mocked = b; } return this; },
    useFakeTimers() { timers.useFakeTimers(); return this; }, useRealTimers() { timers.useRealTimers(); return this; },
    isEnvironmentTornDown: () => false, setTimeout() { return this; }, now: () => Date.now(),
  };
  for (const k of ["runAllTimers", "runAllTicks", "runAllImmediates", "runOnlyPendingTimers", "advanceTimersByTime", "clearAllTimers", "getTimerCount", "advanceTimersToNextTimer"])
    jestBase[k] = (...a) => timers[k](...a);
  const jestFor = (from) => Object.assign(Object.create(jestBase), {
    mock(spec, f) { const id = resolve(from, spec); factories.set(id, f ?? (() => mocker.generateFromMetadata(mocker.getMetadata(actual(id))))); mocked.delete(id); return this; },
    unmock(spec) { factories.delete(resolve(from, spec)); return this; },
    requireActual: (spec) => actual(resolve(from, spec)),
    requireMock: (spec) => load(resolve(from, spec)),
  });
  jestBase.doMock = function (...a) { return this.mock(...a); };
  jestBase.dontMock = function (...a) { return this.unmock(...a); };
  globalThis.jest = jestFor("packages/x");

  // ---- expect ----
  const strip = (s) => {
    const lines = s.split("\n");
    if (lines.length < 2 || lines[0].trim() || lines.at(-1).trim()) return s;
    const pad = /^\s*/.exec(lines[1])[0];
    return lines.slice(1, -1).map((l) => (l.startsWith(pad) ? l.slice(pad.length) : l)).join("\n");
  };
  const show = (v) => (typeof v === "string" ? v : format(v, { escapeRegex: true, indent: 2, printFunctionName: false, escapeString: false, printBasicPrototype: false,
    plugins: [plugins.ReactElement, plugins.DOMElement, plugins.Immutable, plugins.AsymmetricMatcher] }));
  const snapshot = (got, want) => {
    const g = got.trim(), w = strip(want).trim();
    return { pass: g === w || `"${g}"` === w, message: () => `snapshot\nwant:\n${w}\ngot:\n${g}` };
  };
  expect.extend({
    toMatchInlineSnapshot: (v, a, b) => snapshot(show(v), b ?? a),
    toThrowErrorMatchingInlineSnapshot(f, want) {
      let e = f;
      if (typeof f === "function") { try { f(); return { pass: false, message: () => "例外が投げられなかった" }; } catch (x) { e = x; } }
      return snapshot(e.message, want);
    },
  });
  globalThis.expect = expect;

  // ---- describe / it ----
  const top = { name: "", kids: [], before: [], after: [], beforeAll: [], afterAll: [], mode: "" };
  let cur = top, focused = false;
  const each = (f) => (rows, ...tpl) => (name, fn) => {
    if (rows.raw) { const keys = rows[0].trim().split(/\s*\|\s*/), out = []; for (let i = 0; i < tpl.length; i += keys.length) out.push(Object.fromEntries(keys.map((k, j) => [k, tpl[i + j]]))); rows = out; }
    rows.forEach((r, i) => { const a = Array.isArray(r) ? r : [r]; f(__shims("util").format(name.replace(/%#/g, i), ...a.slice(0, (name.match(/%[sdifjop]/g) ?? []).length)), () => fn(...a)); });
  };
  const variants = (make) => {
    const f = make("");
    f.skip = make("skip"); f.only = make("only"); f.each = each(f); f.skip.each = each(f.skip); f.only.each = each(f.only);
    f.todo = (name) => f.skip(name, () => {});
    return f;
  };
  globalThis.describe = variants((mode) => (name, fn) => {
    const d = { name, kids: [], before: [], after: [], beforeAll: [], afterAll: [], mode, parent: cur };
    if (mode === "only") focused = true;
    cur.kids.push(d);
    cur = d;
    try { fn(); } finally { cur = d.parent; }
  });
  globalThis.it = globalThis.test = variants((mode) => (name, fn) => {
    if (mode === "only") focused = true;
    cur.kids.push({ name, fn, mode, parent: cur, test: true });
  });
  globalThis.xit = globalThis.xtest = it.skip;
  globalThis.fit = it.only;
  globalThis.xdescribe = describe.skip;
  globalThis.beforeEach = (f) => cur.before.push(f);
  globalThis.afterEach = (f) => cur.after.unshift(f);
  globalThis.beforeAll = (f) => cur.beforeAll.push(f);
  globalThis.afterAll = (f) => cur.afterAll.push(f);

  let uncaught = [], stall = null;
  const call = (f) => new Promise((ok, ng) => {
    stall = () => ng(new Error("終わらない: 待っているPromiseを解決する仕事が残っていない"));
    const done = (e) => (e ? ng(e) : ok());
    done.fail = ng;
    if (f.length > 0) f(done); else Promise.resolve(f()).then(() => ok(), ng);
  });
  const text = (e) => { try { return `${e?.name ?? ""}: ${e?.message ?? e}\n${e?.stack ?? ""}`.slice(0, 3000); } catch { return "不明な例外"; } };
  // 誰も捕まえなかった例外は、jestと同じくテストの失敗にする。
  let errorListeners = 0; // テスト側がwindowのerrorを監視している間は、失敗にしない
  if (globalThis.window) {
    const main = window, { addEventListener: add, removeEventListener: remove } = window;
    window.addEventListener = (type, ...a) => { if (type === "error") errorListeners++; add(type, ...a); };
    window.removeEventListener = (type, ...a) => { if (type === "error") errorListeners--; remove(type, ...a); };
    globalThis.reportError = (e) => {
      const ev = new ErrorEvent("error", { error: e, message: String(e?.message ?? e), cancelable: true });
      window.dispatchEvent(ev);
      if (ev.defaultPrevented) return;
      console.error(e); // jsdomと同じ
      if (window === main && !errorListeners) uncaught.push(e); // テストが作ったwindowのエラーは、jestも失敗にしない
    };
  } else {
    globalThis.__uncaught = (e) => { if (!process.emit("uncaughtException", e)) uncaught.push(e); };
  }

  async function runTest(t, path) {
    const id = [...path, t.name].join(" › ");
    const chain = [];
    for (let d = t.parent; d; d = d.parent) chain.unshift(d);
    const off = t.mode === "skip" || chain.some((d) => d.mode === "skip") || (focused && t.mode !== "only" && !chain.some((d) => d.mode === "only"));
    if (off) return send("result", { id, status: "skip" });
    if (__page("skipTests")?.includes(id)) return send("result", { id, status: "fail", error: "時間切れ" });
    send("start", { id });
    let error;
    const attempt = async (f) => { try { await call(f); } catch (e) { error ??= { e }; } };
    uncaught = []; frames = [];
    for (const d of chain) for (const f of d.before) if (!error) await attempt(f);
    if (!error) await attempt(t.fn);
    for (const d of [...chain].reverse()) for (const f of d.after) await attempt(f);
    for (const f of frames) f.remove();
    if (uncaught.length) error ??= { e: uncaught[0] };
    send("result", error ? { id, status: "fail", error: text(error.e) } : { id, status: "pass" });
  }
  async function runAll(d, path) {
    for (const f of d.beforeAll) await call(f);
    for (const k of d.kids) if (k.test) await runTest(k, path); else await runAll(k, [...path, k.name]);
    for (const f of d.afterAll) await call(f);
  }
  // 何も起きなくなったら、外から呼ばれる
  __page("stall", () => { const f = stall; stall = null; f?.(); });

  globalThis.__runTests = async (id) => {
    try {
      for (const f of ["setupEnvironment", "setupHostConfigs"]) actual(`scripts/jest/${f}.js`);
      timers.useFakeTimers();
      actual("scripts/jest/setupTests.js");
      actual(id);
      await runAll(top, []);
      send("done", {});
    } catch (e) { send("done", { error: text(e) }); }
  };
})();
