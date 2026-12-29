import { op, TEXT, COMMENT, DATA, TEXT_CONTENT, INSERT, REMOVE, FREE, BIND_TEXT } from "./loop.js";
import { EventTarget } from "./events.js";

export const nodes = new Map();
let seq = 1;

const error = (name, message) => Object.assign(new Error(message), { name });

// 子は双方向の連結リスト (first_, last_, next_, prev_) で持ち、挿入と削除を子の数によらず一定時間にする。
//
// 要素の直下がテキストだけのときは、テキストノードを作らず text_ に文字列で持つ。
// firstChildなどで参照されたときに、_materialize() で本物のノードにする。
export class Node extends EventTarget {
  constructor(type, name) {
    super();
    this.nodeType = type;
    this.nodeName = name;
    this.parentNode = this.first_ = this.last_ = this.next_ = this.prev_ = null;
    this.text_ = "";
    nodes.set((this.id_ = seq++), this);
  }
  get ownerDocument() { return this === document ? null : document; }
  get parentElement() { return this.parentNode?.nodeType === 1 ? this.parentNode : null; }
  get firstChild() { return this.text_ ? this._materialize() : this.first_; }
  get lastChild() { return this.text_ ? this._materialize() : this.last_; }
  get nextSibling() { return this.next_; }
  get previousSibling() { return this.prev_; }
  get childNodes() {
    const out = [];
    for (let c = this.firstChild; c; c = c.next_) out.push(c);
    out.item = (i) => out[i] ?? null;
    return out;
  }
  get nodeValue() { return null; }
  set nodeValue(_) {}
  get isConnected() { return this.getRootNode() === document; }
  getRootNode() { let n = this; while (n.parentNode) n = n.parentNode; return n; }
  hasChildNodes() { return !!this.firstChild; }
  contains(n) { for (; n; n = n.parentNode) if (n === this) return true; return false; }
  compareDocumentPosition(other) {
    if (other === this) return 0;
    const up = (n) => { const a = []; for (; n; n = n.parentNode) a.unshift(n); return a; };
    const a = up(this), b = up(other);
    if (a[0] !== b[0]) return 1 | 32 | 4;
    let i = 0;
    while (i < a.length && a[i] === b[i]) i++;
    if (i === a.length) return 16 | 4;
    if (i === b.length) return 8 | 2;
    for (let n = a[i]; n; n = n.next_) if (n === b[i]) return 4;
    return 2;
  }
  _parent() { return this.parentNode; }
  _materialize() {
    const t = new Text(3, this.text_, true);
    this.text_ = "";
    this._link(t, null);
    op(BIND_TEXT, this.id_, t.id_);
    return t;
  }
  _detach() {
    const p = this.parentNode;
    if (!p) return;
    const a = this.prev_, b = this.next_;
    if (a) a.next_ = b; else p.first_ = b;
    if (b) b.prev_ = a; else p.last_ = a;
    this.parentNode = this.prev_ = this.next_ = null;
  }
  _link(n, ref) {
    const prev = ref ? ref.prev_ : this.last_;
    n.parentNode = this;
    n.prev_ = prev;
    n.next_ = ref;
    if (prev) prev.next_ = n; else this.first_ = n;
    if (ref) ref.prev_ = n; else this.last_ = n;
  }
  insertBefore(n, ref) { return this._insert(n, ref); }
  appendChild(n) { return this._insert(n, null); }
  _insert(n, ref) {
    if (!(n instanceof Node)) throw new TypeError("parameter 1 is not of type 'Node'.");
    if (n.nodeType === 11) { for (const c of n.childNodes) this._insert(c, ref); return n; }
    if (n.contains(this)) throw error("HierarchyRequestError", "The operation would yield an incorrect node tree.");
    if (this.text_) this._materialize();
    if (ref && ref.parentNode !== this) throw error("NotFoundError", "The object can not be found here.");
    if (n === ref) return n;
    if (!nodes.has(n.id_)) n._revive();
    n._detach();
    this._link(n, ref ?? null);
    // フラグメントは本物のDOMに作らない。中身は挿入先へ1つずつ入る。
    if (this.nodeType !== 11) op(INSERT, this.id_, n.id_, ref ? ref.id_ : 0);
    n._inserted?.();
    return n;
  }
  replaceChild(n, old) { this._insert(n, old); return this.removeChild(old); }
  removeChild(n) {
    if (n?.parentNode !== this) throw error("NotFoundError", "The object can not be found here.");
    n._detach();
    op(REMOVE, n.id_);
    release(n);
    return n;
  }
  remove() { this.parentNode?.removeChild(this); }
  append(...a) { for (const n of a) this.appendChild(typeof n === "string" ? document.createTextNode(n) : n); }
  cloneNode(deep) {
    const n = this._clone();
    if (deep) for (const c of this.childNodes) n.appendChild(c.cloneNode(true));
    return n;
  }
  // Goと共有する対応表から外したノードを、もう一度使えるようにする。
  _revive() {
    nodes.set(this.id_, this);
    this._emit();
    if (this.text_) op(TEXT_CONTENT, this.id_, this.text_);
    for (let c = this.first_; c; c = c.next_) { c._revive(); op(INSERT, this.id_, c.id_, 0); }
  }
  get textContent() {
    let s = this.text_;
    for (let c = this.first_; c; c = c.next_) if (c.nodeType !== 8) s += c.textContent;
    return s;
  }
  set textContent(v) {
    v = v == null ? "" : String(v);
    if (v === "" && !this.first_ && !this.text_) return;
    for (let c = this.first_; c; ) { const next = c.next_; c.parentNode = c.next_ = c.prev_ = null; release(c); c = next; }
    this.first_ = this.last_ = null;
    this.text_ = v;
    op(TEXT_CONTENT, this.id_, v);
  }
}
Object.assign(Node, { ELEMENT_NODE: 1, TEXT_NODE: 3, COMMENT_NODE: 8, DOCUMENT_NODE: 9, DOCUMENT_FRAGMENT_NODE: 11 });
Object.assign(Node.prototype, { DOCUMENT_POSITION_DISCONNECTED: 1, DOCUMENT_POSITION_PRECEDING: 2, DOCUMENT_POSITION_FOLLOWING: 4,
  DOCUMENT_POSITION_CONTAINS: 8, DOCUMENT_POSITION_CONTAINED_BY: 16, DOCUMENT_POSITION_IMPLEMENTATION_SPECIFIC: 32 });
