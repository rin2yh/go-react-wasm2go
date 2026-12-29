// 1000行のリスト。行はmemo化してある。
// create は既存のulへの追加、mount はulごとの作り直し。
import { memo, useState } from "react";
import { createRoot } from "react-dom/client";

const Row = memo(({ r, on, pick }) => (
  <li className={on ? "done" : ""}><span>{r.id}</span><a onClick={() => pick(r.id)}>{r.label}</a><button>x</button></li>
));
const make = () => Array.from({ length: 1000 }, (_, i) => ({ id: i + 1, label: "row " + i }));

function App() {
  const [n, setN] = useState(0);
  const [rows, setRows] = useState([]);
  const [sel, pick] = useState(0);
  const [key, setKey] = useState(0);
  return (
    <div>
      <button id="inc" onClick={() => setN(n + 1)}>{n}</button>
      <button id="create" onClick={() => setRows(make())}>create</button>
      <button id="update" onClick={() => setRows(rows.map((r, i) => (i % 10 ? r : { ...r, label: r.label + "!" })))}>update</button>
      <button id="select" onClick={() => pick((sel % 1000) + 1)}>select</button>
      <button id="clear" onClick={() => setRows([])}>clear</button>
      <button id="mount" onClick={() => { setRows(make()); setKey(key + 1); }}>mount</button>
      <ul key={key}>{rows.map((r) => <Row key={r.id} r={r} on={r.id === sel} pick={pick} />)}</ul>
    </div>
  );
}

export const start = (root) => createRoot(root).render(<App />);
