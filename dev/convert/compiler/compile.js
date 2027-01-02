import { transformSync } from "@babel/core";
import plugin from "babel-plugin-react-compiler";

globalThis.__compile = (filename, code, options) => transformSync(code, {
  filename, babelrc: false, configFile: false, browserslistConfigFile: false, sourceType: "module", compact: false, highlightCode: false,
  parserOpts: { plugins: filename.endsWith(".ts") ? ["typescript"] : filename.endsWith(".tsx") ? ["typescript", "jsx"] : ["flow", "jsx"] },
  plugins: [[plugin, { ...JSON.parse(options), enableReanimatedCheck: false }]],
}).code;
