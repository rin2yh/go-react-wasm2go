// QuickJSの中に置くDOM。変更は __op でCのバッファに書き、Go側が本物のDOMへ反映する。
import { host, mute, op, ROOT } from "./loop.js";
import { EventTarget, events } from "./events.js";
import { Comment, Node, nodes, Text } from "./node.js";
import { createElementNS, mixQuery, XHTML } from "./element.js";
import "./form.js";

const win = new EventTarget();
globalThis.window = globalThis.self = globalThis;
for (const k of ["addEventListener", "removeEventListener"]) globalThis[k] = (...a) => win[k](...a);
globalThis.dispatchEvent = (ev) => win.dispatchEvent(ev);

class DocumentFragment extends Node { _emit() {} _clone() { return new DocumentFragment(11, "#document-fragment"); } }
class Document extends Node {
  constructor() {
    super(9, "#document");
    this.defaultView = globalThis;
    this.oninput = null; // Reactが input イベントの対応判定に使う
    this.readyState = "complete";
    this.active_ = null;
  }
  _parent(ev) { return ev.type === "load" ? null : win; }
  _find(tag) { return this.documentElement?.childNodes.find((c) => c.localName === tag) ?? null; }
  get documentElement() { return this.childNodes.find((c) => c.nodeType === 1) ?? null; }
  get head() { return this._find("head"); }
  get body() { return this._find("body"); }
  get activeElement() { return this.active_ ?? this.body; }
  get title() { return this.querySelector("title")?.textContent ?? ""; }
  hasFocus() { return true; }
  createElement(t) { return createElementNS(XHTML, String(t).toLowerCase()); }
  createElementNS(ns, t) { return createElementNS(ns, t); }
  createTextNode(s) { return new Text(3, s); }
  createComment(s) { return new Comment(8, s); }
  createDocumentFragment() { return new DocumentFragment(11, "#document-fragment"); }
  createEvent(name) {
    const C = { Event: "Event", Events: "Event", HTMLEvents: "Event", MouseEvents: "MouseEvent", UIEvents: "UIEvent", KeyEvents: "KeyboardEvent" }[name] ?? name;
    if (!events[C]) throw Object.assign(new Error("The provided event type is invalid"), { name: "NotSupportedError" });
    return new events[C]("");
  }
  getElementById(id) { return this.querySelectorAll("*").find((e) => e.id === id) ?? null; }
}
mixQuery(Document);
mixQuery(DocumentFragment);
Object.assign(globalThis, { Document, DocumentFragment, Text, Comment });

globalThis.navigator ??= { get userAgent() { return "wasm2go"; }, get platform() { return ""; }, get vendor() { return ""; }, get language() { return "en"; } };
globalThis.requestAnimationFrame = (f) => setTimeout(() => f(performance.now()), 16);
globalThis.cancelAnimationFrame = (id) => clearTimeout(id);
globalThis.location ??= { protocol: "http:", host: "localhost", hostname: "localhost", href: "http://localhost/", origin: "http://localhost", pathname: "/", search: "", hash: "" };
// 選択範囲は扱わない。Reactがfocusやキー入力のたびに参照するので、空の選択を返す。
globalThis.getSelection = () => ({ rangeCount: 0, anchorNode: null, anchorOffset: 0, focusNode: null, focusOffset: 0, removeAllRanges() {}, addRange() {} });
globalThis.getComputedStyle = (el) => el.style;
globalThis.scrollTo = () => {};

// 捕まらなかった例外は window の error イベントにする。
host.report = (error) => {
  const ev = new events.ErrorEvent("error", { cancelable: true, error, message: String(error?.message ?? error) });
  if (win.dispatchEvent(ev)) host.uncaught(error);
};

globalThis.document = new Document();
mute(() => {
  const html = document.appendChild(document.createElement("html"));
  html.appendChild(document.createElement("head"));
  html.appendChild(document.createElement("body"));
});

// ページにすでにある要素を、Go側の対応表に登録する。
for (const name of ["html", "head", "body"]) op(ROOT, document[name === "html" ? "documentElement" : name].id_, name);

// ユーザー操作のイベント。既定動作はブラウザが行うので、結果の値だけ先に反映する。
const kinds = [
  [/^(click|dblclick|auxclick|contextmenu|mouse)/, events.MouseEvent], [/^(pointer|gotpointer|lostpointer)/, events.PointerEvent],
  [/^wheel/, events.WheelEvent], [/^touch/, events.TouchEvent], [/^key/, events.KeyboardEvent], [/^(beforeinput|input)$/, events.InputEvent],
  [/^composition/, events.CompositionEvent], [/^focus/, events.FocusEvent], [/^submit$/, events.SubmitEvent], [/^animation/, events.AnimationEvent],
  [/^transition/, events.TransitionEvent], [/^(copy|cut|paste)$/, events.ClipboardEvent], [/^drag|^drop$/, events.DragEvent],
];
const classOf = (t) => kinds.find(([re]) => re.test(t))?.[1] ?? events.Event;
host.dispatch = (d) => {
  const target = nodes.get(d.target);
  if (!target) return false;
  target._sync?.(d);
  if (d.scroll) target.scroll_ = d.scroll;
  if (d.type === "focusin") document.active_ = target;
  if (d.type === "focusout" && document.active_ === target) document.active_ = null;
  const init = { ...d.init, bubbles: d.bubbles, cancelable: d.cancelable, view: globalThis, relatedTarget: nodes.get(d.related) ?? null, submitter: nodes.get(d.submitter) ?? null };
  for (const k of ["touches", "targetTouches", "changedTouches"]) if (d[k]) init[k] = d[k].map((t) => ({ ...t, target: nodes.get(t.target) ?? null }));
  if (d.text !== undefined) init.clipboardData = { getData: (t) => (/^text/i.test(t) ? d.text : ""), types: ["text/plain"] };
  const ev = new (classOf(d.type))(d.type, init);
  ev.isTrusted = true;
  return !target.dispatchEvent(ev);
};

// ページ側の #root に対応する要素を作る。
export function createHostRoot() {
  const root = mute(() => document.body.appendChild(document.createElement("div")));
  op(ROOT, root.id_, "root");
  return root;
}
