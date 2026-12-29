// wasm2go-spa/conformance/pack.mjs が作ったJSを、Porfforが1つずつCにできるファイルに分ける。
// 使い方: node pack.mjs 出力先 [テスト名の正規表現]   （GROUP=1/4 なら、テストを大きさがそろうように4つに分けた1つ目）
import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";
const here = import.meta.dirname, dist = process.env.DIST ?? path.join(here, "../../wasm2go-spa/conformance/dist");
const { transform } = createRequire(path.join(here, "../../wasm2go-spa/package.json"))("esbuild");
const out = path.resolve(process.argv[2]), pick = new RegExp(process.argv[3] ?? "");
fs.mkdirSync(out, { recursive: true });
// Porfforはこれらの名前を自分の組み込みに直接つなぐ。テストが差し替えられるように、必ずグローバル変数を見に行かせる
const web = ["console", "performance", "setTimeout", "clearTimeout", "setInterval", "clearInterval", "setImmediate", "clearImmediate", "process", "Buffer", "fetch", "URL", "URLSearchParams",
  "TextEncoder", "TextDecoder", "AbortController", "AbortSignal", "Event", "EventTarget", "CustomEvent", "MessageChannel", "MessagePort", "MessageEvent", "FormData", "File", "Blob", "Headers", "Request", "Response",
  "ReadableStream", "WritableStream", "TransformStream", "navigator", "crypto", "structuredClone", "reportError", "DOMException", "WebSocket", "Worker", "atob", "btoa", "localStorage", "sessionStorage", "scheduler"];
const define = { globalThis: "__g", "Math.random": "__g.Math.random", "Date.now": "__g.Date.now", AggregateError: "__g.AggregateError", ...Object.fromEntries(web.map((k) => [k, "__g." + k])) };
const names = [], write = [];
const add = (name, code) => {
  const file = name.replace(/[^\w.-]+/g, "_") + ".cjs";
  names.push(file);
  write.push(transform(code, { define, loader: "js", charset: "utf8" }).then(({ code }) => {
    code = code.replace(/(["\s])resize(["\s])/g, "$1resi\\u007ae$2"); // この文字列があると、PorfforはNodeの端末の処理を取り込む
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
  add("test_" + name, fs.readFileSync(path.join(dist, "tests", name + ".js"), "utf8").replace(/__runTests\(("[^"]*")\);\s*$/, (_, id) => `(__g.__tests ??= new Map()).set(${JSON.stringify(name)}, ${id});`));
}
await Promise.all(write);
fs.copyFileSync(path.join(here, "bridge.cjs"), path.join(out, "bridge.cjs"));
fs.writeFileSync(path.join(out, "last.cjs"), `__g.__start = () => __g.__runTests(__g.__tests.get(__g.__page("testName")));\n`);
fs.writeFileSync(path.join(out, "main.mjs"), ["bridge.cjs", ...names, "last.cjs"].map((f) => `import "./${f}";`).join("\n") + "\n");
for (const f of fs.readdirSync(out)) if (f !== "main.mjs" && f !== "bridge.cjs" && f !== "last.cjs" && !names.includes(f)) fs.rmSync(path.join(out, f));
console.log(names.length, "ファイル");
