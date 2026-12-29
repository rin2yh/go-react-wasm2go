import { op, ELEMENT, ATTR, UNATTR, PROP, FLAG, STYLE, FOCUS } from "./loop.js";
import { events } from "./events.js";
import { Node } from "./node.js";
import { inner, outer, parse } from "./html.js";
import { matches, select, walk } from "./selector.js";

export const XHTML = "http://www.w3.org/1999/xhtml";
const SVG = "http://www.w3.org/2000/svg";

const kebab = (k) => (k === "cssFloat" ? "float" : k.startsWith("--") ? k : k.replace(/[A-Z]/g, (c) => "-" + c.toLowerCase()));
const PX = /^(top|left|right|bottom|width|height|(min|max)-(width|height)|(margin|padding)(-\w+)?|font-size|border(-\w+)?-width|(row-|column-)?gap|letter-spacing)$/;
const cssText = (m) => [...m].map(([k, v]) => `${k}: ${v};`).join(" ");
function parseCSS(m, text) {
  m.clear();
  for (const d of text.split(/;(?![^(]*\))/)) {
    const i = d.indexOf(":");
    if (i > 0) { const k = d.slice(0, i).trim(), v = d.slice(i + 1).trim(); m.set(k, v === "0" && PX.test(k) ? "0px" : v); }
  }
}
// element.style。書き込みは1つずつ本物のDOMへ送り、値の検証はしない。
const styleOf = (el) => {
  const m = (el.css_ ??= new Map());
  const set = (k, v) => {
    v = v == null ? "" : String(v).trim();
    if (v === "0" && PX.test(k)) v = "0px";
    if (v === "" ? !m.delete(k) : m.get(k) === v) return;
    if (v !== "") m.set(k, v);
    el.attrs_.set("style", null); // 実際の値は読むときに組み立てる
    op(STYLE, el.id_, k, v);
  };
  const api = {
    setProperty: set, removeProperty: (k) => set(k, ""), getPropertyValue: (k) => m.get(k) ?? "",
    item: (i) => [...m.keys()][i] ?? "",
  };
  return new Proxy(m, {
    get: (_, k) => k in api ? api[k] : k === "cssText" ? cssText(m) : k === "length" ? m.size
      : typeof k === "string" ? m.get(kebab(k)) ?? (/^\d+$/.test(k) ? undefined : "") : undefined,
    set: (_, k, v) => { k === "cssText" ? el.setAttribute("style", v) : set(kebab(k), v); return true; },
    has: (_, k) => typeof k === "string",
  });
};

const upper = new Map();
const upperOf = (tag) => { let u = upper.get(tag); if (!u) upper.set(tag, (u = tag.toUpperCase())); return u; };

let making = null; // createElement中のタグ名。カスタム要素のconstructorは引数を受け取らない
export class Element extends Node {
  constructor() {
    const { tag, ns } = making ?? { tag: customElements.nameOf_(new.target), ns: XHTML };
    making = null;
    super(1, ns === XHTML ? upperOf(tag) : tag);
    this.localName = tag;
    this.namespaceURI = ns;
    this.attrs_ = new Map();
    this._emit();
  }
  _emit() {
    op(ELEMENT, this.id_, this.localName, this.namespaceURI === XHTML ? "" : this.namespaceURI);
    for (const a of this.attributes) op(ATTR, this.id_, a.name, a.value);
  }
  _clone() {
    const n = document.createElementNS(this.namespaceURI, this.localName);
    for (const a of this.attributes) n.setAttribute(a.name, a.value);
    return n;
  }
  get tagName() { return this.nodeName; }
  get style() { return (this.style_ ??= styleOf(this)); }
  set style(v) { this.setAttribute("style", v); }

