const norm = (p) => { const abs = p[0] === "/", out = []; for (const s of p.split("/")) { if (s === "" || s === ".") continue; if (s === "..") { if (out.length && out[out.length - 1] !== "..") out.pop(); else if (!abs) out.push(".."); } else out.push(s); } return (abs ? "/" : "") + out.join("/") || (abs ? "/" : "."); };
const path = {
  sep: "/",
  resolve: (...a) => { let r = ""; for (let i = a.length - 1; i >= 0 && r[0] !== "/"; i--) if (a[i]) r = a[i] + (r ? "/" + r : ""); return norm(r[0] === "/" ? r : "/" + r); },
  basename: (p, ext) => { let b = p.slice(p.lastIndexOf("/") + 1); if (ext && b.endsWith(ext)) b = b.slice(0, -ext.length); return b; },
  extname: (p) => { const b = p.slice(p.lastIndexOf("/") + 1), i = b.lastIndexOf("."); return i <= 0 ? "" : b.slice(i); },
  relative: (from, to) => { const f = path.resolve(from).split("/").filter(Boolean), t = path.resolve(to).split("/").filter(Boolean); let i = 0; while (i < f.length && i < t.length && f[i] === t[i]) i++; return [...f.slice(i).map(() => ".."), ...t.slice(i)].join("/"); },
};
path.posix = path;
module.exports = path;
