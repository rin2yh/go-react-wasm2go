"""1000行のリストを測る。  python3 bench.py rows.wasm
測り方は wasm2go-spa/bench/browser.py と同じ。そちらの rows と比べる。"""
import re, sys, pathlib
src = pathlib.Path(__file__).with_name("test.py").read_text()
bench = pathlib.Path(__file__).parent.parent.joinpath("wasm2go-spa/bench/browser.py").read_text()
RUN = re.search(r'RUN = """(.*?)"""', bench, re.S).group(1)
exec(src.split("with sync_playwright()")[0])
STEPS = ["inc", "create", "update", "select", "clear", "mount", "clear"]
with sync_playwright() as p:
    page = p.chromium.launch().new_page()
    page.on("console", lambda m: print("console:", m.text[:500])); page.on("pageerror", lambda e: print("error:", str(e)[:500]))
    page.goto(f"http://localhost:{s.server_port}/")
    page.wait_for_selector("#inc", timeout=30000)
    print(f"最初の表示まで {page.evaluate('shown'):.0f}ms")
    page.wait_for_timeout(1000)
    for k, v in page.evaluate(RUN, [STEPS, 9]).items(): print(f"{k:8} {v:8.1f}")
    page.click("#create"); page.click("#update"); page.click("#select")
    print("行", page.locator("li").count(), page.inner_html("li:nth-child(11)"))
