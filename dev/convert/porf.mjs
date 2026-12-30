// Porfforのコンパイラを、Nodeの代替（console、process、setTimeoutなど）を取り込まない設定で呼ぶ。足りないものはブラウザのものを使う。
// 使い方: node porf.mjs 入力.mjs 出力ディレクトリ/   （PORF_SRC はPorfforのソース。Node.js 26以上）
import fs from "node:fs";
import path from "node:path";
const src = path.resolve(process.env.PORF_SRC, "src/compiler");
await import(path.join(src, "prefs.js"));
globalThis.version = "";
globalThis.file = path.resolve(process.argv[2]);
Object.assign(globalThis.Prefs, { target: "c", module: true, o: process.argv[3] });
(await import(path.join(src, "index.js"))).default(fs.readFileSync(globalThis.file, "utf8"), true, { runtimeImports: null, runtimeGlobals: {} });
