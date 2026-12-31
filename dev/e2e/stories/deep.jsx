import { useState } from "react";

export default function Deep() {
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
