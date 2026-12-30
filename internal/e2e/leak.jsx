// 画面の出し入れを繰り返して、使い終えたものが残らないことを確かめる（leak_test.go）
import { createContext, useContext, useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { createRoot } from "react-dom/client";

const Theme = createContext("");
const known = new WeakMap(); // 要素に情報を付ける、よくある使い方
let clicks = 0, seen = 0, loaded = 0;

function Field({ i }) {
  const [v, set] = useState("");
  const ref = useRef(null), theme = useContext(Theme);
  useEffect(() => {
    const node = ref.current, listener = () => { node.title = theme; };
    known.set(node, { i });
    node.addEventListener("focus", listener); // 外さない。要素と一緒に消えるはずのもの
    const o = new ResizeObserver(() => { seen++; });
    o.observe(node);
    return () => o.disconnect();
  }, []);
  return <label><input ref={ref} value={v} onChange={(e) => set(e.target.value)} /><img alt="" onLoad={() => { loaded++; }} /><a onClick={() => { clicks++; }}>{i}</a></label>;
}

const Page = () => <form>{Array.from({ length: 20 }, (_, i) => <Field key={i} i={i} />)}{createPortal(<p onClick={() => { clicks++; }}>portal</p>, document.body)}</form>;

function App() {
  const [on, set] = useState(true);
  return <Theme value="x"><button id="toggle" onClick={() => set(!on)}>{String(on)}</button>{on && <Page />}</Theme>;
}

const main = document.getElementById("root");
createRoot(main).render(<App />);

// 画面にある要素の情報は、JSから参照がなくても残る
const kept = document.createElement("i");
kept.id = "kept";
kept._mark = { n: 1 };
known.set(kept, { i: "kept" });
document.body.append(kept);
document.body.addEventListener("check", (e) => { document.title = `${known.get(e.target)?.i} ${e.target._mark?.n} ${clicks > 0} ${seen > 0}`; });

// 画面に出していない要素でも、ブラウザが使っている間は、リスナーが動く
(() => {
  const image = new Image(), owner = document.createElement("div");
  owner.append(image);
  owner.addEventListener("load", (e) => { owner._n = (owner._n ?? 0) + 1; document.body.dataset.loaded = owner._n + e.target.tagName; }, true);
  image.src = "slow.svg";
})();

// 別のルートを作って、閉じる
document.addEventListener("roots", () => {
  const box = document.createElement("section"), root = createRoot(box);
  document.body.append(box);
  root.render(<Field i={0} />);
  setTimeout(() => { root.unmount(); box.remove(); }, 0);
});
