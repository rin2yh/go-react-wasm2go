import { Suspense, createContext, use, useDeferredValue, useEffect, useRef, useState, useSyncExternalStore, useTransition } from "react";
import { createPortal } from "react-dom";
import { createRoot } from "react-dom/client";

let arrive = () => {};
const load = (name) => new Promise((resolve) => { arrive = () => resolve(`${name} 日本語`); });
const first = load("home");

const store = { count: 0, listeners: new Set() };
const subscribe = (onChange) => { store.listeners.add(onChange); return () => store.listeners.delete(onChange); };
const count = () => store.count;
const add = () => { store.count++; for (const f of store.listeners) f(); };

const Theme = createContext("light");

function Page({ from, dark }) {
  const text = use(from);
  return <article id="page">{text}{dark && <b>{use(Theme)}</b>}</article>;
}

function Tabs() {
  const [from, setFrom] = useState(first);
  const [pending, start] = useTransition();
  const [dark, setDark] = useState(false);
  return (
    <section>
      <output id="pending">{String(pending)}</output>
      <button id="move" onClick={() => start(() => setFrom(load("news")))}>move</button>
      <button id="reload" onClick={() => setFrom(load("again"))}>reload</button>
      <button id="dark" onClick={() => setDark(!dark)}>dark</button>
      <button id="arrive" onClick={() => arrive()}>arrive</button>
      <Suspense fallback={<p id="wait">wait</p>}><Page from={from} dark={dark} /></Suspense>
    </section>
  );
}

function Dialog() {
  const [open, setOpen] = useState(false);
  const [clicks, setClicks] = useState(0);
  const input = useRef(null);
  useEffect(() => { if (open) input.current.focus(); }, [open]);
  return (
    <section onClick={() => setClicks((n) => n + 1)}>
      <button id="open" onClick={() => setOpen(true)}>open</button>
      <output id="clicks">{clicks}</output>
      {open && createPortal(<form id="dialog"><input id="name" ref={input} /><button id="close" type="button" onClick={() => setOpen(false)}>{use(Theme)}</button></form>, document.getElementById("dialogs"))}
    </section>
  );
}

function Search() {
  const [text, setText] = useState("");
  const query = useDeferredValue(text);
  return <section><input id="search" value={text} onChange={(e) => setText(e.target.value)} /><output id="query">{query}</output></section>;
}

function Count() {
  const n = useSyncExternalStore(subscribe, count);
  return <button id="add" onClick={add}>{n}</button>;
}

createRoot(document.getElementById("root")).render(<Theme value="dark"><Tabs /><Dialog /><Search /><Count /></Theme>);
createRoot(document.getElementById("second")).render(<><Dialog /><Count /></>);
