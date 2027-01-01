import { createPortal } from "react-dom";
import { createRoot, hydrateRoot } from "react-dom/client";
import { table } from "./table.js";

const roots = {};
const Portal = ({ at, children }) => createPortal(children, typeof at === "string" ? document.getElementById(at) : at);
table[21] = () => Portal;
table[11] = (id, el) => { (roots[id] ??= createRoot(document.getElementById(id))).render(el); };
table[18] = (id, el) => {
  const at = document.getElementById(id);
  if (!roots[id] && (at.firstElementChild || at.textContent)) roots[id] = hydrateRoot(at, el);
  else table[11](id, el);
};
