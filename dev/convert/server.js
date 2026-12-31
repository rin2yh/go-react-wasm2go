import { runTasks } from "./web.js";
import { renderToReadableStream } from "../node_modules/react-dom/cjs/react-dom-server.browser.production.js";
import { table } from "./table.js";

const binary = (bytes) => {
  let s = "";
  for (let i = 0; i < bytes.length; i++) s += String.fromCharCode(bytes[i]);
  return s;
};

table[19] = (el) => {
  const r = { chunks: [], done: false, error: undefined, ready: false, flowing: false, stream: undefined };
  const fail = (e) => { r.error = e; r.done = true; };
  renderToReadableStream(el, { onError: (e) => { r.error ??= e; } }).then((stream) => {
    r.stream = stream;
    stream.allReady.then(() => { r.ready = true; }, fail);
  }, fail);
  return r;
};
table[20] = (r) => {
  const ran = runTasks();
  if (r.stream && !r.flowing && r.ready) {
    r.flowing = true;
    r.stream.source.pull({ enqueue: (c) => { r.chunks.push(binary(c)); }, close: () => { r.done = true; }, error: fail(r) });
  }
  const out = r.chunks.join("");
  r.chunks = [];
  return [out, r.done, ran, r.error];
};
const fail = (r) => (e) => { r.error = e; r.done = true; };