Object.assign(Node, { DOCUMENT_POSITION_DISCONNECTED: 1, DOCUMENT_POSITION_PRECEDING: 2, DOCUMENT_POSITION_FOLLOWING: 4,
  DOCUMENT_POSITION_CONTAINS: 8, DOCUMENT_POSITION_CONTAINED_BY: 16, DOCUMENT_POSITION_IMPLEMENTATION_SPECIFIC: 32 });

// 木から外れたノードをGo側の対応表から外す。再び挿入されたら _revive() で作り直す。
function release(n) {
  if (document.active_ === n) document.active_ = null;
  nodes.delete(n.id_);
  op(FREE, n.id_);
  for (let c = n.first_; c; c = c.next_) release(c);
}

export class CharacterData extends Node {
  constructor(type, data, bound) {
    super(type, type === 3 ? "#text" : "#comment");
    this.data_ = String(data);
    if (!bound) this._emit();
  }
  _emit() { op(this.nodeType === 3 ? TEXT : COMMENT, this.id_, this.data_); }
  _clone() { return new this.constructor(this.nodeType, this.data_); }
  get nodeValue() { return this.data_; }
  set nodeValue(v) { op(DATA, this.id_, (this.data_ = v == null ? "" : String(v))); }
  get data() { return this.data_; }
  set data(v) { this.nodeValue = v; }
  get length() { return this.data_.length; }
  get textContent() { return this.data_; }
  set textContent(v) { this.nodeValue = v; }
}
export class Text extends CharacterData {}
export class Comment extends CharacterData {}
