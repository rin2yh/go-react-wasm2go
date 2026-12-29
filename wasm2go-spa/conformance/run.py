"""React本体のテストを、Go化したQuickJSと本物のDOM（Chromium）の上で動かす。wasm2go-spa で実行する。

    node conformance/pack.mjs <reactのチェックアウト>
    python3 conformance/run.py [-run 正規表現] [-v] [-expect ファイル | -write ファイル]"""
import argparse, functools, http.server, json, os, pathlib, re, subprocess, sys, threading, time
from concurrent.futures import ThreadPoolExecutor
from playwright.sync_api import sync_playwright

p = argparse.ArgumentParser()
p.add_argument("-run", default="", help="実行するテストファイル名の正規表現")
p.add_argument("-v", action="store_true", help="失敗の内容を表示する")
p.add_argument("-j", type=int, default=os.cpu_count(), help="並列数")
p.add_argument("-idle", type=float, default=3, help="この秒数、何も起きなければ、待っているテストを失敗にする")
p.add_argument("-limit", type=float, default=300, help="1つのテストの上限（秒）")
p.add_argument("-plain", action="store_true", help="QuickJSを使わず、ブラウザのJSエンジンで動かす。ブラウザとjsdomの違いを見分けるため")
p.add_argument("-expect", help="一覧にあるテストが失敗したら、終了コードを1にする")
p.add_argument("-porffor", choices=["raw", "go"], help="PorfforでCにしたものを動かす（../porffor/conformance）。rawは、Goに変換する前のwasm")
p.add_argument("-write", help="Passしたテストの一覧を書き出す")
p.add_argument("-json", help="全結果をJSONで書き出す")
args = p.parse_args()

root = pathlib.Path(__file__).resolve().parent.parent
subprocess.run(["go", "build", "-ldflags=-s -w", "-o", str(root / "conformance/dist/run.wasm"), "./cmd/conformance"], cwd=root / "go", check=True, env={**os.environ, "GOOS": "js", "GOARCH": "wasm"})
goroot = subprocess.check_output(["go", "env", "GOROOT"], text=True).strip()
# テストがタイマーを差し替えても、Goのランタイムは本物を使う
(root / "conformance/dist/wasm_exec.js").write_text("{ const setTimeout = window.setTimeout.bind(window), clearTimeout = window.clearTimeout.bind(window);\n" + pathlib.Path(goroot, "lib/wasm/wasm_exec.js").read_text() + "}")
PAGE = """<!DOCTYPE html><meta charset="utf-8"><script src="/conformance/dist/wasm_exec.js"></script><script>
events = []; last = performance.now();
send = (kind, data) => { last = performance.now(); events.push([kind, JSON.parse(data)]); };
start = async (names) => {
  scripts = await Promise.all(names.map(async (n) => new Uint8Array(await (await fetch("/conformance/dist/" + n + ".qjsbc")).arrayBuffer())));
  const go = new Go();
  const { instance } = await WebAssembly.instantiateStreaming(fetch("/conformance/dist/run.wasm"), go.importObject);
  document.querySelectorAll("script").forEach((s) => s.remove());
  go.run(instance);
};
porffor = async (names, wasm) => { // 複数のテストが1つのwasmに入っていて、名前で選ぶ
  nodeEnv = names[0] === "node"; testName = names.at(-1).slice("tests/".length);
  if (wasm.endsWith(".raw.wasm")) return startRaw(wasm);
  const go = new Go(), { instance } = await WebAssembly.instantiateStreaming(fetch(wasm), go.importObject);
  document.querySelectorAll("script").forEach((s) => s.remove());
  go.run(instance);
};
plain = async (names) => {
  document.querySelectorAll("script").forEach((s) => s.remove());
  __send = (kind, data) => send(kind, data); __asUser = (f) => f(); __page = (k, v) => (v === undefined ? window[k] : void (window[k] = v));
  // テストは global.document などを差し替えるが、本物のwindowでは変えられない。withで、コードから見えるものだけを差し替える。
  const own = Object.assign(Object.create(null), { window, document, navigator });
  const at = (k) => (k in own ? own : window);
  own.global = new Proxy({}, {
    get: (_, k) => at(k)[k], set: (_, k, v) => { at(k)[k] = v; return true; }, has: (_, k) => k in window,
    deleteProperty: (_, k) => delete window[k], defineProperty: (_, k, d) => Reflect.defineProperty(at(k), k, d),
  });
  __scope = own;
  for (const n of names) {
    const s = document.createElement("script"); s.textContent = "with (__scope) {" + (await (await fetch("/conformance/dist/" + n + ".js")).text()) + "\\n}//# sourceURL=" + n;
    document.head.append(s); s.remove();
  }
};
take = () => [events.splice(0), last];
</script><body></body>"""

class Handler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_GET(self):
        if self.path != "/": return super().do_GET()
        b = PAGE.encode()
        self.send_response(200); self.send_header("Content-Type", "text/html"); self.send_header("Content-Length", str(len(b))); self.end_headers(); self.wfile.write(b)

server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), functools.partial(Handler, directory=root))
threading.Thread(target=server.serve_forever, daemon=True).start()
local = threading.local()

