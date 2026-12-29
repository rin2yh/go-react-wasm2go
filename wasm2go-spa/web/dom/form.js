import { op, PROP, FLAG } from "./loop.js";
import { events } from "./events.js";
import { HTMLElement, reflect, reflectURL, register } from "./element.js";
import { select } from "./selector.js";

const fire = (el, type, C = events.Event, init) => el.dispatchEvent(new C(type, { bubbles: true, cancelable: type === "submit" || type === "reset", ...init }));
const TYPES = new Set(("button checkbox color date datetime-local email file hidden image month number password radio range reset "
  + "search submit tel text time url week").split(" "));
const FIXED = new Set("hidden submit image reset button".split(" ")); // valueが常に属性そのもの
const TEXT = new Set("text search url tel email password".split(" "));

class FormControl extends HTMLElement {
  get form() { return this.getAttribute("form") ? document.getElementById(this.getAttribute("form")) : this.closest("form"); }
  _dirtyValue(v) { this.value_ = v; op(PROP, this.id_, "value", v); }
}
reflect(FormControl, "name", "disabled required");

class HTMLInputElement extends FormControl {
  get type() { const t = (this.getAttribute("type") ?? "").toLowerCase(); return TYPES.has(t) ? t : "text"; }
  set type(v) { this._set("type", v); }
  get value() {
    const t = this.type, a = this.getAttribute("value");
    if (t === "checkbox" || t === "radio") return a ?? "on";
    if (FIXED.has(t)) return a ?? "";
    if (t === "file") return "";
    return this.value_ ?? this._clean(a ?? "");
  }
  set value(v) {
    v = v == null ? "" : String(v);
    const t = this.type;
    if (t === "checkbox" || t === "radio" || FIXED.has(t)) return this._set("value", v);
    if (t === "file") return;
    this._dirtyValue(this._clean(v));
  }
  _clean(v) {
    const t = this.type;
    if (TEXT.has(t)) return v.replace(/[\r\n]/g, "");
    if (t === "number") return /^-?(\d+(\.\d+)?|\.\d+)([eE][-+]?\d+)?$/.test(v) ? v : "";
    if (t === "color") return /^#[0-9a-f]{6}$/i.test(v) ? v.toLowerCase() : "#000000";
    if (t === "range") {
      const num = (n, d) => { const x = parseFloat(this.getAttribute(n)); return isNaN(x) ? d : x; };
      const min = num("min", 0), max = num("max", 100), x = parseFloat(v);
      return String(isNaN(x) ? (max < min ? min : min + (max - min) / 2) : Math.min(Math.max(x, min), Math.max(min, max)));
    }
    return v;
  }
  _attr(n) { if (n === "type" && this.value_ !== undefined) this.value_ = this._clean(this.value_); if (n === "checked" && this.checked_ === undefined && this.checked) this._only(); }
  get checked() { return this.checked_ ?? this.hasAttribute("checked"); }
  set checked(v) { this._setChecked(!!v); }
  // Reactはノードごとにcheckedのsetterを差し替えて変更を追う。既定動作はそれを通さず、ここを直接呼ぶ。
  _setChecked(v) { this.checked_ = v; op(FLAG, this.id_, "checked", v ? 1 : 0); if (v) this._only(); }
  _group() {
    if (this.type !== "radio" || !this.name) return [];
    const f = this.form;
    return select(f ?? this.getRootNode(), "input").filter((e) => e !== this && e.type === "radio" && e.name === this.name && e.form === f);
  }
  // 同じグループの他のラジオを外す。本物のDOMでは自動で外れるので、操作は送らない。
  _only() { for (const e of this._group()) if (e.checked) e.checked_ = false; }
  _inserted() { super._inserted(); if (this.type === "radio" && this.checked) this._only(); }
  _preActivate() {
    const t = this.type;
    if (t === "checkbox") { const was = this.checked; this._setChecked(!was); return { was }; }
    if (t === "radio") { const was = this.checked, prev = this._group().find((e) => e.checked); this._setChecked(true); return { was, prev }; }
  }
  _cancelActivate(s) { if (s) { this._setChecked(s.was); s.prev?._setChecked(true); } }
  _activate(ev, state) {
    const t = this.type;
    if (t === "checkbox" || t === "radio") {
      if (this.isConnected && !(t === "radio" && state.was)) { fire(this, "input", events.InputEvent); fire(this, "change"); }
    } else if (t === "submit" || t === "image") this.form?.requestSubmit(this);
    else if (t === "reset") this.form?.reset();
  }
  _sync(d) {
    if (d.value !== undefined && this.type !== "checkbox" && this.type !== "radio" && !FIXED.has(this.type)) this.value_ = d.value;
    if (d.checked !== undefined) { this.checked_ = d.checked; if (d.checked) this._only(); }
  }
  _clone() { const n = super._clone(); n.value_ = this.value_; n.checked_ = this.checked_; return n; }
  _reset() { this.value_ = this.checked_ = undefined; }
  get selectionStart() { return TEXT.has(this.type) ? this.start_ ?? this.value.length : null; }
  set selectionStart(v) { this.start_ = v; }
  get selectionEnd() { return TEXT.has(this.type) ? this.end_ ?? this.value.length : null; }
  set selectionEnd(v) { this.end_ = v; }
  setSelectionRange(a, b) { this.start_ = a; this.end_ = b; }
  select() { this.setSelectionRange(0, this.value.length); }
}
reflect(HTMLInputElement, "defaultValue placeholder min max step pattern accept alt", "defaultChecked readOnly multiple");

