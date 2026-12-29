// rows.jsx と同じ1000行のリストを、見える分だけ描画する（仮想スクロール）。
// 高さ600pxの枠に20pxの行が30行見え、上下に5行ずつ余分に描画する。
import { memo, useState } from "react";
import { createRoot } from "react-dom/client";

const H = 20, VIEW = 600, EXTRA = 5;
const Row = memo(({ r, on, pick }) => (
  <li className={on ? "done" : ""} style={{ height: H }}><span>{r.id}</span><a onClick={() => pick(r.id)}>{r.label}</a><button>x</button></li>
));
const make = () => Array.from({ length: 1000 }, (_, i) => ({ id: i + 1, label: "row " + i }));

function App() {
  const [n, setN] = useState(0);
  const [rows, setRows] = useState([]);
  const [sel, pick] = useState(0);
  const [key, setKey] = useState(0);
  const [top, setTop] = useState(0); // 一番上に見えている行
  const from = Math.min(Math.max(0, top - EXTRA), rows.length), to = Math.min(rows.length, top + VIEW / H + EXTRA);
  return (
    <div>
      <button id="inc" onClick={() => setN(n + 1)}>{n}</button>
      <button id="create" onClick={() => setRows(make())}>create</button>
      <button id="update" onClick={() => setRows(rows.map((r, i) => (i % 10 ? r : { ...r, label: r.label + "!" })))}>update</button>
      <button id="select" onClick={() => pick((sel % 1000) + 1)}>select</button>
      <button id="clear" onClick={() => setRows([])}>clear</button>
      <button id="mount" onClick={() => { setRows(make()); setKey(key + 1); }}>mount</button>
      <div id="view" style={{ height: VIEW, overflow: "auto" }} onScroll={(e) => setTop(Math.floor(e.currentTarget.scrollTop / H))}>
        <ul key={key} style={{ boxSizing: "border-box", margin: 0, height: rows.length * H, paddingTop: from * H }}>
          {rows.slice(from, to).map((r) => <Row key={r.id} r={r} on={r.id === sel} pick={pick} />)}
        </ul>
      </div>
    </div>
  );
}

export const start = (root) => createRoot(root).render(<App />);
