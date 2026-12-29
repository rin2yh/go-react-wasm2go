import { memo, useState } from "react";
const Row = memo(({ r, on, pick }) => <li className={on ? "done" : ""}><span>{r.id}</span><a onClick={() => pick(r.id)}>{r.label}</a><button>x</button></li>);
export default function App() {
  const [n, setN] = useState(0), [rows, setRows] = useState([]), [sel, pick] = useState(0);
  return <div>
    <button id="inc" onClick={() => setN(n + 1)}>{n}</button>
    <button id="create" onClick={() => setRows(Array.from({ length: 1000 }, (_, i) => ({ id: i + 1, label: "row " + i })))}>c</button>
    <button id="update" onClick={() => setRows(rows.map((r, i) => (i % 10 ? r : { ...r, label: r.label + "!" })))}>u</button>
    <button id="select" onClick={() => pick((sel % 1000) + 1)}>s</button>
    <button id="clear" onClick={() => setRows([])}>x</button>
    <ul>{rows.map((r) => <Row key={r.id} r={r} on={r.id === sel} pick={pick} />)}</ul>
  </div>;
}
