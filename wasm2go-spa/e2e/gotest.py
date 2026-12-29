#!/usr/bin/env python3
"""GOOS=js のGoのテストを、Chromiumの中で動かす。go test の -exec に渡す。

    cd go && GOOS=js GOARCH=wasm go test -exec ../e2e/gotest.py ./browser"""
import functools, http.server, json, pathlib, subprocess, sys, threading
from playwright.sync_api import sync_playwright

binary, argv = pathlib.Path(sys.argv[1]).resolve(), [a for a in sys.argv[2:] if not a.startswith("-test.testlogfile")]
root = subprocess.check_output(["go", "env", "GOROOT"], text=True).strip()
files = {"/wasm_exec.js": (pathlib.Path(root, "lib/wasm/wasm_exec.js"), "text/javascript"), "/test.wasm": (binary, "application/wasm")}
PAGE = "<!DOCTYPE html><meta charset=utf-8><body><script src=wasm_exec.js></script>"

class Handler(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_GET(self):
        path, kind = files.get(self.path, (None, "text/html"))
        body = path.read_bytes() if path else PAGE.encode()
        self.send_response(200); self.send_header("Content-Type", kind); self.send_header("Content-Length", str(len(body))); self.end_headers(); self.wfile.write(body)

server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
threading.Thread(target=server.serve_forever, daemon=True).start()
with sync_playwright() as p:
    browser = p.chromium.launch(args=["--js-flags=--expose-gc"])  # 漏れのテストがGCを呼ぶ
    page = browser.new_page()
    page.set_default_timeout(600000)
    page.on("console", lambda m: print(m.text, flush=True))
    page.on("pageerror", lambda e: print("ページのエラー:", e, flush=True))
    page.goto(f"http://127.0.0.1:{server.server_port}/")
    code = page.evaluate("""async (argv) => {
      const go = new Go(); let code = 0;
      go.argv = argv; go.exit = (c) => { code = c; };
      await go.run((await WebAssembly.instantiateStreaming(fetch("test.wasm"), go.importObject)).instance);
      return code;
    }""", ["test", *argv])
    browser.close()
sys.exit(code)
