import { build } from "esbuild";
import fs from "node:fs";
import path from "node:path";

const here = import.meta.dirname, dist = path.join(here, "dist");
fs.rmSync(dist, { recursive: true, force: true });
fs.mkdirSync(dist, { recursive: true });
const write = (name, scripts, body = `<div id="root"></div>`) => fs.writeFileSync(path.join(dist, name + ".html"), `<!DOCTYPE html><meta charset="utf-8"><title>page</title><body>${body}${scripts}`);
const go = (name, wasm, body) => write(name, `<script src="wasm_exec.js"></script><script>
const go = new Go();
WebAssembly.instantiateStreaming(fetch("${wasm}"), go.importObject).then((r) => go.run(r.instance));
</script>`, body);
const bundle = (name, entry) => build({ entryPoints: [path.join(here, entry)], outfile: path.join(dist, name + ".js"), bundle: true, minify: true, format: "iife", jsx: "automatic", define: { "process.env.NODE_ENV": '"production"' }, logLevel: "error" });
for (const [name, entry] of [["app", "main.jsx"], ["leak", "leak.jsx"]]) {
  await bundle(name, entry);
  write(name + "-plain", `<script src="${name}.js"></script>`);
  go(name + "-go", name + ".wasm");
  write(name + "-raw", `<script src="raw.js"></script><script>startRaw("${name}-raw.wasm");</script>`);
}
go("todo-jsx", "todo-jsx.wasm");
go("todo-go", "todo-go.wasm");
const places = `<main><div id="root"></div><div id="second"></div><div id="dialogs"></div></main>`;
await bundle("features", "../features/main.jsx");
write("features-plain", `<script src="features.js"></script>`, places);
go("features-go", "features-go.wasm", places);
