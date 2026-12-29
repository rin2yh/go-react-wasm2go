// HTMLの書き出しと読み込み。読み込みは整ったHTMLを対象にした簡易なもの。
import { XHTML } from "./element.js";

const VOID = new Set("area base br col embed hr img input link meta param source track wbr".split(" "));
const RAW = new Set(["script", "style", "noscript"]);
const escText = (s) => s.replace(/&/g, "&amp;").replace(/\u00a0/g, "&nbsp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
const escAttr = (s) => s.replace(/&/g, "&amp;").replace(/\u00a0/g, "&nbsp;").replace(/"/g, "&quot;");

export function inner(n) {
  let s = RAW.has(n.localName) ? n.text_ : escText(n.text_);
  for (let c = n.first_; c; c = c.next_) s += outer(c);
  return s;
}
export function outer(n) {
  if (n.nodeType === 3) return RAW.has(n.parentNode?.localName) ? n.data_ : escText(n.data_);
  if (n.nodeType === 8) return `<!--${n.data_}-->`;
  const attrs = n.attributes.map((a) => ` ${a.name}="${escAttr(a.value)}"`).join("");
  const open = `<${n.localName}${attrs}>`;
  return n.namespaceURI === XHTML && VOID.has(n.localName) ? open : `${open}${inner(n)}</${n.localName}>`;
}

const named = { amp: "&", lt: "<", gt: ">", quot: '"', apos: "'", nbsp: "\u00a0" };
const decode = (s) => s.replace(/&(?:#x([0-9a-f]+)|#(\d+)|(\w+));/gi, (m, h, d, n) =>
  h ? String.fromCodePoint(parseInt(h, 16)) : d ? String.fromCodePoint(+d) : named[n] ?? m);

export function parse(html, parent) {
  const re = /<!--([\s\S]*?)-->|<!doctype[^>]*>|<\/([^\s>]+)\s*>|<([a-zA-Z][^\s/>]*)((?:\s+[^\s=/>]+(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s"'>]+))?)*)\s*(\/?)>|[^<]+|</gi;
  const stack = [parent];
  html = html.replace(/\r\n?/g, "\n").replace(/\0/g, "\ufffd");
  for (let m; (m = re.exec(html)); ) {
    const top = stack.at(-1);
    if (m[1] !== undefined) top.appendChild(document.createComment(m[1]));
    else if (m[2]) {
      const i = stack.findLastIndex((n) => n.localName?.toLowerCase() === m[2].toLowerCase());
      if (i > 0) stack.length = i;
    } else if (m[3]) {
      const tag = m[3].toLowerCase();
      const ns = tag === "svg" ? "http://www.w3.org/2000/svg" : tag === "math" ? "http://www.w3.org/1998/Math/MathML"
        : top.localName === "foreignObject" ? XHTML : top.namespaceURI ?? XHTML;
      const el = document.createElementNS(ns, ns === XHTML ? tag : m[3]);
      for (const a of m[4].matchAll(/([^\s=/>]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'>]+)))?/g)) el.setAttribute(a[1], decode(a[2] ?? a[3] ?? a[4] ?? ""));
      top.appendChild(el);
      if (RAW.has(tag)) {
        const end = html.toLowerCase().indexOf(`</${tag}`, re.lastIndex);
        el.textContent = html.slice(re.lastIndex, end < 0 ? html.length : end);
        re.lastIndex = end < 0 ? html.length : html.indexOf(">", end) + 1;
      } else if (!(ns === XHTML ? VOID.has(tag) : m[5])) {
        stack.push(el);
        if (/^(pre|textarea|listing)$/.test(tag) && html[re.lastIndex] === "\n") re.lastIndex++; // 先頭の改行は無視される
      }
    } else if (!/^<!/.test(m[0])) top.appendChild(document.createTextNode(decode(m[0].replace(/\ufffd/g, ""))));
  }
}
