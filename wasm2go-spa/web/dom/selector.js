// querySelector用のセレクタ。タグ、#id、.class、[attr]、:not()、子孫と子の結合子に対応する。
const PART = /^(?:([a-zA-Z][\w-]*|\*)|#([\w-]+|(?:\\.|[^\s.#[\]:>,])+)|\.([\w-]+)|\[([\w:-]+)(?:([~^$*|]?=)(?:"([^"]*)"|'([^']*)'|([^\]]*)))?\]|:not\(([^)]*)\)|:(checked|disabled|root))/;
const cache = new Map();

function compile(sel) {
  if (cache.has(sel)) return cache.get(sel);
  const list = sel.split(/,(?![^([]*[)\]])/).map((one) => {
    const steps = [];
    let rest = one.trim(), comb = " ";
    while (rest) {
      const tests = [];
      for (let m; (m = PART.exec(rest)); rest = rest.slice(m[0].length)) {
        const [, tag, id, cls, attr, how, q, qq, bare, not, pseudo] = m, v = q ?? qq ?? bare;
        if (tag) tests.push((e) => tag === "*" || e.localName.toLowerCase() === tag.toLowerCase());
        else if (id) { const s = id.replace(/\\(.)/g, "$1"); tests.push((e) => e.id === s); }
        else if (cls) tests.push((e) => e.classList.contains(cls));
        else if (attr) tests.push((e) => {
          const a = e.getAttribute(attr);
          return a !== null && (!how || { "=": a === v, "^=": a.startsWith(v), "$=": a.endsWith(v), "*=": a.includes(v),
            "~=": a.split(/\s+/).includes(v), "|=": a === v || a.startsWith(v + "-") }[how]);
        });
        else if (not) { const f = compile(not); tests.push((e) => !f(e)); }
        else tests.push((e) => pseudo === "root" ? e === document.documentElement : !!e[pseudo]);
      }
      if (!tests.length) throw Object.assign(new Error(`'${sel}' is not a valid selector`), { name: "SyntaxError" });
      steps.push({ comb, test: (e) => tests.every((t) => t(e)) });
      const m = /^\s*>\s*|^\s+/.exec(rest);
      if (m) { comb = m[0].trim() || " "; rest = rest.slice(m[0].length); }
    }
    const at = (e, i) => {
      if (!steps[i].test(e)) return false;
      if (i === 0) return true;
      if (steps[i].comb === ">") return !!e.parentElement && at(e.parentElement, i - 1);
      for (let p = e.parentElement; p; p = p.parentElement) if (at(p, i - 1)) return true;
      return false;
    };
    return (e) => at(e, steps.length - 1);
  });
  const f = (e) => list.some((t) => t(e));
  cache.set(sel, f);
  return f;
}
export const matches = (e, sel) => compile(sel)(e);
export function* walk(n) {
  for (let c = n.first_; c; c = c.next_) if (c.nodeType === 1) { yield c; yield* walk(c); }
}
export const select = (root, sel) => { const f = compile(sel); return [...walk(root)].filter(f); };
