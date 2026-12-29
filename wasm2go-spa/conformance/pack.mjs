// Reactのソースとテストを、QuickJSで動くバイトコードにまとめる。
// 使い方: node conformance/pack.mjs <reactのチェックアウト> [--base] （wasm2go-spa で実行）
//   --base  環境とharnessだけを作り直す。テストの変換は前回のものを使う
import { build } from "esbuild";
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import { createRequire } from "node:module";
import path from "node:path";

const react = path.resolve(process.argv[2] ?? "");
const here = import.meta.dirname, dist = path.join(here, "dist");
if (!fs.existsSync(path.join(react, "scripts/jest/preprocessor.js"))) throw new Error("Reactのチェックアウトを指定してください");
Object.assign(process.env, { NODE_ENV: "production", RELEASE_CHANNEL: "stable" });
const baseOnly = process.argv.includes("--base");
if (!baseOnly) fs.rmSync(dist, { recursive: true, force: true });
fs.mkdirSync(path.join(dist, "tests"), { recursive: true });

const compile = (name, code) => {
  const js = path.join(dist, "tmp.js"), out = path.join(dist, name + ".qjsbc");
  fs.mkdirSync(path.dirname(out), { recursive: true });
  fs.writeFileSync(js, code);
  execFileSync(path.join(here, "../bin/qjsc"), ["-b", "-C", "-P", "-n", name, "-o", out, js]);
  fs.rmSync(js);
};
const bundle = async (options) => (await build({ bundle: true, write: false, format: "iife", logLevel: "error", ...options })).outputFiles[0].text;

// 1. DOMあり・なしの実行環境
compile("env-jsdom", await bundle({ entryPoints: [path.join(here, "../web/dom/index.js")] }));
compile("env-node", await bundle({ entryPoints: [path.join(here, "../web/dom/loop.js")] }));

// 2. jestのパッケージと、テストが使うnpmパッケージ
const vendor = ["expect", "jest-mock", "@jest/fake-timers", "jest-diff", "jest-matcher-utils", "pretty-format", "@jest/expect-utils", "prop-types",
  "create-react-class/factory", "immutable", "random-seed", "react-lifecycles-compat", "web-streams-polyfill/ponyfill/es6",
  "abortcontroller-polyfill/dist/cjs-ponyfill"];
const shims = path.join(here, "shims.js");
const vendorCode = await bundle({
  stdin: { contents: vendor.map((v) => `__vendor[${JSON.stringify(v)}] = () => require(${JSON.stringify(v)});`).join("\n"), resolveDir: react },
  define: { "process.env.NODE_ENV": '"production"' }, mainFields: ["main"], conditions: ["require"],
  plugins: [{ name: "node", setup(b) {
    b.onResolve({ filter: /^(node:)?(fs|graceful-fs|os|url|module|path|util|assert|crypto|stream|events|worker_threads|child_process|constants|tty|v8|vm|process)(\/.*)?$/ },
      (a) => ({ path: a.path.replace(/^node:/, ""), namespace: "shim" }));
    b.onResolve({ filter: /^(react|react-dom|scheduler|react-is)(\/.*)?$/ }, (a) => ({ path: a.path, namespace: "react" }));
    b.onLoad({ filter: /.*/, namespace: "react" }, (a) => ({ contents: `module.exports = __requireReact(${JSON.stringify(a.path)})` }));
    b.onLoad({ filter: /.*/, namespace: "shim" }, (a) => ({ contents: `module.exports = __shims(${JSON.stringify(a.path)})` }));
  } }],
});

// 3. Reactのソース。変換はReactのjest設定をそのまま使う
process.chdir(react);
const preprocessor = createRequire(path.join(react, "package.json"))("./scripts/jest/preprocessor.js");
const wrap = (id) => {
  let code = preprocessor.process(fs.readFileSync(id, "utf8"), path.join(react, id)).code;
  if (id.endsWith(".json")) code = "module.exports = " + code;
  return `__define(${JSON.stringify(id)}, function (module, exports, require, jest, __filename, __dirname) {${code}\n});\n`;
};
const ls = (dir, f) => fs.readdirSync(dir, { recursive: true }).map((x) => path.join(dir, x)).filter((x) => fs.statSync(x).isFile() && f(x)).sort();
const packages = ["react", "react-dom", "react-dom-bindings", "react-reconciler", "scheduler", "shared", "react-client", "react-server",
  "react-noop-renderer", "react-test-renderer", "react-is", "react-cache", "internal-test-utils", "use-sync-external-store", "use-subscription", "jest-react", "react-art", "react-suspense-test-utils", "dom-event-testing-library"];
const isTest = (x) => /\/__tests__\/[^/]*(\.js|\.coffee|[^d]\.ts)$/.test(x);
const sources = [
  ...packages.flatMap((p) => ls("packages/" + p, (x) => /\.(js|json)$/.test(x) && !isTest(x) && !/\/(npm|node_modules|__mocks__)\//.test(x))),
  ...["setupEnvironment", "setupHostConfigs", "setupTests", "TestFlags", "patchMessageChannel", "patchSetImmediate"].map((x) => `scripts/jest/${x}.js`),
  ...ls("scripts/jest/matchers", (x) => /\.js$/.test(x) && !/__tests__/.test(x)),
  "scripts/shared/inlinedHostConfigs.js", "scripts/error-codes/codes.json",
];
let base = fs.readFileSync(shims, "utf8") + vendorCode + fs.readFileSync(path.join(here, "harness.js"), "utf8");
// 古いReactは、resetModulesのたびに作り直せるようにモジュールとして登録する
for (const id of ["react-17/umd/react.production.min.js", "react-dom-17/umd/react-dom.production.min.js"]) {
  const code = fs.readFileSync(createRequire(path.join(react, "package.json")).resolve(id), "utf8");
  base += `__define(${JSON.stringify("packages/" + id)}, function (module, exports, require) {${code}\n});\n`;
}
for (const id of sources) {
  try { base += wrap(id); } catch (e) { console.warn(`skip ${id}: ${e.message.split("\n")[0]}`); }
}
compile("base", base);

if (baseOnly) process.exit();

// 4. テスト
const tests = ["react-dom", "react", "react-reconciler", "scheduler", "use-sync-external-store", "use-subscription"]
  .flatMap((p) => ls("packages/" + p, isTest));
const list = [];
for (const id of tests) {
  const src = fs.readFileSync(id, "utf8");
  const env = /@jest-environment\s+(\S+)/.exec(src.slice(0, 1000))?.[1] === "node" ? "node" : "jsdom";
  const name = id.replace(/^packages\//, "").replace("src/__tests__/", "").replace(/-test/, "").replace(/\.(js|ts|coffee)$/, "");
  compile("tests/" + name, wrap(id) + `__runTests(${JSON.stringify(id)});`);
  list.push(`${env} ${name}`);
}
fs.writeFileSync(path.join(dist, "tests.txt"), list.join("\n") + "\n");
console.log(`モジュール ${sources.length} 件、テストファイル ${list.length} 件`);
