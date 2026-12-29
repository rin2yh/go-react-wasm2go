// タイマー、console、Goとのやり取りの入り口。DOMなしでも使える。
const send = globalThis.__op;
// Goへ操作を1つ送る。
export let op = send;
// ページ側にすでにあるものを組み立てる間は、操作を送らない。
export const mute = (f) => { op = () => {}; try { return f(); } finally { op = send; } };

// 操作の番号。形式は docs/adr/0003-binary-ops.md、番号は go/spa/ops.go と揃える。
export const ROOT = 1, ELEMENT = 2, TEXT = 3, COMMENT = 4, DATA = 5, TEXT_CONTENT = 6, ATTR = 7, UNATTR = 8,
  PROP = 9, FLAG = 10, STYLE = 11, INSERT = 12, REMOVE = 13, FREE = 14, FOCUS = 15, LOG = 16, BIND_TEXT = 17;

const show = (x) => (x?.stack && x instanceof Error ? `${x}\n${x.stack}` : String(x));
const log = (level) => (...a) => op(LOG, 0, level, a.map(show).join(" "));
globalThis.console = { log: log("log"), info: log("info"), debug: log("debug"), warn: log("warn"), error: log("error") };

let timers = [], timerSeq = 1;
const immediates = [];
const add = (fn, ms, a, every) => { timers.push({ id: timerSeq, at: Date.now() + (+ms || 0), fn, a, every }); return timerSeq++; };
globalThis.setTimeout = (fn, ms, ...a) => add(fn, ms, a);
globalThis.setInterval = (fn, ms, ...a) => add(fn, ms, a, +ms || 0);
globalThis.clearTimeout = globalThis.clearInterval = (id) => { timers = timers.filter((t) => t.id !== id); };
globalThis.setImmediate = (fn, ...a) => { const t = { fn, a }; immediates.push(t); return t; };
globalThis.clearImmediate = (t) => { const i = immediates.indexOf(t); if (i >= 0) immediates.splice(i, 1); };

// 例外の届け先。DOMがあるときは window の error イベントになる。
export const host = { report: (e) => host.uncaught(e), uncaught: (e) => console.error(e), dispatch: () => false };
globalThis.__hostHooks = host; // conformance/harness.js が差し替える
globalThis.reportError = (e) => host.report(e);
const run = (t) => { try { t.fn(...t.a); } catch (e) { host.report(e); } };

function runTimers() {
  const now = Date.now();
  for (const t of timers.filter((t) => t.at <= now).sort((a, b) => a.at - b.at || a.id - b.id)) {
    if (!timers.includes(t)) continue;
    if (t.every === undefined) timers = timers.filter((x) => x !== t); else t.at = now + t.every;
    run(t);
  }
}

// Go → JS。空文字列はタイマーの処理だけを行う。preventDefaultされたかを返す。
globalThis.__host = (json) => {
  let prevented = false;
  if (json) {
    const d = JSON.parse(json);
    if (d.set) globalThis[d.set] = d.value; else prevented = host.dispatch(d);
  }
  runTimers();
  return prevented;
};
// microtaskを流し切るたびにブリッジから呼ばれる。仕事をしたら true。
globalThis.__macrotask = () => { const t = immediates.shift(); if (t) run(t); return !!t; };
// 次のタイマーまでのミリ秒。なければ -1。
globalThis.__next = () => (timers.length ? Math.max(0, Math.min(...timers.map((t) => t.at)) - Date.now()) : -1);
