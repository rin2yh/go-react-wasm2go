// ベンチマークを1つのJSにまとめる。どれを動かすかは、URLの # のあとで選ぶ。
// 使い方: node internal/bench/build.mjs [reactのチェックアウト]   渡すと、React本体のscripts/benchも入れる
import { build } from "esbuild";
import fs from "node:fs";
import path from "node:path";

const here = import.meta.dirname, dist = path.join(here, "dist"), react = process.argv[2] && path.resolve(process.argv[2]);
fs.rmSync(dist, { recursive: true, force: true });
fs.mkdirSync(dist, { recursive: true });
const file = (...p) => JSON.stringify(path.join(...p));
const apps = ["rows", "window"].map((name) => `"${name}": () => require(${file(here, name + ".jsx")}).start(host)`);
if (react) for (const name of ["pe-functional-components", "pe-class-components", "pe-no-components", "hacker-news"]) {
  const dir = path.join(react, "scripts/bench/benchmarks", name);
  apps.push(`"${name}": () => { require(${file(here, "official.js")}).prepare(host);${name === "hacker-news" ? ` require(${file(dir, "top-stories.js")});` : ""} require(${file(dir, "benchmark.js")}); }`);
}
const entry = path.join(dist, "main.js");
fs.writeFileSync(entry, `const host = document.getElementById("root");\nconst apps = {\n${apps.join(",\n")} };\napps[location.hash.slice(1)]();\n`);
await build({ entryPoints: [entry], outfile: path.join(dist, "plain.js"), bundle: true, minify: true, format: "iife", jsx: "automatic",
  nodePaths: [path.join(here, "../node_modules")], define: { "process.env.NODE_ENV": '"production"' }, logLevel: "error" });
