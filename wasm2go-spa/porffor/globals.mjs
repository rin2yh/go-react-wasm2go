// Porfforはこれらの名前を自分の組み込みに直接つなぐ。テストが差し替えられるように、必ずグローバル変数を見に行かせる
const web = ["console", "performance", "setTimeout", "clearTimeout", "setInterval", "clearInterval", "setImmediate", "clearImmediate", "process", "Buffer", "fetch", "URL", "URLSearchParams",
  "TextEncoder", "TextDecoder", "AbortController", "AbortSignal", "Event", "EventTarget", "CustomEvent", "MessageChannel", "MessagePort", "MessageEvent", "FormData", "File", "Blob", "Headers", "Request", "Response",
  "ReadableStream", "WritableStream", "TransformStream", "navigator", "crypto", "structuredClone", "reportError", "DOMException", "WebSocket", "Worker", "atob", "btoa", "localStorage", "sessionStorage", "scheduler"];
export const define = { globalThis: "__g", "Math.random": "__g.Math.random", "Date.now": "__g.Date.now", AggregateError: "__g.AggregateError", ...Object.fromEntries(web.map((k) => [k, "__g." + k])) };
// "resize" という文字列があると、PorfforはNodeの端末の処理を取り込む
export const clean = (code) => code.replace(/(["\s])resize(["\s])/g, "$1resi\\u007ae$2");
