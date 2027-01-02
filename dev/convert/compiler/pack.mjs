import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";
import { define, clean } from "../globals.mjs";
const here = import.meta.dirname, modules = path.join(here, "../../node_modules"), out = path.resolve(process.argv[2]);
const { build } = createRequire(path.join(modules, "x"))("esbuild");
const node = (name) => path.join(here, "node", name + ".js");
const own = /^var (import_core\d*) = __toESM\(require_lib\d+\(\)\);\nvar BabelParser = __toESM\(require_lib\d+\(\)\);$/gm;
const inlined = /^(?:\/\/ [^\n]*\n)?var (require_\w+) = __commonJS\(\{\n  "[^"]+"\([^\n]*\) \{\n[\s\S]*?\n  \}\n\}\);\n/gm;
const prune = (text) => {
  if (text.match(own)?.length !== 1) throw new Error("the plugin no longer loads its own copy of Babel the way pack.mjs expects");
  text = text.replace(own, 'var $1 = __toESM(require("@babel/core"));\nvar BabelParser = __toESM(require("@babel/parser"));');
  const modules = new Map(), queue = [text.replace(inlined, "")], used = new Set();
  for (const m of text.matchAll(inlined)) modules.set(m[1], m[0]);
  if (modules.size !== text.match(/^var require_\w+ = __commonJS\(\{$/gm).length) throw new Error("some modules inlined in the plugin were not recognized");
  while (queue.length) for (const [name] of queue.pop().matchAll(/\brequire_\w+/g)) if (modules.has(name) && !used.has(name)) { used.add(name); queue.push(modules.get(name)); }
  if (used.size === modules.size) throw new Error("nothing to remove from the plugin");
  return text.replace(inlined, (body, name) => (used.has(name) ? body : ""));
};
const plugin = { name: "prune", setup(b) { b.onLoad({ filter: /babel-plugin-react-compiler[\\/]dist[\\/]index\.js$/ }, (a) => ({ contents: prune(fs.readFileSync(a.path, "utf8")), loader: "js" })); } };
const { outputFiles: [{ text }] } = await build({ entryPoints: [path.join(here, "compile.js")], bundle: true, write: false, format: "iife", platform: "browser", charset: "utf8", nodePaths: [modules], logLevel: "warning", plugins: [plugin],
  alias: { path: node("path"), browserslist: node("browserslist"), crypto: node("crypto"), assert: node("assert"), debug: node("debug") },
  define: { ...define, global: "__g", "process.env.NODE_ENV": '"production"', "process.env.BABEL_8_BREAKING": "undefined", "process.env.BABEL_TYPES_8_BREAKING": "undefined" } });
fs.rmSync(out, { recursive: true, force: true });
fs.mkdirSync(out, { recursive: true });
fs.copyFileSync(path.join(here, "bridge.cjs"), path.join(out, "bridge.cjs"));
fs.writeFileSync(path.join(out, "app.cjs"), clean(text));
fs.writeFileSync(path.join(out, "main.mjs"), `import "./bridge.cjs";\nimport "./app.cjs";\n`);
