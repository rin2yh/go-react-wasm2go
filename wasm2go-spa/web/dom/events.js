import { host } from "./loop.js";

const captureOf = (opt) => (typeof opt === "boolean" ? opt : !!opt?.capture);

export class Event {
  constructor(type, init) {
    this._init(type, init?.bubbles, init?.cancelable);
    this.composed = !!init?.composed;
    this.timeStamp = Date.now();
    this.isTrusted = false;
    this.init_ = init ?? {};
  }
  _init(type, bubbles, cancelable) {
    this.type = String(type);
    this.bubbles = !!bubbles;
    this.cancelable = !!cancelable;
    this.defaultPrevented = false;
    this.target = this.srcElement = this.currentTarget = null;
    this.eventPhase = 0;
    this.stopped_ = this.stoppedNow_ = false;
    this.path_ = [];
  }
  initEvent(type, bubbles, cancelable) { this._init(type, bubbles, cancelable); }
  preventDefault() { if (this.cancelable && !this.passive_) this.defaultPrevented = true; }
  stopPropagation() { this.stopped_ = true; }
  stopImmediatePropagation() { this.stopped_ = this.stoppedNow_ = true; }
  composedPath() { return [...this.path_]; }
  get cancelBubble() { return this.stopped_; }
  set cancelBubble(v) { if (v) this.stopped_ = true; }
  get returnValue() { return !this.defaultPrevented; }
  set returnValue(v) { if (!v) this.preventDefault(); }
}

const define = (name, Base, fields) => {
  const C = { [name]: class extends Base {} }[name];
  for (const k in fields) Object.defineProperty(C.prototype, k, { configurable: true, enumerable: true, get() { return this.init_[k] ?? fields[k]; } });
  return C;
};
const keys = { ctrlKey: false, shiftKey: false, altKey: false, metaKey: false };
export const UIEvent = define("UIEvent", Event, { view: null, detail: 0 });
export const MouseEvent = define("MouseEvent", UIEvent, {
  ...keys, screenX: 0, screenY: 0, clientX: 0, clientY: 0, pageX: 0, pageY: 0, movementX: 0, movementY: 0,
  button: 0, buttons: 0, relatedTarget: null,
});
MouseEvent.prototype.initMouseEvent = function (type, bubbles, cancelable, view, detail, screenX, screenY, clientX, clientY,
  ctrlKey, altKey, shiftKey, metaKey, button, relatedTarget) {
  this._init(type, bubbles, cancelable);
  this.init_ = { view, detail, screenX, screenY, clientX, clientY, ctrlKey, altKey, shiftKey, metaKey, button, relatedTarget };
};
const modifier = function (k) { return !!{ Control: this.ctrlKey, Shift: this.shiftKey, Alt: this.altKey, Meta: this.metaKey }[k]; };
export const KeyboardEvent = define("KeyboardEvent", UIEvent, {
  ...keys, key: "", code: "", location: 0, repeat: false, isComposing: false, charCode: 0, keyCode: 0, which: 0,
});
MouseEvent.prototype.getModifierState = KeyboardEvent.prototype.getModifierState = modifier;
const all = {
  Event, UIEvent, MouseEvent, KeyboardEvent,
  FocusEvent: define("FocusEvent", UIEvent, { relatedTarget: null }),
  InputEvent: define("InputEvent", UIEvent, { data: null, inputType: "", isComposing: false }),
  CompositionEvent: define("CompositionEvent", UIEvent, { data: "" }),
  WheelEvent: define("WheelEvent", MouseEvent, { deltaX: 0, deltaY: 0, deltaZ: 0, deltaMode: 0 }),
  PointerEvent: define("PointerEvent", MouseEvent, { pointerId: 0, width: 1, height: 1, pressure: 0, pointerType: "", isPrimary: false }),
  TouchEvent: define("TouchEvent", UIEvent, { ...keys, touches: [], targetTouches: [], changedTouches: [] }),
  AnimationEvent: define("AnimationEvent", Event, { animationName: "", elapsedTime: 0, pseudoElement: "" }),
  TransitionEvent: define("TransitionEvent", Event, { propertyName: "", elapsedTime: 0, pseudoElement: "" }),
  ClipboardEvent: define("ClipboardEvent", Event, { clipboardData: null }),
  DragEvent: define("DragEvent", MouseEvent, { dataTransfer: null }),
  CustomEvent: define("CustomEvent", Event, { detail: null }),
  ErrorEvent: define("ErrorEvent", Event, { message: "", filename: "", lineno: 0, colno: 0, error: null }),
  SubmitEvent: define("SubmitEvent", Event, { submitter: null }),
  ProgressEvent: define("ProgressEvent", Event, { lengthComputable: false, loaded: 0, total: 0 }),
};
Object.assign(globalThis, all);

// リスナーを持つノードは少ないので、配列は必要になってから作る。
export class EventTarget {
  addEventListener(type, fn, opt) {
    if (fn == null) return;
    const capture = captureOf(opt);
    const list = (this.listeners_ ??= []);
    if (list.some((x) => x.type === type && x.fn === fn && x.capture === capture)) return;
    list.push({ type, fn, capture, once: !!opt?.once, passive: !!opt?.passive });
  }
  removeEventListener(type, fn, opt) {
    const capture = captureOf(opt);
    this.listeners_ = this.listeners_?.filter((x) => !(x.type === type && x.fn === fn && x.capture === capture));
  }
  _parent() { return null; }
  _fire(ev, phase) {
    ev.eventPhase = phase;
    ev.currentTarget = this;
    const call = (fn) => { try { return typeof fn === "function" ? fn.call(this, ev) : fn.handleEvent(ev); } catch (e) { host.report(e); } };
    for (const x of this.listeners_ ? [...this.listeners_] : []) {
      if (x.type !== ev.type || (phase === 1) !== x.capture && phase !== 2 || !this.listeners_.includes(x)) continue;
      if (x.once) this.removeEventListener(x.type, x.fn, x.capture);
      ev.passive_ = x.passive;
      call(x.fn);
      ev.passive_ = false;
      if (ev.isTrusted) __jobs();
      if (ev.stoppedNow_) return;
    }
    const on = phase !== 1 && this["on" + ev.type];
    if (typeof on === "function" && call(on) === false) ev.preventDefault();
  }
  // DOM仕様のdispatch。キャプチャ、ターゲット、バブルの順に呼ぶ。
  dispatchEvent(ev) {
    if (!(ev instanceof Event)) throw new TypeError("parameter 1 is not of type 'Event'.");
    const path = [];
    for (let n = this; n; n = n._parent(ev)) path.push(n);
    ev.target = ev.srcElement = this;
    ev.path_ = path;
    ev.stopped_ = ev.stoppedNow_ = false;
    const saved = globalThis.event;
    globalThis.event = ev; // Reactが更新の優先度を決めるのに使う
    const undo = this._before?.(ev);
    for (let i = path.length - 1; i > 0 && !ev.stopped_; i--) path[i]._fire(ev, 1);
    if (!ev.stopped_) this._fire(ev, 2);
    if (ev.bubbles) for (let i = 1; i < path.length && !ev.stopped_; i++) path[i]._fire(ev, 3);
    globalThis.event = saved;
    ev.eventPhase = 0;
    ev.currentTarget = null;
    this._after?.(ev, undo);
    return !ev.defaultPrevented;
  }
}
globalThis.EventTarget = EventTarget;
export const events = all;
