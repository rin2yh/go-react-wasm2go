import { useLayoutEffect, useRef, useState } from "react";

export default function Layout() {
  const box = useRef(null);
  const [got, setGot] = useState(null);
  useLayoutEffect(() => {
    const e = box.current, r = e.getBoundingClientRect(), c = getComputedStyle(e);
    setGot({
      rect: [r.width, r.height, r.right - r.left], rects: e.getClientRects().length, offset: [e.offsetWidth, e.offsetHeight], client: [e.clientWidth, e.clientHeight],
      scroll: [e.scrollWidth, e.scrollHeight], style: [c.display, c.paddingLeft, c.getPropertyValue("font-size")], parent: e.offsetParent.nodeName,
    });
  }, []);
  return (
    <section>
      <div ref={box} style={{ width: 120.5, height: 40, padding: 7, border: "3px solid", overflow: "auto", fontSize: 15 }}><p style={{ width: 300, height: 90, margin: 0 }}>x</p></div>
      <pre id="layout">{JSON.stringify(got)}</pre>
    </section>
  );
}
