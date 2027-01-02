import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";
const require = createRequire(path.join(import.meta.dirname, "../../node_modules/x"));
const plugin = require("babel-plugin-react-compiler");
await import("./compile.js");
const [root, out] = process.argv.slice(2).map((p) => path.resolve(p));
const files = fs.readdirSync(root, { recursive: true }).map(String).filter((f) => /\.(js|jsx|ts|tsx|mjs)$/.test(f)).sort();
const plain = (v) => {
  if (Array.isArray(v)) return v.map(plain);
  if (v === null || typeof v !== "object") return v;
  return Object.fromEntries(Object.entries(v).filter(([, x]) => typeof x !== "function" && (x === null || typeof x !== "object" || Array.isArray(x) || Object.getPrototypeOf(x) === Object.prototype)).map(([k, x]) => [k, plain(x)]));
};
const lines = files.map((file) => {
  const code = fs.readFileSync(path.join(root, file), "utf8"), first = code.slice(0, code.indexOf("\n"));
  const filename = "/" + path.basename(file) + (first.includes("@flow") ? "" : ".tsx");
  let options = { compilationMode: "all" };
  try {
    const config = plugin.parseConfigPragmaForTests(first, options);
    const environment = { ...config.environment, assertValidMutableRanges: true, validatePreserveExistingMemoizationGuarantees: first.includes("@validatePreserveExistingMemoizationGuarantees") };
    options = plain({ ...config, environment, target: "19" });
  } catch {}
  const result = { file, filename, code, options };
  try { result.output = globalThis.__compile(filename, code, JSON.stringify(options)); } catch (e) { result.error = String(e); }
  return JSON.stringify(result);
});
fs.writeFileSync(out, lines.join("\n") + "\n");
