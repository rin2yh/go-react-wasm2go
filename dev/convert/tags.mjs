import fs from "node:fs";
import path from "node:path";

export const tags = [...fs.readFileSync(path.join(import.meta.dirname, "../../tag/tag.go"), "utf8").matchAll(/^\t(\w+) += define\("(.*)"\)$/gm)].map(([, name, tag]) => ({ name, tag }));
