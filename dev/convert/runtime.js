import { createRoot, hydrateRoot } from "react-dom/client";
import { table } from "./table.js";

const roots = {};
table[11] = (id, el) => { (roots[id] ??= createRoot(document.getElementById(id))).render(el); };
table[18] = (id, el) => {
  const at = document.getElementById(id);
  if (roots[id]) roots[id].render(el);
  else if (at.firstElementChild || at.textContent) roots[id] = hydrateRoot(at, el);
  else (roots[id] = createRoot(at)).render(el);
};
