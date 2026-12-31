import { useState } from "react";
import { createHandlers } from "./handlers.js";

const HANDLERS = ["Click", "DoubleClick", "ContextMenu", "MouseDown", "MouseUp", "MouseEnter", "MouseLeave", "MouseMove", "MouseOver", "PointerDown", "PointerUp",
  "PointerMove", "PointerEnter", "TouchStart", "TouchEnd", "Wheel", "KeyDown", "KeyUp", "Focus", "Blur", "Copy", "Paste", "DragStart", "Drop", "AnimationEnd", "TransitionEnd"];
export default function Events() {
  const [seen, setSeen] = useState({});
  const note = (name, e) => setSeen((s) => (s[name] ? s : { ...s, [name]: detail(e) }));
  const props = createHandlers(HANDLERS, (e, n) => note(n, e));
  return (
    <section>
      <div id="pad" tabIndex={0} draggable {...props} style={{ width: 120, height: 60, transition: "opacity 20ms" }}>pad</div>
      <div id="scroller" onScroll={(e) => note("Scroll", { type: "scroll", clientX: e.currentTarget.scrollTop })} style={{ height: 40, overflow: "auto" }}><div style={{ height: 400 }} /></div>
      <img id="img" alt="" onLoad={(e) => note("Load", e)} onError={(e) => note("Error", e)} src="data:image/gif;base64,R0lGODlhAQABAAAAACw=" />
      <pre id="seen">{JSON.stringify(seen)}</pre>
    </section>
  );
}
const detail = (e) => [e.type, e.clientX ?? null, e.clientY ?? null, e.button ?? null, e.key ?? null, e.deltaY ?? null, e.shiftKey ?? null, e.touches?.length ?? null,
  e.touches?.[0]?.target?.id ?? null, e.clipboardData?.getData("text/plain") ?? null, e.target?.id ?? null];
