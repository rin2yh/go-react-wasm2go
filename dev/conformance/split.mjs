// pack.mjs が作ったJSを、Porfforが1つずつCにできるファイルに分ける。
// 使い方: node split.mjs 出力先 [テスト名の正規表現]   （GROUP=1/4 なら、テストを大きさがそろうように4つに分けた1つ目）
import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";
import { define, clean } from "../convert/globals.mjs";
const here = import.meta.dirname, dist = process.env.DIST ?? path.join(here, "dist");
const { transform } = createRequire(path.join(here, "../package.json"))("esbuild");
const out = path.resolve(process.argv[2]), pick = new RegExp(process.argv[3] ?? "");
fs.mkdirSync(out, { recursive: true });
const names = [], write = [];
// esbuildは、外側と同じ名前の関数やクラスを Foo2 のように変える。テストは名前を調べるので、元の名前を付け直させる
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
const only = new RegExp(process.env.MODULES ?? ""); // 一部のモジュールだけで試すとき
for (const m of base.slice(1)) { const id = /"(.*?)"/.exec(m)[1]; if (only.test(id)) add(id, m); }
const size = (name) => fs.statSync(path.join(dist, "tests", name + ".js")).size;
let tests = fs.readFileSync(path.join(dist, "tests.txt"), "utf8").trim().split("\n").map((l) => l.split(" ")[1]).filter((n) => pick.test(n));
if (process.env.GROUP) {
  const [i, n] = process.env.GROUP.split("/").map(Number), groups = Array.from({ length: n }, () => ({ size: 0, tests: [] }));
  for (const t of tests.toSorted((a, b) => size(b) - size(a))) { const g = groups.reduce((a, b) => (b.size < a.size ? b : a)); g.tests.push(t); g.size += size(t); }
  tests = groups[i - 1].tests;
}
fs.writeFileSync(out + ".txt", tests.join("\n") + "\n");
for (const name of tests) {
  add("test_" + name, fs.readFileSync(path.join(dist, "tests", name + ".js"), "utf8").replace(/__runTests\(("[^"]*")\);\s*$/, (_, id) => `(__g.__tests ??= new Map()).set(${JSON.stringify(name)}, ${id});`), true);
}
await Promise.all(write);
fs.copyFileSync(path.join(here, "../convert/bridge.cjs"), path.join(out, "bridge.cjs"));
fs.writeFileSync(path.join(out, "last.cjs"), `__g.__start = () => __g.__runTests(__g.__tests.get(__g.__page("testName")));\n`);
fs.writeFileSync(path.join(out, "main.mjs"), ["bridge.cjs", ...names, "last.cjs"].map((f) => `import "./${f}";`).join("\n") + "\n");
for (const f of fs.readdirSync(out)) if (f !== "main.mjs" && f !== "bridge.cjs" && f !== "last.cjs" && !names.includes(f)) fs.rmSync(path.join(out, f));
console.log(names.length, "ファイル");
