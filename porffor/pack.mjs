// アプリのJSXを、c.sh に渡せる形にする。使い方: node pack.mjs 入力.jsx 出力先
import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";
import { define, clean } from "./globals.mjs";
const here = import.meta.dirname, modules = path.join(here, "../wasm2go-spa/node_modules"), [input, out] = process.argv.slice(2).map((p) => path.resolve(p));
const { build } = createRequire(path.join(modules, "x"))("esbuild");
const { outputFiles: [{ text }] } = await build({ entryPoints: [input], bundle: true, write: false, format: "iife", platform: "browser", jsx: "automatic", charset: "utf8", nodePaths: [modules], logLevel: "warning",
  define: { ...define, "process.env.NODE_ENV": '"production"' } });
fs.rmSync(out, { recursive: true, force: true });
fs.mkdirSync(out, { recursive: true });
fs.copyFileSync(path.join(here, "bridge.cjs"), path.join(out, "bridge.cjs"));
fs.writeFileSync(path.join(out, "app.cjs"), `__g.__start = () => {\n${clean(text)}};\n`); // 準備が済んでから、browser.goが呼ぶ
fs.writeFileSync(path.join(out, "main.mjs"), `import "./bridge.cjs";\nimport "./app.cjs";\n`);
