// e2e/App.jsx を、素のReact用のJSとGo版用のバイトコードにまとめる。wasm2go-spa で実行する。
import { build } from "esbuild";
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";

const here = import.meta.dirname, dist = path.join(here, "dist");
fs.rmSync(dist, { recursive: true, force: true });
fs.mkdirSync(dist, { recursive: true });
const app = (host) => `${host}\nimport { jsx } from "react/jsx-runtime";\nimport { createRoot } from "react-dom/client";\nimport App from "./App.jsx";\ncreateRoot(host).render(jsx(App, {}));`;
for (const [name, host] of [["plain", `const host = document.getElementById("root");`], ["go", `import { createHostRoot } from "../web/dom/index.js";\nconst host = createHostRoot();`]])
  await build({ stdin: { contents: app(host), resolveDir: here }, outfile: path.join(dist, name + ".js"), bundle: true, minify: true, format: "iife", jsx: "automatic",
    define: { "process.env.NODE_ENV": '"production"' }, logLevel: "error" });
execFileSync(path.join(here, "../bin/qjsc"), ["-b", "-C", "-P", "-s", "-s", "-o", path.join(dist, "app.qjsbc"), path.join(dist, "go.js")]);
const page = (scripts) => `<!DOCTYPE html><meta charset="utf-8"><title>page</title><body><div id="root"></div>${scripts}`;
fs.writeFileSync(path.join(dist, "plain.html"), page(`<script src="plain.js"></script>`));
fs.writeFileSync(path.join(dist, "go.html"), page(`<script src="../../site/wasm_exec.js"></script><script>
onGoError = (e) => console.error(e); onGoCommit = () => {};
(async () => {
  appBundle = new Uint8Array(await (await fetch("app.qjsbc")).arrayBuffer());
  const go = new Go();
  go.run((await WebAssembly.instantiateStreaming(fetch("../../site/app.wasm"), go.importObject)).instance);
})();
</script>`));
