// ベンチマークを、素のReact用のJSとGo版用のバイトコードにまとめる。
// 使い方: node bench/build.mjs <reactのチェックアウト> （wasm2go-spa で実行）
import { build } from "esbuild";
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";

const here = import.meta.dirname, dist = path.join(here, "dist"), react = path.resolve(process.argv[2]);
fs.rmSync(dist, { recursive: true, force: true });
fs.mkdirSync(dist, { recursive: true });
const official = ["pe-functional-components", "pe-class-components", "pe-no-components", "hacker-news"];
const entry = (name, host) => {
  if (name === "rows") return `${host}\nimport { start } from "./rows.jsx";\nstart(host);`;
  const dir = path.join(react, "scripts/bench/benchmarks", name);
  return `${host}\nimport { prepare } from "./official.js";\nprepare(host);\n`
    + (name === "hacker-news" ? `require(${JSON.stringify(path.join(dir, "top-stories.js"))});\n` : "") + `require(${JSON.stringify(path.join(dir, "benchmark.js"))});`;
};
for (const name of ["rows", ...official]) {
  for (const [ext, host] of [["js", `const host = document.getElementById("root");`], ["vm.js", `import { createHostRoot } from "../web/dom/index.js";\nconst host = createHostRoot();`]]) {
    await build({ stdin: { contents: entry(name, host), resolveDir: here, loader: "js" }, outfile: path.join(dist, `${name}.${ext}`), bundle: true, minify: true, format: "iife",
      jsx: "automatic", define: { "process.env.NODE_ENV": '"production"' }, logLevel: "error" });
  }
  execFileSync(path.join(here, "../bin/qjsc"), ["-b", "-C", "-P", "-s", "-s", "-o", path.join(dist, name + ".qjsbc"), path.join(dist, name + ".vm.js")]);
}
