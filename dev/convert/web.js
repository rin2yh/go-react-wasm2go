let tasks = [], due = [], timers = 0;
const define = (name, value) => { Object.defineProperty(globalThis, name, { value, writable: true, configurable: true }); };

define("setTimeout", (f, _ms, ...a) => { tasks.push({ id: ++timers, run: () => f(...a) }); return timers; });
define("clearTimeout", (id) => { for (const t of [...due, ...tasks]) if (t.id === id) t.run = undefined; });
define("MessageChannel", class {
  constructor() {
    const port1 = { onmessage: null };
    this.port1 = port1;
    this.port2 = { postMessage: (data) => { tasks.push({ id: 0, run: () => port1.onmessage?.({ data }) }); } };
  }
});
define("TextEncoder", class {
  encode(s) {
    const out = [];
    for (let i = 0; i < s.length; i++) {
      let c = s.charCodeAt(i);
      if (c >= 0xd800 && c < 0xe000) {
        const low = c < 0xdc00 ? s.charCodeAt(i + 1) : 0;
        if (low >= 0xdc00 && low < 0xe000) { c = 0x10000 + ((c - 0xd800) << 10) + (low - 0xdc00); i++; } else c = 0xfffd;
      }
      if (c < 0x80) out.push(c);
      else if (c < 0x800) out.push(0xc0 | (c >> 6), 0x80 | (c & 63));
      else if (c < 0x10000) out.push(0xe0 | (c >> 12), 0x80 | ((c >> 6) & 63), 0x80 | (c & 63));
      else out.push(0xf0 | (c >> 18), 0x80 | ((c >> 12) & 63), 0x80 | ((c >> 6) & 63), 0x80 | (c & 63));
    }
    return new Uint8Array(out);
  }
});
define("ReadableStream", class {
  constructor(source) { this.source = source; }
});
define("AbortController", class {
  constructor() {
    const listeners = [];
    this.signal = { aborted: false, reason: undefined, addEventListener: (_, f) => { listeners.push(f); }, removeEventListener: () => {} };
    this.abort = (reason) => {
      if (this.signal.aborted) return;
      this.signal.aborted = true; this.signal.reason = reason;
      for (const f of listeners) f();
    };
  }
});

export const runTasks = () => {
  let failed = false, error;
  due = tasks; tasks = [];
  for (const t of due) {
    try { t.run?.(); } catch (e) { if (!failed) { failed = true; error = e; } }
  }
  if (failed) throw error;
  return due.length;
};
