"""画面の出し入れを繰り返し、ブラウザに残る要素とリスナーの数が増え続けないことを確かめる。
    python3 leak.py ページ...   ページは wasm2go-spa/e2e/dist/leak-*.html の * の部分"""
import functools, http.server, pathlib, sys, threading, time
from playwright.sync_api import sync_playwright

release = threading.Event()
class Handler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_GET(self):
        if self.path.endswith("slow.svg"):
            release.wait(60)
            self.send_response(200); self.send_header("Content-Type", "image/svg+xml"); self.end_headers()
            self.wfile.write(b'<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>')
        else: super().do_GET()
root = pathlib.Path(__file__).parent.parent / "wasm2go-spa/e2e/dist"
s = http.server.ThreadingHTTPServer(("localhost", 0), functools.partial(Handler, directory=root))
threading.Thread(target=s.serve_forever, daemon=True).start()
failed = False
with sync_playwright() as p:
    for name in sys.argv[1:]:
        release.clear()
        page = p.chromium.launch().new_page()
        errors = []
        page.on("console", lambda m: errors.append(m.text)); page.on("pageerror", lambda e: errors.append(str(e)))
        page.goto(f"http://localhost:{s.server_port}/leak-{name}.html", wait_until="commit")
        page.wait_for_selector("#toggle", timeout=10000)
        cdp = page.context.new_cdp_session(page)
        def count():
            for _ in range(3): # 外す -> 知らせが届く -> その先のものも外れる
                page.evaluate("async () => { const b = document.getElementById('toggle'); for (let i = 0; i < 60; i++) { b.click(); if (i % 4 === 0) document.dispatchEvent(new Event('roots')); await new Promise((r) => setTimeout(r)); } }")
                cdp.send("HeapProfiler.collectGarbage"); time.sleep(0.2)
            c = cdp.send("Memory.getDOMCounters")
            return c["nodes"], c["jsEventListeners"]
        t = time.time()
        counts = [count() for _ in range(6)]
        print(f"{name}: 要素、リスナー", *counts, f"{time.time() - t:.0f}秒")
        page.evaluate("() => { document.querySelector('label a').click(); document.getElementById('kept').dispatchEvent(new Event('check', { bubbles: true })); }")
        release.set()
        page.wait_for_function("document.body.dataset.loaded", timeout=5000)
        got = page.title(), page.evaluate("document.body.dataset.loaded")
        ok = got == ("kept 1 true true", "1IMG") and not errors and all(c[0] < 6000 and c[1] < 8000 for c in counts) # 1回で、要素は約1.2万、リスナーは約1.6万できる
        print("ok  " if ok else "FAIL", name, got, errors[:3])
        failed |= not ok
sys.exit(failed)
