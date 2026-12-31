import { useState } from "react";
import { createHandlers } from "./handlers.js";

export default function Ime() {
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
