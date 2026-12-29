"""素のReactとGo版を、ヘッドレスChromiumで比べる。wasm2go-spa で実行する。

    python3 bench/browser.py [名前...]

クリックからDOM反映までの中央値 (ミリ秒)。レイアウトと描画は含まない。"""
import functools, http.server, pathlib, sys, threading
from playwright.sync_api import sync_playwright

ROWS = ["inc", "create", "update", "select", "clear", "mount", "clear"]
STEPS = {"rows": ROWS, "rows-go": ROWS}  # rows-go はGoで書いたもの
NAMES = ["rows", "rows-go", "pe-functional-components", "pe-class-components", "pe-no-components", "hacker-news"]
RUN = """async ([steps, n]) => {
  const out = Object.fromEntries(steps.map((s) => [s, []]));
  for (let i = 0; i < n + 2; i++) for (const s of steps) {
    await new Promise((r) => setTimeout(r, 20));
    const t = performance.now();
    document.getElementById(s).click();
    await null; await null;
    if (i >= 2) out[s].push(performance.now() - t);
  }
  return Object.fromEntries(steps.map((s) => [s, out[s].sort((a, b) => a - b)[out[s].length >> 1]]));
}"""

class Handler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass

root = pathlib.Path(__file__).resolve().parent.parent
server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), functools.partial(Handler, directory=root))
threading.Thread(target=server.serve_forever, daemon=True).start()
with sync_playwright() as p:
    browser = p.chromium.launch()
    for name in sys.argv[1:] or NAMES:
        steps, got = STEPS.get(name, ["mount", "update", "unmount"]), {}
        for kind in ("plain", "go"):
            page = browser.new_page()
            page.on("console", lambda m: "404" in m.text or print("  console:", m.text[:300]))
            page.goto(f"http://127.0.0.1:{server.server_port}/bench/{kind}.html#{name.removesuffix('-go') if kind == 'plain' else name}")
            page.wait_for_selector(f"#{steps[0]}", timeout=60000)
            page.wait_for_timeout(2500)
            got[kind] = page.evaluate(RUN, [steps, 9])
            page.close()
        for s in dict.fromkeys(steps):
            a, b = got["plain"][s], got["go"][s]
            print(f"{name:26} {s:8} {a:8.1f} {b:9.1f}  x{b / max(a, 0.05):.0f}")
    browser.close()
