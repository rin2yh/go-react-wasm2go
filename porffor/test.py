"""変換したボタンを、本物のブラウザで3回押す。  python3 test.py app.wasm"""
import functools, http.server, os, pathlib, shutil, subprocess, sys, tempfile, threading
from playwright.sync_api import sync_playwright

d = tempfile.mkdtemp()
shutil.copy(sys.argv[1], d + "/app.wasm")
goroot = subprocess.check_output(["go", "env", "GOROOT"], text=True).strip()
shutil.copy(goroot + "/lib/wasm/wasm_exec.js", d)
pathlib.Path(d, "index.html").write_text("""<!DOCTYPE html><meta charset="utf-8"><div id="root"></div><script src="wasm_exec.js"></script><script>
const go = new Go(), t = performance.now();
new MutationObserver(() => { window.shown ??= performance.now() - t; }).observe(document.getElementById("root"), { childList: true });
WebAssembly.instantiateStreaming(fetch("app.wasm"), go.importObject).then((r) => go.run(r.instance));</script>""")
class Quiet(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass
s = http.server.ThreadingHTTPServer(("localhost", 0), functools.partial(Quiet, directory=d))
threading.Thread(target=s.serve_forever, daemon=True).start()
with sync_playwright() as p:
    page = p.chromium.launch().new_page()
    errors = []
    page.on("console", lambda m: errors.append(m.text)); page.on("pageerror", lambda e: errors.append(str(e)))
    page.goto(f"http://localhost:{s.server_port}/")
    try:
        page.wait_for_selector("#b", timeout=20000)
        for _ in range(3): page.click("#b")
    finally:
        print("\n".join(errors[:5])[:1500])
    html = page.inner_html("#root")
    print(html, f"最初の表示まで {page.evaluate('shown'):.0f}ms")
    assert html == '<button id="b">押した回数: 3</button>' and not errors
