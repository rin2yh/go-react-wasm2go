import fs from "node:fs";

const verbs = new Set(fs.readFileSync(new URL("../bin/verbs.txt", import.meta.url), "utf8").split(/\s+/).filter(Boolean));
const functions = ":matches(FunctionDeclaration, FunctionExpression, ArrowFunctionExpression)";

const idOf = (fn) => fn.id ?? (fn.parent.type === "VariableDeclarator" && fn.parent.id.type === "Identifier" ? fn.parent.id : null);
const firstWord = (name) => (/^[_$]*([A-Z]+(?![a-z])|[A-Z]?[a-z]+)/.exec(name)?.[1] ?? name).toLowerCase();

export const funcname = {
  meta: { type: "suggestion" },
  create(context) {
    const returns = [];
    return {
      [functions](fn) { returns.push(fn.body.type !== "BlockStatement"); },
      ReturnStatement(node) { if (node.argument) returns[returns.length - 1] = true; },
      [`${functions}:exit`](fn) {
        const returnsValue = returns.pop(), id = idOf(fn);
        if (!id) return;
        const word = firstWord(id.name);
        if (returnsValue) {
          if (word === "get") context.report({ node: id, message: `${id.name} returns a value, so drop get and name it after what it returns` });
        } else if (word !== "on" && !verbs.has(word)) {
          context.report({ node: id, message: `${id.name} does something, so start it with a verb. If "${word}" is a verb, add it to verbs in .golangci.yml` });
        }
      },
    };
  },
};
