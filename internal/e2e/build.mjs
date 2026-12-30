// e2eのページと、素のReact用のJSを作る。Go版のwasmは、test.sh が作る。
import { build } from "esbuild";
import fs from "node:fs";
import path from "node:path";

const here = import.meta.dirname, dist = path.join(here, "dist");
fs.rmSync(dist, { recursive: true, force: true });
fs.mkdirSync(dist, { recursive: true });
const write = (name, scripts) => fs.writeFileSync(path.join(dist, name + ".html"), `<!DOCTYPE html><meta charset="utf-8"><title>page</title><body><div id="root"></div>${scripts}`);
const go = (name, wasm) => write(name, `<script src="wasm_exec.js"></script><script>
const go = new Go();
WebAssembly.instantiateStreaming(fetch("${wasm}"), go.importObject).then((r) => go.run(r.instance));
</script>`);
// app は操作のテスト（compare_test.go）、leak は使い終えたものが残らないことのテスト（leak_test.go）
for (const [name, entry] of [["app", "main.jsx"], ["leak", "leak.jsx"]]) {
  await build({ entryPoints: [path.join(here, entry)], outfile: path.join(dist, name + ".js"), bundle: true, minify: true, format: "iife", jsx: "automatic", define: { "process.env.NODE_ENV": '"production"' }, logLevel: "error" });
  write(name + "-plain", `<script src="${name}.js"></script>`);
  go(name + "-go", name + ".wasm");
  write(name + "-raw", `<script src="raw.js"></script><script>startRaw("${name}-raw.wasm");</script>`); // Goに変換する前のwasmを、直接動かす
}
// 同じTODOアプリの、JSXで書いたものとGoで書いたもの
go("todo-jsx", "../../site/app.wasm");
go("todo-go", "../../site/go-app.wasm");