reflectURL(HTMLInputElement, "src formAction");

class HTMLTextAreaElement extends FormControl {
  get type() { return "textarea"; }
  get value() { return this.value_ ?? this.textContent; }
  set value(v) { this._dirtyValue((v == null ? "" : String(v)).replace(/\r\n?/g, "\n")); }
  get defaultValue() { return this.textContent; }
  set defaultValue(v) { this.textContent = v; }
  _sync(d) { if (d.value !== undefined) this.value_ = d.value; }
  _reset() { this.value_ = undefined; }
}
reflect(HTMLTextAreaElement, "placeholder", "readOnly");

class HTMLSelectElement extends FormControl {
  get type() { return this.multiple ? "select-multiple" : "select-one"; }
  get options() { return select(this, "option"); }
  get length() { return this.options.length; }
  get selectedOptions() { return this.options.filter((o) => o.selected); }
  get selectedIndex() { return this.options.findIndex((o) => o.selected); }
  set selectedIndex(i) { this.options.forEach((o, k) => { o.selected = k === i; }); }
  get value() { return this.selectedOptions[0]?.value ?? ""; }
  set value(v) { const o = this.options.find((o) => o.value === String(v)); for (const x of this.options) x.sel_ = x === o; op(PROP, this.id_, "value", String(v)); }
  // 単一選択で何も選ばれていないときは、無効でない最初の選択肢が選ばれた扱いになる。
  _picked() {
    const all = this.options, on = all.filter((o) => o.sel_ ?? o.hasAttribute("selected"));
    if (on.length) return on.at(-1);
    return +(this.getAttribute("size") || 1) > 1 || this.unset_ ? undefined : all.find((o) => !o.disabled && !o.parentElement.disabled);
  }
  _sync(d) { if (d.value !== undefined && !this.multiple) for (const o of this.options) o.sel_ = o.value === d.value; }
  _reset() { for (const o of this.options) o.sel_ = undefined; }
}
reflect(HTMLSelectElement, "", "multiple");

class HTMLOptionElement extends HTMLElement {
  get value() { return this.getAttribute("value") ?? this.textContent.trim().replace(/\s+/g, " "); }
  set value(v) { this._set("value", v); }
  get text() { return this.textContent.trim().replace(/\s+/g, " "); }
  get _select() { return this.closest("select"); }
  get index() { return this._select?.options.indexOf(this) ?? 0; }
  get selected() {
    const s = this._select;
    return s && !s.multiple ? s._picked() === this : this.sel_ ?? this.hasAttribute("selected");
  }
  set selected(v) {
    const s = this._select;
    if (v && s && !s.multiple) for (const o of s.options) o.sel_ = false;
    this.sel_ = !!v;
    op(FLAG, this.id_, "selected", v ? 1 : 0);
  }
}
reflect(HTMLOptionElement, "label", "disabled defaultSelected");
class HTMLOptGroupElement extends HTMLElement {}
reflect(HTMLOptGroupElement, "label", "disabled");

