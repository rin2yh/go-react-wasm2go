"""同じアプリを素のReactとGo版で操作し、結果が一致することをChromiumで確かめる。
todo は、JSXで書いたアプリとGoで書いたアプリを比べる。

    python3 e2e/test.py [go か raw か todo]...

rawは、Goに変換する前のwasm。先に e2e/test.sh で作っておく。"""
import functools, http.server, json, pathlib, sys, threading
from playwright.sync_api import sync_playwright

def portal(p):
    p.click("#open")
    yield p.inner_html("#modal")
    yield p.evaluate("document.getElementById('modal').parentNode.nodeName")
    p.click("#modal p")
    yield p.inner_text("#bubbled")  # ポータルの中のクリックは、Reactの親へ伝わる
    p.click("#close")
    yield p.locator("#modal").count(), p.inner_text("#bubbled")

def title(p):
    yield p.title()
    p.click("#title")
    yield p.title()

def events(p):
    pad = p.locator("#pad")
    pad.hover(); p.mouse.move(5, 5)
    pad.click(modifiers=["Shift"]); pad.dblclick(); pad.click(button="right"); pad.tap()
    pad.hover(); p.mouse.wheel(0, 3)
    pad.focus(); p.keyboard.press("a"); p.click("#key", force=True); p.evaluate("document.getElementById('pad').blur()")
    p.evaluate("""() => {
      const pad = document.getElementById('pad'), data = new DataTransfer(); data.setData('text/plain', 'clip');
      for (const t of ['copy', 'paste']) pad.dispatchEvent(new ClipboardEvent(t, { bubbles: true, clipboardData: data }));
      for (const t of ['dragstart', 'drop']) pad.dispatchEvent(new DragEvent(t, { bubbles: true, clientX: 7 }));
      pad.dispatchEvent(new AnimationEvent('animationend', { bubbles: true }));
      pad.style.opacity = '0.5';
      document.getElementById('scroller').scrollTop = 30;
    }""")
    p.wait_for_timeout(400)
    seen = json.loads(p.inner_text("#seen"))
    for k in sorted(seen): yield k, seen[k]

def form(p):
    p.locator("#text").press_sequentially("abc")
    yield p.input_value("#text")
    p.click("#check"); p.click("#locked"); p.click("#radio-b"); p.select_option("#select", "b"); p.fill("#area", "x\ny")
    yield json.loads(p.inner_text("#values"))
    yield [p.is_checked(s) for s in ("#check", "#locked", "#radio-a", "#radio-b")]
    p.click("#draft")
    yield p.inner_text("#sent")
    p.focus("#text"); p.keyboard.press("Enter")
    yield p.inner_text("#sent")

def list_(p):
    p.click("#reverse")
    yield p.inner_html("#list")
    p.click("#remove")
    yield p.inner_html("#list")
    p.click("#focus")
    yield p.evaluate("document.activeElement.id")
    p.keyboard.press("z")
    yield p.inner_text("#key"), p.input_value("#focused")
    p.evaluate("document.activeElement.blur()"); p.keyboard.press("Escape")
    yield p.inner_text("#key")

def bridge(p):
    p.evaluate("""() => {
      const node = document.createElement("link"), frame = document.body.appendChild(document.createElement("iframe"));
      node._p = 1; frame.contentWindow.__x = 3;
      document.__reactViewTransition = {};
      window.page = { node, win: frame.contentWindow, running: document.__reactViewTransition, document, text: "日本語😀é" };
      document.dispatchEvent(new Event("bridge"));
    }""")
    yield p.evaluate("""async () => {
      const { page } = window, c = page.cyclic;
      return [page.kept, page.fromScript, page.marked, page.frame, page.f === page.f2, page.f(), page.node._reactRetry(), document.__reactViewTransition,
        page.error instanceof RangeError, page.error.message, c.self === c, c.list[0] === c, c.a, c.text, c.none, c.yes, c.half, await page.thenable];
    }""")

def layout(p):
    for k, v in json.loads(p.inner_text("#layout")).items(): yield k, v

def todo(p):
    html = lambda: p.evaluate("""() => { const f = (n) => n.nodeType === 3 ? n.data : `<${n.nodeName} ${[...n.attributes].map((a) => a.name + '=' + a.value).sort().join(' ')}>${[...n.childNodes].map(f).join('')}</>`; return f(document.getElementById('root')); }""")
    yield html()
    p.locator("#todo-text").press_sequentially("牛乳 & milk")
    yield html(), p.input_value("#todo-text")
    p.keyboard.press("Enter")
    yield html(), p.input_value("#todo-text"), p.evaluate("document.activeElement.id")
    p.locator("li input").nth(3).click(); p.click("#filter-done")
    yield html(), p.locator("li input:checked").count()
    p.locator("li button").first.click(); p.click("#filter-all")
    yield html()
    p.click("#nav-counter"); p.click("#inc"); p.click("#inc"); p.click("#dec")
    yield html()
    p.click("#nav-timer"); p.wait_for_timeout(2300)
    yield p.inner_text("#sec")
    p.click("#timer"); p.wait_for_timeout(1200)
    yield html()

class Handler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass

root = pathlib.Path(__file__).resolve().parent.parent
server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), functools.partial(Handler, directory=root))
threading.Thread(target=server.serve_forever, daemon=True).start()
failed = 0
with sync_playwright() as pw:
    browser = pw.chromium.launch()
    scenarios = [(f, "app-plain", f"app-{k}", "#list") for k in ("raw", "go") if k in (sys.argv[1:] or ["go"]) for f in (portal, title, events, form, list_, layout, bridge)]
    if not sys.argv[1:] or "todo" in sys.argv: scenarios.append((todo, "todo-jsx", "todo-go", "#todo-text"))
    for scenario, a, b, ready in scenarios:
        got = {}
        for kind, file in ("plain", a), ("go", b):
            page = browser.new_context(has_touch=True, viewport={"width": 900, "height": 900}).new_page()
            page.set_default_timeout(10000)
            errors = []
            page.on("pageerror", lambda e: errors.append(str(e)))
            page.on("console", lambda m: errors.append(m.text) if m.type == "error" or "panic" in m.text else None)
            page.goto(f"http://127.0.0.1:{server.server_port}/e2e/dist/{file}.html")
            page.wait_for_selector(ready, timeout=60000)
            page.wait_for_timeout(200)
            out = []
            try:
                for x in scenario(page): out.append(x)
            except Exception as e:
                errors.append(str(e).split("\n")[0])
            got[kind] = out, errors
            page.context.close()
        name = scenario.__name__.strip("_")
        ok = got["plain"] == got["go"] and got["plain"][0] and not got["go"][1]
        print("ok  " if ok else "FAIL", name, f"{len(got['plain'][0])}項目")
        if not ok:
            failed += 1
            (a, ea), (b, eb) = got["plain"], got["go"]
            for i in range(max(len(a), len(b))):
                x, y = (l[i] if i < len(l) else "なし" for l in (a, b))
                if x != y: print(f"     素のReact: {x}\n     Go版:      {y}")
            for e in ea: print("     素のReactのエラー:", e[:300])
            for e in eb: print("     Go版のエラー:", e[:300])
    browser.close()
sys.exit(failed > 0)
