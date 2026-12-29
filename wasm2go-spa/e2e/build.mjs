// e2e/App.jsx を、素のReact用のJSとGo版用のバイトコードにまとめる。wasm2go-spa で実行する。
import { build } from "esbuild";
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";

const here = import.meta.dirname, dist = path.join(here, "dist");
fs.rmSync(dist, { recursive: true, force: true });
fs.mkdirSync(dist, { recursive: true });
const app = (host) => `${host}\nimport { jsx } from "react/jsx-runtime";\nimport { createRoot } from "react-dom/client";\nimport App from "./App.jsx";\ncreateRoot(host).render(jsx(App, {}));`;
await build({ stdin: { contents: app(`const host = document.getElementById("root");`), resolveDir: here }, outfile: path.join(dist, "app.js"), bundle: true, minify: true, format: "iife", jsx: "automatic",
  define: { "process.env.NODE_ENV": '"production"' }, logLevel: "error" });
execFileSync(path.join(here, "../bin/qjsc"), ["-b", "-C", "-P", "-s", "-s", "-o", path.join(dist, "app.qjsbc"), path.join(dist, "app.js")]);
const page = (scripts) => `<!DOCTYPE html><meta charset="utf-8"><title>page</title><body><div id="root"></div>${scripts}`;
fs.writeFileSync(path.join(dist, "plain.html"), page(`<script src="app.js"></script>`));
const go = (wasm, bundle = "") => page(`<script src="../../site/wasm_exec.js"></script><script>
(async () => {
  ${bundle}
  const go = new Go();
  go.run((await WebAssembly.instantiateStreaming(fetch("../../site/${wasm}"), go.importObject)).instance);
})();
</script>`);
fs.writeFileSync(path.join(dist, "go.html"), go("app.wasm", `appBundle = new Uint8Array(await (await fetch("app.qjsbc")).arrayBuffer());`));
// 同じTODOアプリの、JSXで書いたものとGoで書いたもの
fs.writeFileSync(path.join(dist, "todo-jsx.html"), go("app.wasm"));
fs.writeFileSync(path.join(dist, "todo-go.html"), go("go-app.wasm"));
