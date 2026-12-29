// QuickJSの中に置く小さなDOM。変更はすべて ops に積み、Go側が本物のDOMへ反映する。
let ops = [];
const nodes = new Map();
let seq = 1;

class EventTarget {
  #l = [];
  addEventListener(type, fn, opt) {
    const capture = typeof opt === "boolean" ? opt : !!opt?.capture;
    this.#l.push({ type, fn, capture });
  }
  removeEventListener(type, fn, opt) {
    const capture = typeof opt === "boolean" ? opt : !!opt?.capture;
    this.#l = this.#l.filter((x) => !(x.type === type && x.fn === fn && x.capture === capture));
  }
  _fire(ev, capture) {
    for (const x of [...this.#l]) {
      if (x.type !== ev.type || x.capture !== capture) continue;
      ev.currentTarget = this;
      typeof x.fn === "function" ? x.fn.call(this, ev) : x.fn.handleEvent(ev);
    }
  }
}

class Node extends EventTarget {
  constructor(type, name) {
    super();
    this.nodeType = type;
    this.nodeName = name;
    this.parentNode = null;
    this.childNodes = [];
    this.id_ = seq++;
    nodes.set(this.id_, this);
  }
  get ownerDocument() { return document; }
  get firstChild() { return this.childNodes[0] ?? null; }
  get lastChild() { return this.childNodes.at(-1) ?? null; }
  get nextSibling() { const c = this.parentNode?.childNodes; return c ? c[c.indexOf(this) + 1] ?? null : null; }
  get previousSibling() { const c = this.parentNode?.childNodes; return c ? c[c.indexOf(this) - 1] ?? null : null; }
  get parentElement() { return this.parentNode?.nodeType === 1 ? this.parentNode : null; }
  contains(n) { for (; n; n = n.parentNode) if (n === this) return true; return false; }
  _detach() {
    const c = this.parentNode?.childNodes;
    if (c) c.splice(c.indexOf(this), 1);
    this.parentNode = null;
  }
  insertBefore(n, ref) {
    n._detach();
    const i = ref ? this.childNodes.indexOf(ref) : this.childNodes.length;
    this.childNodes.splice(i, 0, n);
    n.parentNode = this;
    ops.push(["insert", this.id_, n.id_, ref ? ref.id_ : 0]);
    return n;
  }
  appendChild(n) { return this.insertBefore(n, null); }
  removeChild(n) {
    n._detach();
    ops.push(["remove", n.id_]);
    (function drop(x) { nodes.delete(x.id_); x.childNodes.forEach(drop); })(n);
    return n;
  }
  get textContent() {
    return this.nodeType === 3 ? this.data_ : this.childNodes.map((c) => c.textContent).join("");
  }
  set textContent(v) {
    if (this.nodeType === 3) { this.nodeValue = v; return; }
    while (this.lastChild) this.removeChild(this.lastChild);
    if (v !== "" && v != null) this.appendChild(document.createTextNode(String(v)));
  }
}

class CharacterData extends Node {
  constructor(type, data) {
    super(type, type === 3 ? "#text" : "#comment");
    this.data_ = String(data);
    ops.push([type === 3 ? "text" : "comment", this.id_, this.data_]);
  }
  get nodeValue() { return this.data_; }
  set nodeValue(v) { this.data_ = String(v); ops.push(["data", this.id_, this.data_]); }
  get data() { return this.data_; }
  set data(v) { this.nodeValue = v; }
}

const styleOf = (el) => new Proxy({}, {
  get: (_, k) => k === "setProperty" ? (n, v) => ops.push(["style", el.id_, n, String(v)]) : undefined,
  set: (_, k, v) => {
    const name = k === "cssFloat" ? "float" : k.replace(/[A-Z]/g, (c) => "-" + c.toLowerCase());
    ops.push(["style", el.id_, name, String(v)]);
    return true;
  },
});

class Element extends Node {
  #value = ""; #checked = false; #selected = false;
  constructor(tag, ns) {
    super(1, ns === XHTML ? tag.toUpperCase() : tag);
    this.tagName = this.nodeName;
    this.localName = tag;
    this.namespaceURI = ns;
    this.attrs = new Map();
    this.style = styleOf(this);
    if (tag === "select") this.multiple = false;
    ops.push(["element", this.id_, tag, ns === XHTML ? "" : ns]);
  }
  setAttribute(n, v) {
    v = String(v);
    this.attrs.set(n, v);
    ops.push(["attr", this.id_, n, v]);
  }
  getAttribute(n) { return this.attrs.get(n) ?? null; }
  hasAttribute(n) { return this.attrs.has(n); }
  removeAttribute(n) { if (this.attrs.delete(n)) ops.push(["unattr", this.id_, n]); }
  setAttributeNS(_, n, v) { this.setAttribute(n, v); }
  get type() { return this.attrs.get("type") ?? (this.localName === "input" ? "text" : ""); }
  set type(v) { this.setAttribute("type", v); }
  get name() { return this.attrs.get("name") ?? ""; }
  set name(v) { this.setAttribute("name", v); }
  get value() { return this.localName === "option" ? this.attrs.get("value") ?? this.textContent : this.#value; }
  set value(v) {
    this.#value = String(v);
    if (this.localName === "option") this.setAttribute("value", v);
    else ops.push(["prop", this.id_, "value", this.#value]);
  }
  get defaultValue() { return this.attrs.get("value") ?? ""; }
  set defaultValue(v) { this.setAttribute("value", v); }
  get checked() { return this.#checked; }
  set checked(v) { this.#checked = !!v; ops.push(["prop", this.id_, "checked", this.#checked]); }
  get defaultChecked() { return this.hasAttribute("checked"); }
  set defaultChecked(v) { v ? this.setAttribute("checked", "") : this.removeAttribute("checked"); }
  get selected() { return this.#selected; }
  set selected(v) { this.#selected = !!v; ops.push(["prop", this.id_, "selected", this.#selected]); }
  get options() { return this.childNodes.filter((c) => c.localName === "option"); }
  focus() { document.activeElement = this; ops.push(["focus", this.id_]); }
  blur() { document.activeElement = document.body; }
  // ユーザー操作で変わった値。Reactのvalue trackerを通さずに反映する。
  _sync(d) {
    if (d.value !== undefined) this.#value = d.value;
    if (d.checked !== undefined) this.#checked = d.checked;
    if (d.value !== undefined && this.localName === "select") for (const o of this.options) o.#selected = o.value === d.value;
  }
}

const XHTML = "http://www.w3.org/1999/xhtml";

class Document extends Node {
  constructor() {
    super(9, "#document");
    this.defaultView = globalThis;
    this.oninput = null; // Reactが input イベントの対応判定に使う
  }
  createElement(t) { return new Element(t, XHTML); }
  createElementNS(ns, t) { return new Element(t, ns); }
  createTextNode(s) { return new CharacterData(3, s); }
  createComment(s) { return new CharacterData(8, s); }
}

const windowTarget = new EventTarget();
globalThis.window = globalThis.self = globalThis;
globalThis.addEventListener = (...a) => windowTarget.addEventListener(...a);
globalThis.removeEventListener = (...a) => windowTarget.removeEventListener(...a);
globalThis.HTMLIFrameElement = class {};
globalThis.Node = Node;
globalThis.HTMLElement = Element;
// 選択範囲は扱わない。Reactがfocusやキー入力のたびに参照するので、空の選択を返す。
globalThis.getSelection = () => ({ rangeCount: 0, anchorNode: null, anchorOffset: 0, focusNode: null, focusOffset: 0 });
globalThis.navigator = { userAgent: "wasm2go" };
globalThis.location = { protocol: "https:", href: "https://localhost/" };
const log = (level) => (...a) => ops.push(["log", 0, level, a.map((x) => x?.stack ? `${x}\n${x.stack}` : String(x)).join(" ")]);
globalThis.console = { log: log("log"), info: log("log"), warn: log("warn"), error: log("error") };
globalThis.reportError = (e) => console.error(e);

const document = (globalThis.document = new Document());
document.documentElement = new Element("html", XHTML);
document.body = new Element("body", XHTML);
document.activeElement = document.body;
document.childNodes.push(document.documentElement);
document.documentElement.parentNode = document;
document.documentElement.childNodes.push(document.body);
document.body.parentNode = document.documentElement;
export const root = new Element("div", XHTML);
root.parentNode = document.body;
document.body.childNodes.push(root);
ops = [["root", root.id_]];

// ---- イベントループ ----
let timers = [], timerSeq = 1;
const immediates = [];
globalThis.setTimeout = (fn, ms = 0, ...a) => { timers.push({ id: timerSeq, at: Date.now() + ms, fn, a }); return timerSeq++; };
globalThis.setInterval = (fn, ms = 0, ...a) => { timers.push({ id: timerSeq, at: Date.now() + ms, fn, a, every: ms }); return timerSeq++; };
globalThis.clearTimeout = globalThis.clearInterval = (id) => { timers = timers.filter((t) => t.id !== id); };
globalThis.setImmediate = (fn, ...a) => { immediates.push(() => fn(...a)); return 0; };
globalThis.clearImmediate = () => {};

function dispatch(d) {
  const target = nodes.get(d.target);
  if (!target) return false;
  target._sync?.(d);
  const path = [];
  for (let n = target; n; n = n.parentNode) path.push(n);
  let stopped = false;
  const ev = {
    ...d.init, type: d.type, target, srcElement: target, bubbles: true, cancelable: true,
    defaultPrevented: false, timeStamp: Date.now(), eventPhase: 3, isTrusted: true,
    preventDefault() { this.defaultPrevented = true; },
    stopPropagation() { stopped = true; },
    getModifierState: () => false,
  };
  if (d.type === "focusin") document.activeElement = target;
  globalThis.event = ev; // Reactが更新の優先度を決めるのに使う
  try {
    for (const n of path.toReversed()) { if (stopped) break; n._fire(ev, true); }
    for (const n of path) { if (stopped) break; n._fire(ev, false); }
  } finally { globalThis.event = undefined; }
  return ev.defaultPrevented;
}

let prevented = false;
// Go → JS。空文字列はタイマーの処理だけを行う。
globalThis.__host = (json) => {
  prevented = false;
  if (json) prevented = dispatch(JSON.parse(json));
  const now = Date.now();
  for (const t of timers.filter((t) => t.at <= now)) {
    if (!timers.includes(t)) continue;
    if (t.every === undefined) clearTimeout(t.id); else t.at = now + t.every;
    t.fn(...t.a);
  }
};
// microtaskを流し切るたびにブリッジから呼ばれる。仕事が残っていれば true。
globalThis.__macrotask = () => { const f = immediates.shift(); if (f) f(); return !!f; };
globalThis.__flush = () => {
  const next = timers.length ? Math.max(0, Math.min(...timers.map((t) => t.at)) - Date.now()) : -1;
  const s = JSON.stringify({ ops, next, prevented });
  ops = [];
  return s;
};
