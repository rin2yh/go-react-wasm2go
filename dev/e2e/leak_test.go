package e2e

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/go-react-wasm2go/dev/e2e/web"
)

// TestLeak は、画面の出し入れを繰り返し、ブラウザに残る要素とリスナーの数が増え続けないことを確かめる。
func TestLeak(t *testing.T) {
	for _, name := range []string{"plain", "raw", "go"} {
		t.Run(name, func(t *testing.T) { leak(t, name) })
	}
}

func leak(t *testing.T, name string) {
	defer failOnPanic(t)
	release := make(chan struct{}) // 画像の読み込みを、ここが閉じるまで待たせる
	files := http.FileServer(http.Dir(filepath.Join(web.Must(web.Dev()), "e2e", "dist")))
	port := web.Must(web.Serve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "slow.svg") {
			files.ServeHTTP(w, r)
			return
		}
		select {
		case <-release:
		case <-time.After(time.Minute):
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>`))
	})))
	browser := web.Must(web.Launch())
	defer browser.Close()
	p := web.Must(browser.NewPage())
	var errs web.Log
	p.OnConsole(func(m playwright.ConsoleMessage) { errs.Add(m.Text()) })
	p.OnPageError(func(err error) { errs.Add(err.Error()) })
	web.Must(p.Goto(fmt.Sprintf("http://localhost:%d/leak-%s.html", port, name), playwright.PageGotoOptions{WaitUntil: playwright.WaitUntilStateCommit}))
	web.Must(p.WaitForSelector("#toggle", playwright.PageWaitForSelectorOptions{Timeout: playwright.Float(10000)}))
	cdp := web.Must(p.Context().NewCDPSession(p))
	for range 6 {
		for range 3 { // 外す -> 知らせが届く -> その先のものも外れる
			web.Must(p.Evaluate(`async () => { const b = document.getElementById('toggle'); for (let i = 0; i < 60; i++) { b.click(); if (i % 4 === 0) document.dispatchEvent(new Event('roots')); await new Promise((r) => setTimeout(r)); } }`))
			web.Must(cdp.Send("HeapProfiler.collectGarbage", nil))
			time.Sleep(200 * time.Millisecond)
		}
		c := web.Must(cdp.Send("Memory.getDOMCounters", nil)).(map[string]any)
		nodes, listeners := number(c["nodes"]), number(c["jsEventListeners"])
		t.Logf("要素 %v、リスナー %v", nodes, listeners)
		if nodes >= 6000 || listeners >= 8000 { // 1回で、要素は約1.2万、リスナーは約1.6万できる
			t.Error("使い終えたものが残っている")
		}
	}
	web.Must(p.Evaluate(`() => { document.querySelector('label a').click(); document.getElementById('kept').dispatchEvent(new Event('check', { bubbles: true })); }`))
	close(release)
	web.Must(p.WaitForFunction("document.body.dataset.loaded", nil, playwright.PageWaitForFunctionOptions{Timeout: playwright.Float(5000)}))
	for _, c := range []struct{ expr, want string }{
		{"document.title", "kept 1 true true"},
		{"document.body.dataset.loaded", "1IMG"},
	} {
		if got := web.Must(p.Evaluate(c.expr)); got != c.want {
			t.Errorf("%s = %q", c.expr, got)
		}
	}
	for _, e := range errs.Lines() {
		t.Error(e)
	}
}

func number(v any) float64 {
	switch v := v.(type) {
	case int:
		return float64(v)
	case float64:
		return v
	}
	panic(fmt.Sprintf("数ではない: %v", v))
}

// failOnPanic は、web.MustとDoの失敗をテストの失敗にする。
func failOnPanic(t *testing.T) {
	if r := recover(); r != nil {
		t.Errorf("%v", r)
	}
}
