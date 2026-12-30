import { createContext, useContext, useEffect, useMemo, useReducer, useRef, useState, version } from "react";
import { createRoot } from "react-dom/client";

const Todos = createContext(null);

function reducer(todos, a) {
  switch (a.type) {
    case "add": return [...todos, { id: Math.max(0, ...todos.map((t) => t.id)) + 1, text: a.text, done: false }];
    case "toggle": return todos.map((t) => (t.id === a.id ? { ...t, done: !t.done } : t));
    case "remove": return todos.filter((t) => t.id !== a.id);
  }
}

function TodoPage() {
  const { todos, dispatch } = useContext(Todos);
  const [text, setText] = useState("");
  const [filter, setFilter] = useState("all");
  const input = useRef(null);
  const shown = useMemo(() => todos.filter((t) => filter === "all" || t.done === (filter === "done")), [todos, filter]);
  const submit = (e) => {
    e.preventDefault();
    if (!text.trim()) return;
    dispatch({ type: "add", text: text.trim() });
    setText("");
    input.current.focus();
  };
  return (
    <section>
      <form onSubmit={submit}>
        <input id="todo-text" ref={input} aria-label="New TODO" placeholder="What needs to be done?" value={text} onChange={(e) => setText(e.target.value)} />
        <button id="todo-add" disabled={!text.trim()}>Add</button>
      </form>
      <div className="filters">
        {[["all", "All"], ["open", "Open"], ["done", "Done"]].map(([k, l]) => (
          <button key={k} type="button" id={`filter-${k}`} aria-pressed={filter === k} onClick={() => setFilter(k)}>{l}</button>
        ))}
      </div>
      <ul>
        {shown.map((t) => (
          <li key={t.id}>
            <label className={t.done ? "done" : undefined}>
              <input type="checkbox" checked={t.done} onChange={() => dispatch({ type: "toggle", id: t.id })} />
              {t.text}
            </label>
            <button type="button" aria-label={`Delete ${t.text}`} onClick={() => dispatch({ type: "remove", id: t.id })}>Delete</button>
          </li>
        ))}
      </ul>
      <p className="note">{todos.filter((t) => !t.done).length} left</p>
    </section>
  );
}

function CounterPage() {
  const [n, setN] = useState(0);
  return (
    <section className="big">
      <output id="count">{n}</output>
      <div>
        <button type="button" id="dec" onClick={() => setN((v) => v - 1)}>−1</button>
        <button type="button" id="inc" onClick={() => setN((v) => v + 1)}>+1</button>
      </div>
    </section>
  );
}

function TimerPage() {
  const [sec, setSec] = useState(0);
  const [on, setOn] = useState(true);
  useEffect(() => {
    if (!on) return;
    const id = setInterval(() => setSec((s) => s + 1), 1000);
    return () => clearInterval(id);
  }, [on]);
  return (
    <section className="big">
      <output id="sec">{sec} s</output>
      <div><button type="button" id="timer" onClick={() => setOn(!on)}>{on ? "Stop" : "Resume"}</button></div>
    </section>
  );
}

const pages = { todo: ["TODO", TodoPage], counter: ["Counter", CounterPage], timer: ["Timer", TimerPage] };

function App() {
  const [page, setPage] = useState("todo");
  const [todos, dispatch] = useReducer(reducer, [
    { id: 1, text: "Convert React to C", done: true },
    { id: 2, text: "Turn it into Go with wasm2go", done: true },
    { id: 3, text: "Try clicking here", done: false },
  ]);
  const Page = pages[page][1];
  return (
    <Todos.Provider value={{ todos, dispatch }}>
      <nav>
        {Object.entries(pages).map(([k, [label]]) => (
          <button key={k} type="button" id={`nav-${k}`} aria-current={page === k ? "page" : undefined} onClick={() => setPage(k)}>{label}</button>
        ))}
      </nav>
      <Page />
      <p className="note">React {version}</p>
    </Todos.Provider>
  );
}

createRoot(document.getElementById("root")).render(<App />);
