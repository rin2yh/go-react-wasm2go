"""READMEの「試す」を、外のプロジェクトとしてそのままなぞる。main.goは、READMEのコードを使う。"""
import http.server, os, pathlib, re, socket, subprocess, tempfile, threading, time, urllib.request
from functools import partial
from playwright.sync_api import sync_playwright

repo = pathlib.Path(__file__).resolve().parent.parent
module = "github.com/rin2yh/go-react-wasm2go"
code = re.search(r"```go\n(.*?)```", (repo / "README.md").read_text(), re.S)[1]
with socket.socket() as s:
    s.bind(("127.0.0.1", 0))
    addr = "127.0.0.1:%d" % s.getsockname()[1]

with tempfile.TemporaryDirectory() as tmp, sync_playwright() as p:
    run = partial(subprocess.run, cwd=tmp, check=True)
    main, public = pathlib.Path(tmp, "main.go"), pathlib.Path(tmp, "public")
    main.write_text(code)
    public.mkdir()
    (public / "a.css").write_text("p{}")
    run(["go", "mod", "init", "hello"])
    # 公開済みの版の代わりに、手元のものを使う
    run(["go", "mod", "edit", "-replace", f"{module}={repo}", "-require", f"{module}@v0.0.0"])
    tool = pathlib.Path(tmp, "goreact")
    run(["go", "build", "-o", tool, f"{module}/cmd/goreact"])
    page = p.chromium.launch().new_page()

    def counter(url):
        page.goto(url)
        button = page.locator("button")
        button.wait_for(timeout=300_000)
        for _ in range(3): button.click()
        page.wait_for_function("document.querySelector('button').textContent === 'count: 3'", timeout=5000)
        assert urllib.request.urlopen(url + "a.css").read() == b"p{}"

    dev = subprocess.Popen([tool, "dev", "-addr", addr], cwd=tmp)
    try:
        for _ in range(100):
            try: socket.create_connection(addr.split(":")).close(); break
            except OSError: time.sleep(0.1)
        counter(f"http://{addr}/")
        print("ok   dev")
        main.write_text(code.replace("UseState(0)", "UseState(zero)"))
        page.reload()
        page.wait_for_function("document.body.textContent.includes('undefined: zero')", timeout=300_000)
        print("ok   ビルドの失敗をページに出す")
        main.write_text(code)
    finally:
        dev.kill()
        dev.wait()

    for _ in range(2): run([tool, "build"])  # 2回目は上書きになる
    print(sorted(os.listdir(pathlib.Path(tmp, "dist"))))
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), partial(http.server.SimpleHTTPRequestHandler, directory=pathlib.Path(tmp, "dist")))
    threading.Thread(target=server.serve_forever, daemon=True).start()
    counter(f"http://127.0.0.1:{server.server_port}/")
    print("ok   build")