  getAttribute(n) {
    if (this.namespaceURI === XHTML) n = String(n).toLowerCase();
    const v = this.attrs_.get(n);
    return v === undefined ? null : v ?? cssText(this.css_);
  }
  setAttribute(n, v) { this._set(n, v); }
  removeAttribute(n) { this._unset(n); }
  // プロパティからの変更は、差し替えられうるsetAttributeを通さない。
  _set(n, v) {
    n = String(n);
    if (this.namespaceURI === XHTML) n = n.toLowerCase();
    if (!/^[^\s=<>/"'\0]+$/.test(n)) throw Object.assign(new Error(`"${n}" did not match the Name production`), { name: "InvalidCharacterError" });
    v = String(v);
    const old = this.getAttribute(n);
    if (n === "style") { parseCSS((this.css_ ??= new Map()), v); this.style_ ??= styleOf(this); }
    this.attrs_.set(n, v);
    op(ATTR, this.id_, n, v);
    this._attr?.(n, v);
    this._observe(n, old, v);
  }
  _unset(n) {
    if (this.namespaceURI === XHTML) n = String(n).toLowerCase();
    const old = this.getAttribute(n);
    if (old === null) return;
    this.attrs_.delete(n);
    if (n === "style") this.css_?.clear();
    op(UNATTR, this.id_, n);
    this._attr?.(n, null);
    this._observe(n, old, null);
  }
  _observe(n, old, v) { if (this.constructor.observedAttributes?.includes(n)) this.attributeChangedCallback?.(n, old, v); }
  hasAttribute(n) { return this.getAttribute(n) !== null; }
  setAttributeNS(_, n, v) { this.setAttribute(n, v); }
  getAttributeNS(_, n) { return this.getAttribute(n) ?? this.getAttribute([...this.attrs_.keys()].find((k) => k.endsWith(":" + n)) ?? n); }
  hasAttributeNS(ns, n) { return this.getAttributeNS(ns, n) !== null; }
  removeAttributeNS(_, n) { this.removeAttribute(n); }
  getAttributeNames() { return [...this.attrs_.keys()]; }
  get attributes() { return this.getAttributeNames().map((name) => ({ name, value: this.getAttribute(name) })); }
  get classList() {
    const list = () => this.className.split(/\s+/).filter(Boolean);
    const put = (a) => { this.className = a.join(" "); };
    return {
      contains: (c) => list().includes(c), add: (...c) => put([...new Set([...list(), ...c])]),
      remove: (...c) => put(list().filter((x) => !c.includes(x))), get length() { return list().length; },
      toggle(c, on = !this.contains(c)) { on ? this.add(c) : this.remove(c); return on; },
    };
  }
  get className() { return this.getAttribute("class") ?? ""; }
  set className(v) { this.setAttribute("class", v); }
  get id() { return this.getAttribute("id") ?? ""; }
  set id(v) { this.setAttribute("id", v); }

  get children() { return this.childNodes.filter((c) => c.nodeType === 1); }
  get childElementCount() { return this.children.length; }
  get firstElementChild() { return this.children[0] ?? null; }
  get lastElementChild() { return this.children.at(-1) ?? null; }
  get nextElementSibling() { let n = this.next_; while (n && n.nodeType !== 1) n = n.next_; return n; }
  get previousElementSibling() { let n = this.prev_; while (n && n.nodeType !== 1) n = n.prev_; return n; }
  matches(sel) { return matches(this, sel); }
  closest(sel) { for (let n = this; n; n = n.parentElement) if (matches(n, sel)) return n; return null; }

  get innerHTML() { return inner(this); }
  set innerHTML(v) { this.textContent = ""; parse(v == null ? "" : String(v), this); }
  get outerHTML() { return outer(this); }

  getBoundingClientRect() { return { x: 0, y: 0, top: 0, left: 0, right: 0, bottom: 0, width: 0, height: 0 }; }
  getClientRects() { return []; }
  scrollIntoView() {}
  // スクロール位置は、scrollイベントで届いた値を覚えておく。
  get scrollTop() { return this.scroll_?.[0] ?? 0; }
  set scrollTop(v) { this.scroll_ = [+v || 0, this.scrollLeft]; op(PROP, this.id_, "scrollTop", String(+v || 0)); }
  get scrollLeft() { return this.scroll_?.[1] ?? 0; }
  set scrollLeft(v) { this.scroll_ = [this.scrollTop, +v || 0]; op(PROP, this.id_, "scrollLeft", String(+v || 0)); }

  get tabIndex() { return +(this.getAttribute("tabindex") ?? (this._focusable() ? 0 : -1)); }
  set tabIndex(v) { this.setAttribute("tabindex", v); }
  _focusable() {
    return this.hasAttribute("tabindex") || this.hasAttribute("contenteditable") || this.localName === "iframe"
      || (/^(a|area)$/.test(this.localName) && this.hasAttribute("href"))
      || (/^(button|input|select|textarea)$/.test(this.localName) && !this.disabled);
  }
  focus() {
    if (!this.isConnected || !this._focusable() || document.activeElement === this) return;
    const old = document.active_;
    old?._focusEvents(["blur", "focusout"], this);
    document.active_ = this;
    op(FOCUS, this.id_);
    this._focusEvents(["focus", "focusin"], old);
  }
  blur() {
    if (document.active_ !== this) return;
    document.active_ = null;
    this._focusEvents(["blur", "focusout"], null);
  }
  _focusEvents(types, relatedTarget) {
    for (const t of types) this.dispatchEvent(new events.FocusEvent(t, { bubbles: t.startsWith("focus") && t !== "focus", composed: true, relatedTarget }));
  }
  click() {
    if (this.disabled) return;
    this.dispatchEvent(new events.MouseEvent("click", { bubbles: true, cancelable: true, composed: true }));
  }
  // クリックの既定動作。ユーザー操作 (isTrusted) の分はブラウザが済ませているので行わない。
  _before(ev) {
    if (ev.type !== "click" || ev.isTrusted || !(ev instanceof events.MouseEvent)) return;
    let el = this;
    while (el && !el._activate) el = ev.bubbles ? el.parentElement : null;
    return el && !el.disabled ? { el, state: el._preActivate?.() } : undefined;
  }
  _after(ev, act) {
    if (!act) return;
    if (ev.defaultPrevented) act.el._cancelActivate?.(act.state);
    else act.el._activate(ev, act.state);
  }
  _inserted() { if (customElements.any_ && this.isConnected) for (const n of [this, ...walk(this)]) n.connectedCallback?.(); }
}
const query = {
  querySelector(sel) { return select(this, sel)[0] ?? null; },
  querySelectorAll(sel) { return select(this, sel); },
  getElementsByTagName(tag) { return select(this, tag); },
  getElementsByClassName(c) { return select(this, c.trim().split(/\s+/).map((x) => "." + x).join("")); },
};
export const mixQuery = (C) => { for (const k in query) Object.defineProperty(C.prototype, k, { value: query[k], writable: true, configurable: true }); };
mixQuery(Element);

// 属性をそのまま映すプロパティ。カスタム要素では「inで見えるか」でReactの動作が変わるので、要素ごとに分ける。
export function reflect(C, strings, bools = "") {
  const attr = { htmlFor: "for", defaultValue: "value", defaultChecked: "checked", defaultSelected: "selected" };
  for (const p of strings.split(" ").filter(Boolean)) {
    const a = attr[p] ?? p.toLowerCase();
    Object.defineProperty(C.prototype, p, { configurable: true, enumerable: true,
      get() { return this.getAttribute(a) ?? ""; }, set(v) { this._set(a, v); } });
  }
  for (const p of bools.split(" ").filter(Boolean)) {
    const a = attr[p] ?? p.toLowerCase();
    Object.defineProperty(C.prototype, p, { configurable: true, enumerable: true,
      get() { return this.hasAttribute(a); }, set(v) { v ? this._set(a, "") : this._unset(a); } });
  }
}
// URLの属性は、ページのアドレスを基準にした絶対URLで読める。
const absolute = (u) => /^[a-z][\w+.-]*:/i.test(u) ? u : u.startsWith("//") ? location.protocol + u : location.origin + (u.startsWith("/") ? u
  : /^[?#]/.test(u) ? location.pathname + u : location.pathname.replace(/[^/]*$/, "") + u);
export function reflectURL(C, props) {
  for (const p of props.split(" ")) Object.defineProperty(C.prototype, p, { configurable: true, enumerable: true,
    get() { const v = this.getAttribute(p); return v === null ? (/action/i.test(p) ? location.href : "") : absolute(v.trim()); }, set(v) { this._set(p, v); } });
}
export class HTMLElement extends Element {}
HTMLElement.prototype.onclick = null; // Reactが読む
reflect(HTMLElement, "title lang dir nonce", "hidden autofocus");
Object.defineProperty(HTMLElement.prototype, "innerText", { configurable: true, get() { return this.textContent; }, set(v) { this.textContent = v; } });
class SVGElement extends Element {}

const classes = new Map();
export const register = (tags, C) => {
  for (const t of tags.split(" ")) classes.set(t, C);
  Object.defineProperty(C.prototype, Symbol.toStringTag, { value: C.name, configurable: true });
  globalThis[C.name] = C;
};
const simple = (tags, name, strings, bools, urls) => {
  const C = { [name]: class extends HTMLElement {} }[name];
  reflect(C, strings, bools);
  if (urls) reflectURL(C, urls);
  register(tags, C);
  return C;
};
simple("div", "HTMLDivElement", "");
simple("span", "HTMLSpanElement", "");
simple("a area", "HTMLAnchorElement", "target rel download hreflang type", "", "href");
simple("img", "HTMLImageElement", "srcset alt sizes loading decoding", "", "src");
simple("iframe", "HTMLIFrameElement", "srcdoc name", "", "src");
simple("embed", "HTMLEmbedElement", "type", "", "src");
simple("script", "HTMLScriptElement", "type", "async defer", "src");
simple("link", "HTMLLinkElement", "rel media as type", "", "href");
simple("object", "HTMLObjectElement", "type name", "", "data");
simple("meta", "HTMLMetaElement", "name content");
simple("style", "HTMLStyleElement", "media");
const Media = simple("video audio", "HTMLMediaElement", "poster", "controls loop autoplay", "src");
Object.defineProperty(Media.prototype, "muted", { configurable: true, get() { return !!this.muted_; }, set(v) { this.muted_ = !!v; op(FLAG, this.id_, "muted", v ? 1 : 0); } });

export function createElementNS(ns, tag) {
  ns ||= XHTML;
  const custom = ns === XHTML && tag.includes("-") ? customElements.get(tag) : undefined;
  if (!/^[a-zA-Z_][^\s/>\0]*$/.test(tag)) throw Object.assign(new Error(`"${tag}" did not match the Name production`), { name: "InvalidCharacterError" });
  making = { tag, ns };
  try { return new (custom ?? (ns === XHTML ? classes.get(tag) ?? HTMLElement : SVGElement))(); } finally { making = null; }
}

globalThis.customElements = {
  map_: new Map(), any_: false,
  define(tag, C) { this.map_.set(tag, C); this.any_ = true; },
  get(tag) { return this.map_.get(tag); },
  nameOf_(C) { for (const [t, x] of this.map_) if (x === C) return t; throw new TypeError("Illegal constructor"); },
};
Object.assign(globalThis, { Node, Element, HTMLElement, SVGElement });