def attempt(name, env, skip):
    """結果、ファイル全体の失敗、時間切れになったテストを返す。"""
    if not hasattr(local, "browser"): local.browser = sync_playwright().start().chromium.launch(args=["--js-flags=--stack-size=7000"] if args.porffor == "raw" else [])
    results, running, begun, seen, since, polls = [], None, time.time(), None, 0, 0
    ctx, held, home = local.browser.new_context(), [], f"http://localhost:{server.server_port}/"
    try:
        page = ctx.new_page(); page.set_default_timeout(args.limit * 1000)
        crash = []
        page.on("console", lambda m: crash.append(m.text) if m.text.startswith(("panic:", "fatal error:", "exit code")) else None)
        # jsdomと同じく、外部のサイトと、テストが作ったdocumentのCSSや画像は読み込まない。失敗にするとerrorイベントが起きるので、返事をしないでおく
        ctx.route(lambda url: "/conformance/dist/" not in url, lambda r: held.append(r) if r.request.frame.parent_frame or not r.request.url.startswith(home) else r.continue_())
        page.goto(home)
        if skip: page.evaluate("(s) => { skipTests = s; }", skip)
        if args.porffor: page.add_script_tag(url="/conformance/dist/porffor/host.js")
        page.evaluate("(n) => plain(n)" if args.plain else f"(n) => void porffor(n, '/conformance/dist/porffor/{group[name]}.{args.porffor}.wasm')" if args.porffor else "(n) => start(n)", (["node"] if env == "node" else []) + ["base", "tests/" + name])
        while True:
            page.wait_for_timeout(50)
            if crash: return results, crash[0], running
            events, last = page.evaluate("take()")
            for kind, d in events:
                begun = time.time()
                if kind == "start": running = d["id"]
                elif kind == "result": results.append(d); running = None
                elif kind == "done": return results, d.get("error"), None
            # QuickJSが動いた時刻が変わらないまま、手すきのページから何度も返事があったときだけ、止まったとみなす。
            # 1回の返事では、長い処理の後始末に時間がかかっただけのことがある。
            if last != seen: seen, since, polls = last, time.time(), 0
            polls += 1
            if polls > 10 and time.time() - since > args.idle:
                page.evaluate("globalThis.stall?.()")
                seen = None
            if time.time() - begun > args.limit: return results, "途中で止まった", running
    except Exception as e:
        return results, str(e).split("\n")[0], running
    finally:
        try:
            for r in held: r.abort()
            ctx.close()
        except Exception: pass

def run(item):
    env, name = item
    t, skip = time.time(), []
    while True:
        results, err, hung = attempt(name, env, skip)
        if not hung or len(skip) > 5: break
        skip.append(hung)
    return name, results, err, time.time() - t

files = [l.split(" ", 1) for l in (root / "conformance/dist/tests.txt").read_text().splitlines()]
files = [f for f in files if re.search(args.run, f[1]) and not (args.plain and f[0] == "node")] # Nodeの環境のテストにDOMは関係ない
group = {} # Porfforでは、テストがどのwasmに入っているか。まだ作っていない組のテストは動かさない
if args.porffor:
    for g in sorted((root / "conformance/dist/porffor").glob(f"*.{args.porffor}.wasm")):
        name = g.name.split(".")[0]
        group |= dict.fromkeys(g.with_name(name + ".txt").read_text().split(), name)
    files = [f for f in files if f[1] in group]
begun, passed, total, out = time.time(), set(), {"pass": 0, "fail": 0, "skip": 0}, {}
with ThreadPoolExecutor(args.j) as pool:
    for name, results, err, took in pool.map(run, files):
        n = {k: sum(r["status"] == k for r in results) for k in total}
        for k in total: total[k] += n[k]
        passed |= {f"{name} › {r['id']}".replace("\n", "\\n") for r in results if r["status"] == "pass"}
        out[name] = {"error": err, "results": results}
        print("FAIL" if err or n["fail"] else "ok  ", f"{name:62} pass {n['pass']:4}  fail {n['fail']:4}  skip {n['skip']:3}  {took:6.1f}s", flush=True)
        if err: print("    ", err if args.v else err.split("\n")[0][:300])
        if args.v:
            for r in results:
                if r["status"] == "fail": print("  -", r["id"], "\n      " + r["error"].replace("\n", "\n      "))
print(f"\npass {total['pass']}  fail {total['fail']}  skip {total['skip']}  ({len(files)} ファイル, {time.time() - begun:.0f}秒)")
if args.json: pathlib.Path(args.json).write_text(json.dumps(out))
if args.write: pathlib.Path(args.write).write_text("\n".join(sorted(passed)) + "\n")
bad = 0
if args.expect:
    for l in pathlib.Path(args.expect).read_text().splitlines():
        if re.search(args.run, l.split(" › ")[0]) and l not in passed:
            name, _, id = l.partition(" › ")
            why = next((r["error"] for r in out.get(name, {}).get("results", []) if r["id"].replace("\n", "\\n") == id and r.get("error")), "結果がない")
            print("以前はPass:", l, "\n      " + "\n      ".join(why.split("\n")[:12])); bad += 1
    if bad: print(bad, "件")
sys.stdout.flush()
os._exit(bad > 0)
