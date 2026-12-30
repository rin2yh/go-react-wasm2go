import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";
import { define, clean } from "../convert/globals.mjs";
import { quote } from "../quote.mjs";
const here = import.meta.dirname, dist = process.env.DIST ?? path.join(here, "dist");
const { transform } = createRequire(path.join(here, "../package.json"))("esbuild");
const matches = (list = "") => (name) => list.split(",").some((part) => name.includes(part));
const out = path.resolve(process.argv[2]), pick = matches(process.argv[3]);
fs.mkdirSync(out, { recursive: true });
const names = [], write = [];
const add = (name, code, keepNames = false) => {
  const file = name.replace(/[^\w.-]+/g, "_") + ".cjs";
  names.push(file);
  write.push(transform(code, { define, loader: "js", charset: "utf8", keepNames }).then(({ code }) => {
    code = clean(code);
    const p = path.join(out, file);
    if (!fs.existsSync(p) || fs.readFileSync(p, "utf8") !== code) fs.writeFileSync(p, code);
  }));
};
const base = fs.readFileSync(path.join(dist, "base.js"), "utf8").split(/^(?=__define\("(?:packages|scripts)\/)/m);
add("0harness", base[0]);
const only = matches(process.env.MODULES);
for (const m of base.slice(1)) { const id = /"(.*?)"/.exec(m)[1]; if (only(id)) add(id, m); }
const size = (name) => fs.statSync(path.join(dist, "tests", name + ".js")).size;
let tests = fs.readFileSync(path.join(dist, "tests.txt"), "utf8").trim().split("\n").map((l) => l.split(" ")[1]).filter(pick);
if (process.env.GROUP) {
  const [i, n] = process.env.GROUP.split("/").map(Number), groups = Array.from({ length: n }, () => ({ size: 0, tests: [] }));
  for (const t of tests.toSorted((a, b) => size(b) - size(a))) { const g = groups.reduce((a, b) => (b.size < a.size ? b : a)); g.tests.push(t); g.size += size(t); }
  tests = groups[i - 1].tests;
}
fs.writeFileSync(out + ".txt", tests.join("\n") + "\n");
for (const name of tests) {
  add("test_" + name, fs.readFileSync(path.join(dist, "tests", name + ".js"), "utf8").replace(/__runTests\(("[^"]*")\);\s*$/, (_, id) => `(__g.__tests ??= new Map()).set(${quote(name)}, ${id});`), true);
}
await Promise.all(write);
fs.copyFileSync(path.join(here, "../convert/bridge.cjs"), path.join(out, "bridge.cjs"));
fs.writeFileSync(path.join(out, "last.cjs"), `__g.__start = () => __g.__runTests(__g.__tests.get(__g.__page("testName")));\n`);
fs.writeFileSync(path.join(out, "main.mjs"), ["bridge.cjs", ...names, "last.cjs"].map((f) => `import "./${f}";`).join("\n") + "\n");
for (const f of fs.readdirSync(out)) if (f !== "main.mjs" && f !== "bridge.cjs" && f !== "last.cjs" && !names.includes(f)) fs.rmSync(path.join(out, f));
console.log(names.length, "files");
