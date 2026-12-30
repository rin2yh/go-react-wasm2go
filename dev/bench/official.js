import * as React from "react";
import { flushSync } from "react-dom";
import { createRoot } from "react-dom/client";

let root;
window.React = React;
window.ReactDOM = { render: (el, container) => { root ??= createRoot(container); flushSync(() => root.render(el)); } };
const actions = { mount: () => window.render(), update: () => window.render(), unmount: () => { flushSync(() => root.unmount()); root = null; } };

export const steps = ["mount", "update", "unmount"];
export function prepare(host) {
  for (const id of steps) {
    const b = document.createElement("button");
    b.setAttribute("id", id);
    b.addEventListener("click", actions[id]);
    host.appendChild(b);
  }
  const app = document.createElement("div");
  app.setAttribute("id", "app");
  host.appendChild(app);
}
