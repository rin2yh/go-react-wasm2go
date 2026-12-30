import fs from "node:fs";
import path from "node:path";
import Module, { createRequire } from "node:module";
process.env.NODE_ENV = "development";
const here = import.meta.dirname, modules = path.join(here, "../node_modules"), file = path.join(modules, "react-dom/cjs/react-dom-client.development.js"), mark = "exports.createRoot = ";
const tags = "a abbr address area article aside audio b base bdi bdo blockquote body br button canvas caption cite code col colgroup data datalist dd del details dfn dialog div dl dt em embed fieldset figcaption figure footer form h1 h2 h3 h4 h5 h6 head header hgroup hr html i iframe img input ins kbd label legend li link main map mark menu meta meter nav noscript object ol optgroup option output p picture pre progress q rp rt ruby s samp script search section select slot small source span strong style sub summary sup svg table tbody td template textarea tfoot th thead time title tr track u ul var video wbr".split(" ");
const source = fs.readFileSync(file, "utf8").split(mark);
if (source.length !== 2) throw new Error(`expected exactly one ${mark} in ${file}`);
const module = new Module(file);
module.filename = file;
module.paths = Module._nodeModulePaths(path.dirname(file));
module._compile(source.join(`exports.rules = { possibleStandardNames, possibleRegistrationNames, ariaProperties, validatePropertiesInDevelopment, validateDOMNesting, validateTextNesting, updatedAncestorInfoDev, hasReadOnlyValue };\n${mark}`), file);
const react = module.exports.rules, { renderToStaticMarkup } = createRequire(path.join(modules, "x"))("react-dom/server"), { createElement } = createRequire(path.join(modules, "x"))("react");

const names = { ...react.possibleStandardNames, ...react.possibleRegistrationNames, innerhtml: "dangerouslySetInnerHTML" };
for (const name of Object.keys(react.ariaProperties)) names[name] = names[name.replace("-", "")] = name;

let said = "";
const original = console.error;
console.error = (message) => { said += message; };
const collect = (list, test) => list.filter((x) => { said = ""; test(x); return said !== ""; }).join(" ");
const booleans = [...new Set(Object.values(names))].filter((name) => {
  said = "";
  react.validatePropertiesInDevelopment("div", { [name]: "false" });
  return said.includes("for the boolean attribute");
}).sort();
const nesting = {};
for (const parent of tags) {
  const info = react.updatedAncestorInfoDev(react.updatedAncestorInfoDev(null, "div"), parent);
  const wrong = collect(["#text", ...tags], (tag) => { if (tag === "#text") react.validateTextNesting("a", parent, false); else react.validateDOMNesting(tag, info); });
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
