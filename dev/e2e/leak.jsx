import { Suspense, createContext, useContext, useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { createRoot, hydrateRoot } from "react-dom/client";

const Theme = createContext("");
const known = new WeakMap();
let clicks = 0, seen = 0;

function Field({ i }) {
  const [v, set] = useState("");
  const ref = useRef(null), theme = useContext(Theme);
  useEffect(() => {
    const node = ref.current, showTheme = () => { node.title = theme; };
    known.set(node, { i });
    node.addEventListener("focus", showTheme);
    const o = new ResizeObserver(() => { seen++; });
    o.observe(node);
    return () => o.disconnect();
  }, []);
  return <label><input ref={ref} value={v} onChange={(e) => set(e.target.value)} /><img alt="" onLoad={() => {}} /><a onClick={() => { clicks++; }}>{i}</a></label>;
}

const Page = () => <form>{Array.from({ length: 20 }, (_, i) => <Field key={i} i={i} />)}{createPortal(<p onClick={() => { clicks++; }}>portal</p>, document.body)}</form>;

function App() {
  const [on, set] = useState(true);
  return <Theme value="x"><button id="toggle" onClick={() => set(!on)}>{String(on)}</button>{on && <Page />}</Theme>;
}

const main = document.getElementById("root");
createRoot(main).render(<App />);

const kept = document.createElement("i");
kept.id = "kept";
kept._mark = { n: 1 };
known.set(kept, { i: "kept" });
document.body.append(kept);
document.body.addEventListener("check", (e) => { document.title = `${known.get(e.target)?.i} ${e.target._mark?.n} ${clicks > 0} ${seen > 0}`; });

const loadDetachedImage = () => {
  const image = new Image(), owner = document.createElement("div");
  owner.append(image);
  owner.addEventListener("load", (e) => { owner._n = (owner._n ?? 0) + 1; document.body.dataset.loaded = owner._n + e.target.tagName; }, true);
  image.src = "slow.svg";
};
loadDetachedImage();

document.addEventListener("roots", () => {
  const box = document.createElement("section"), root = createRoot(box);
  document.body.append(box);
  root.render(<Field i={0} />);
  setTimeout(() => { root.unmount(); box.remove(); }, 0);
});

const pending = Array.from({ length: 20 }, (_, i) => `<!--$~--><template id="B:${i}"></template><p>wait</p><!--/$-->`).join("");
let retries = 0;
document.addEventListener("roots", () => {
  const box = document.createElement("section");
  box.innerHTML = pending;
  document.body.append(box);
  const root = hydrateRoot(box, Array.from({ length: 20 }, (_, i) => <Suspense key={i} fallback={<p>wait</p>}><Field i={i} /></Suspense>));
  const leave = () => {
    if (typeof box.firstChild._reactRetry !== "function") { setTimeout(leave, 5); return; }
    document.body.dataset.retries = ++retries;
    root.unmount();
    box.remove();
  };
  setTimeout(leave, 0);
});
