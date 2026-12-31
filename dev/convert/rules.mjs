import fs from "node:fs";
import path from "node:path";
import Module from "node:module";
import { tags as list } from "./tags.mjs";
process.env.NODE_ENV = "development";
const here = import.meta.dirname, modules = path.join(here, "../node_modules"), file = path.join(modules, "react-dom/cjs/react-dom-client.development.js"), mark = "exports.createRoot = ";
const tags = [...list.map(({ tag }) => tag), "svg"].sort();
const source = fs.readFileSync(file, "utf8").split(mark);
if (source.length !== 2) throw new Error(`expected exactly one ${mark} in ${file}`);
const module = new Module(file);
module.filename = file;
module.paths = Module._nodeModulePaths(path.dirname(file));
module._compile(source.join(`exports.rules = { possibleStandardNames, possibleRegistrationNames, ariaProperties, validatePropertiesInDevelopment, validateDOMNesting, validateTextNesting, updatedAncestorInfoDev, hasReadOnlyValue };\n${mark}`), file);
const react = module.exports.rules, { renderToStaticMarkup } = module.require("react-dom/server"), { createElement } = module.require("react");

const names = { ...react.possibleStandardNames, ...react.possibleRegistrationNames, innerhtml: "dangerouslySetInnerHTML" };
for (const name of Object.keys(react.ariaProperties)) names[name] = names[name.replace("-", "")] = name;

let said = "";
const original = console.error;
console.error = (message) => { said += message; };
const listen = (run) => { said = ""; run(); return said; };
const booleans = [...new Set(Object.values(names))].filter((name) => listen(() => react.validatePropertiesInDevelopment("div", { [name]: "false" })).includes("for the boolean attribute")).sort();
const nesting = {};
for (const parent of tags) {
  const info = react.updatedAncestorInfoDev(react.updatedAncestorInfoDev(null, "div"), parent);
  const wrong = ["#text", ...tags].filter((tag) => listen(() => { if (tag === "#text") react.validateTextNesting("a", parent, false); else react.validateDOMNesting(tag, info); }) !== "").join(" ");
  if (wrong !== "") nesting[parent] = wrong;
}
const empty = tags.filter((tag) => {
  try { renderToStaticMarkup(createElement(tag, null, "a")); } catch (e) { return e.message.includes("self-closing"); }
  return false;
});
console.error = original;
const readonly = Object.keys(react.hasReadOnlyValue).sort(), sorted = Object.fromEntries(Object.entries(names).sort(([a], [b]) => (a < b ? -1 : 1)));
for (const [name, list] of Object.entries({ booleans, empty, readonly, nesting: Object.keys(nesting) })) if (list.length === 0) throw new Error(`cannot extract ${name} from React`);
fs.writeFileSync(path.join(here, "../../cmd/goreact/react.json"), `${JSON.stringify({ names: sorted, booleans, empty, readonly, nesting }, null, "\t")}\n`);
