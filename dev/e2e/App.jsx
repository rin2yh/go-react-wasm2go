import { useContext, createContext, useEffect, useLayoutEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";

const Theme = createContext("");

const createHandlers = (names, f) => Object.fromEntries(names.map((n) => ["on" + n, (e) => f(e, n)]));

function Portal() {
  const [open, setOpen] = useState(false);
  const [clicks, setClicks] = useState(0);
  return (
    <section onClick={() => setClicks((n) => n + 1)}>
      <button id="open" onClick={() => setOpen(true)}>open</button>
      <output id="bubbled">{clicks}</output>
      {open && createPortal(<div id="modal"><p>{useContext(Theme)}</p><button id="close" onClick={() => setOpen(false)}>close</button></div>, document.body)}
    </section>
  );
}

function Title() {
  const [n, setN] = useState(0);
  return <button id="title" onClick={() => setN(n + 1)}><title>{`title ${n}`}</title>title</button>;
}

const HANDLERS = ["Click", "DoubleClick", "ContextMenu", "MouseDown", "MouseUp", "MouseEnter", "MouseLeave", "MouseMove", "MouseOver", "PointerDown", "PointerUp",
  "PointerMove", "PointerEnter", "TouchStart", "TouchEnd", "Wheel", "KeyDown", "KeyUp", "Focus", "Blur", "Copy", "Paste", "DragStart", "Drop", "AnimationEnd", "TransitionEnd"];
function Events() {
  const [seen, setSeen] = useState({});
  const note = (name, e) => setSeen((s) => (s[name] ? s : { ...s, [name]: detail(e) }));
  const props = createHandlers(HANDLERS, (e, n) => note(n, e));
  return (
    <section>
      <div id="pad" tabIndex={0} draggable {...props} style={{ width: 120, height: 60, transition: "opacity 20ms" }}>pad</div>
      <div id="scroller" onScroll={(e) => note("Scroll", { type: "scroll", clientX: e.currentTarget.scrollTop })} style={{ height: 40, overflow: "auto" }}><div style={{ height: 400 }} /></div>
      <img id="img" alt="" onLoad={(e) => note("Load", e)} onError={(e) => note("Error", e)} src="data:image/gif;base64,R0lGODlhAQABAAAAACw=" />
      <pre id="seen">{JSON.stringify(seen)}</pre>
    </section>
  );
}
const detail = (e) => [e.type, e.clientX ?? null, e.clientY ?? null, e.button ?? null, e.key ?? null, e.deltaY ?? null, e.shiftKey ?? null, e.touches?.length ?? null,
  e.touches?.[0]?.target?.id ?? null, e.clipboardData?.getData("text/plain") ?? null, e.target?.id ?? null];

function Form() {
  const [v, set] = useState({ text: "", check: false, radio: "a", select: "a", area: "" });
  const [sent, setSent] = useState("");
  const on = (k) => (e) => set({ ...v, [k]: k === "check" ? e.target.checked : e.target.value });
  return (
    <form onSubmit={(e) => { e.preventDefault(); const d = new FormData(e.target, e.nativeEvent.submitter); setSent(JSON.stringify([...d])); }}>
      <input id="text" name="text" value={v.text} onChange={(e) => set({ ...v, text: e.target.value.toUpperCase() })} />
      <input id="check" name="check" type="checkbox" checked={v.check} onChange={on("check")} />
      <input id="locked" type="checkbox" checked={false} readOnly />
      {["a", "b"].map((r) => <input key={r} id={`radio-${r}`} type="radio" name="radio" value={r} checked={v.radio === r} onChange={on("radio")} />)}
      <select id="select" name="select" value={v.select} onChange={on("select")}><option>a</option><option>b</option></select>
      <textarea id="area" name="area" value={v.area} onChange={on("area")} />
      <button id="save" name="how" value="save">save</button><button id="draft" name="how" value="draft">draft</button>
      <pre id="values">{JSON.stringify(v)}</pre>
      <pre id="sent">{sent}</pre>
    </form>
  );
}

function List() {
  const [ids, setIds] = useState([1, 2, 3, 4]);
  const input = useRef();
  const [key, setKey] = useState("");
  useEffect(() => { const f = (e) => setKey(e.key); window.addEventListener("keydown", f); return () => window.removeEventListener("keydown", f); }, []);
  return (
    <section>
      <button id="reverse" onClick={() => setIds([...ids].reverse())}>reverse</button>
      <button id="remove" onClick={() => setIds(ids.filter((i) => i % 2))}>remove</button>
      <button id="focus" onClick={() => input.current.focus()}>focus</button>
      <input id="focused" ref={input} />
      <ul id="list">{ids.map((i) => <li key={i} className={`c${i}`}>{i}<svg viewBox="0 0 1 1"><circle r={i} /></svg></li>)}</ul>
      <output id="key">{key}</output>
    </section>
  );
}

function Layout() {
  const box = useRef(null);
  const [got, setGot] = useState(null);
  useLayoutEffect(() => {
    const e = box.current, r = e.getBoundingClientRect(), c = getComputedStyle(e);
    setGot({
      rect: [r.width, r.height, r.right - r.left], rects: e.getClientRects().length, offset: [e.offsetWidth, e.offsetHeight], client: [e.clientWidth, e.clientHeight],
      scroll: [e.scrollWidth, e.scrollHeight], style: [c.display, c.paddingLeft, c.getPropertyValue("font-size")], parent: e.offsetParent.nodeName,
    });
  }, []);
  return (
    <section>
      <div ref={box} style={{ width: 120.5, height: 40, padding: 7, border: "3px solid", overflow: "auto", fontSize: 15 }}><p style={{ width: 300, height: 90, margin: 0 }}>x</p></div>
      <pre id="layout">{JSON.stringify(got)}</pre>
    </section>
  );
}

function Deep() {
  const [seen, setSeen] = useState([]);
  const run = () => {
    const direct = (n) => (n > 0 ? direct(n - 1) + 1 : 0);
    const callback = (n) => (n > 0 ? [n].map((v) => callback(v - 1) + 1)[0] : 0);
    const got = [];
    for (const f of [direct, callback]) {
      try { got.push(f(100000)); } catch (e) { got.push(`${e.name}: ${e.message}`); }
      got.push(f(300));
    }
    setSeen([...seen, got.join(", ")]);
  };
  return <section><button id="deep" onClick={run}>deep</button><pre id="deepest">{JSON.stringify(seen)}</pre></section>;
}

function Ime() {
  const [text, setText] = useState({ plain: "", upper: "", area: "" });
  const [log, setLog] = useState([]);
  const props = (k) => ({
    id: `ime-${k}`, value: text[k],
    onChange: (e) => { const v = e.target.value; record(e); setText((s) => ({ ...s, [k]: k === "upper" ? v.toUpperCase() : v })); },
    ...createHandlers(["CompositionStart", "CompositionUpdate", "CompositionEnd", "BeforeInput"], record),
  });
  const record = (e) => { const entry = [e.type, e.data ?? null, e.nativeEvent.isComposing ?? null, e.target.value]; setLog((l) => [...l, entry]); };
  return <section><input {...props("plain")} /><input {...props("upper")} /><textarea {...props("area")} /><pre id="ime-log">{JSON.stringify(log)}</pre></section>;
}

const SOUND = "data:audio/wav;base64,UklGRqQ+AABXQVZFZm10IBAAAAABAAEAQB8AAEAfAAABAAgAZGF0YYA+AACA" + "gICA".repeat(5333);
const MEDIA = ["LoadStart", "DurationChange", "LoadedMetadata", "LoadedData", "CanPlay", "CanPlayThrough", "VolumeChange", "RateChange", "Seeking", "Seeked", "TimeUpdate", "Play", "Playing", "Pause", "Ended", "Emptied", "Error"];
function Media({ tag: Tag }) {
  const media = useRef(null);
  const [seen, setSeen] = useState({});
  const [muted, setMuted] = useState(false);
  const [src, setSrc] = useState(SOUND);
  const record = (e) => {
    const m = e.currentTarget, at = ["seeking", "seeked", "ended"].includes(e.type) ? m.currentTime : null;
    const got = [m.nodeName, m.paused, m.ended, m.muted, m.volume, m.playbackRate, e.type === "loadstart" ? null : m.duration || null, m.error?.code ?? null, at];
    setSeen((s) => (s[e.type] ? s : { ...s, [e.type]: got }));
  };
  const actions = {
    mute: () => setMuted(true), quiet: () => { media.current.volume = 0.5; }, slow: () => { media.current.playbackRate = 0.5; }, seek: () => { media.current.currentTime = 1; }, tail: () => { media.current.currentTime = 1.9; },
    play: () => media.current.play(), pause: () => media.current.pause(), break: () => setSrc("data:audio/wav;base64,AAAA"),
  };
  return (
    <section>
      <Tag ref={media} src={src} muted={muted} preload="auto" {...createHandlers(MEDIA, record)} />
      {Object.keys(actions).map((k) => <button key={k} id={`${Tag}-${k}`} onClick={actions[k]}>{k}</button>)}
      <pre id={`${Tag}-seen`}>{JSON.stringify(seen)}</pre>
    </section>
  );
}

export default () => <Theme value="themed"><Portal /><Title /><Events /><Form /><List /><Layout /><Deep /><Ime /><Media tag="audio" /><Media tag="video" /></Theme>;
