import { useState } from "react";

export default function Form() {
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
