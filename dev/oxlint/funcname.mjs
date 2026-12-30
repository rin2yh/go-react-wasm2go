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
      [functions]() { returns.push(false); },
      ReturnStatement(node) { if (node.argument) returns[returns.length - 1] = true; },
      [`${functions}:exit`](fn) {
        const returnsValue = returns.pop(), id = idOf(fn);
        if (!id) return;
        const word = firstWord(id.name), isExpression = fn.body.type !== "BlockStatement";
        if (isExpression || returnsValue) {
          if (word === "get") context.report({ node: id, message: `${id.name} は値を返すので、get を外して返すものの名前にする` });
        } else if (word !== "on" && !verbs.has(word)) {
          context.report({ node: id, message: `${id.name} は処理をする関数なので、動詞から始める。"${word}" が動詞なら .golangci.yml の verbs に足す` });
        }
      },
    };
  },
};