class HTMLButtonElement extends FormControl {
  get type() { const t = this.getAttribute("type"); return t === "button" || t === "reset" ? t : "submit"; }
  set type(v) { this._set("type", v); }
  _activate() { if (this.type === "submit") this.form?.requestSubmit(this); else if (this.type === "reset") this.form?.reset(); }
}
reflect(HTMLButtonElement, "value formMethod formTarget");
reflectURL(HTMLButtonElement, "formAction");

class HTMLFormElement extends HTMLElement {
  get elements() {
    const list = select(document, "button, input, select, textarea").filter((e) => e.form === this);
    for (const e of [...list].reverse()) for (const k of [e.name, e.id]) if (k && !(k in list)) list[k] = e;
    return list;
  }
  get method() { const m = (this.getAttribute("method") ?? "").toLowerCase(); return m === "post" || m === "dialog" ? m : "get"; }
  set method(v) { this._set("method", v); }
  requestSubmit(submitter = null) { if (this.isConnected) fire(this, "submit", events.SubmitEvent, { submitter: submitter === this ? null : submitter }); }
  submit() {}
  reset() { if (fire(this, "reset")) for (const e of this.elements) e._reset?.(); }
}
reflect(HTMLFormElement, "name target encType");
reflectURL(HTMLFormElement, "action");

class HTMLLabelElement extends HTMLElement {
  get control() { return this.htmlFor ? document.getElementById(this.htmlFor) : this.querySelector("button, input, select, textarea"); }
  _activate(ev) { const c = this.control; if (c && !c.contains(ev.target)) c.click(); }
}
reflect(HTMLLabelElement, "htmlFor");

register("input", HTMLInputElement);
register("textarea", HTMLTextAreaElement);
register("select", HTMLSelectElement);
register("option", HTMLOptionElement);
register("optgroup", HTMLOptGroupElement);
register("button", HTMLButtonElement);
register("form", HTMLFormElement);
register("label", HTMLLabelElement);

globalThis.FormData = class FormData {
  constructor(form, submitter) {
    this.list_ = [];
    for (const e of form?.elements ?? []) {
      if (!e.name || e.disabled) continue;
      const t = e.type;
      if (t === "image" && e === submitter) { this.append(e.name + ".x", 0); this.append(e.name + ".y", 0); continue; }
      if (t === "submit" || t === "button" || t === "reset" || t === "image" ? e !== submitter : (t === "checkbox" || t === "radio") && !e.checked) continue;
      if (e.localName === "select") for (const o of e.selectedOptions) this.append(e.name, o.value);
      else this.append(e.name, e.value);
    }
    if (form) { const ev = new events.Event("formdata", { bubbles: true }); ev.formData = this; form.dispatchEvent(ev); }
  }
  append(k, v) { this.list_.push([String(k), typeof v === "object" && v !== null ? v : String(v)]); }
  delete(k) { this.list_ = this.list_.filter((x) => x[0] !== k); }
  set(k, v) { const i = this.list_.findIndex((x) => x[0] === k); this.delete(k); this.append(k, v); if (i >= 0) this.list_.splice(i, 0, this.list_.pop()); }
  get(k) { return this.list_.find((x) => x[0] === k)?.[1] ?? null; }
  getAll(k) { return this.list_.filter((x) => x[0] === k).map((x) => x[1]); }
  has(k) { return this.list_.some((x) => x[0] === k); }
  forEach(f) { for (const [k, v] of this.list_) f(v, k, this); }
  keys() { return this.list_.map((x) => x[0]).values(); }
  values() { return this.list_.map((x) => x[1]).values(); }
  entries() { return this.list_.map((x) => [...x]).values(); }
  [Symbol.iterator]() { return this.entries(); }
};
