// gotest は、GOOS=js のGoのテストを、Chromiumの中で動かす。go test の -exec に渡す。
//
//	go -C internal/e2e build -o ../bin/ ./cmd/...
//	GOOS=js GOARCH=wasm go test -exec "$PWD/bin/gotest" ./react ./browser
package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/go-react-wasm2go/internal/e2e/web"
)

const page = "<!DOCTYPE html><meta charset=utf-8><body><script src=wasm_exec.js></script>"

const run = `async ([argv, env]) => {
  const go = new Go(); let code = 0;
  go.argv = argv; go.env = env; go.exit = (c) => { code = c; };
  await go.run((await WebAssembly.instantiateStreaming(fetch("test.wasm"), go.importObject)).instance);
  return code;
}`

func main() {
	argv := []string{"test"}
	for _, a := range os.Args[2:] {
		if !strings.HasPrefix(a, "-test.testlogfile") {
			argv = append(argv, a)
		}
	}
	env := map[string]any{} // gomuは、どのコードを変えるかを環境変数で伝える
	for _, e := range os.Environ() {
		if k, v, _ := strings.Cut(e, "="); strings.HasPrefix(k, "GOMU_") {
			env[k] = v
		}
	}
	js := web.Must(web.WasmExec())
	port := web.Must(web.Serve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/wasm_exec.js":
			w.Header().Set("Content-Type", "text/javascript")
			w.Write(js)
		case "/test.wasm":
			w.Header().Set("Content-Type", "application/wasm")
			http.ServeFile(w, r, os.Args[1])
		default:
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(page))
		}
	})))
	browser := web.Must(web.Launch("--js-flags=--expose-gc")) // 漏れのテストがGCを呼ぶ
	p := web.Must(browser.NewPage())
	p.OnConsole(func(m playwright.ConsoleMessage) { fmt.Println(m.Text()) })
	p.OnPageError(func(err error) { fmt.Println("ページのエラー:", err) })
	web.Must(p.Goto(fmt.Sprintf("http://127.0.0.1:%d/", port)))
	code := web.Must(p.Evaluate(run, []any{argv, env})).(int)
	web.Do(browser.Close())
	os.Exit(code)
}
