package e2e

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/go-react-wasm2go/dev/e2e/web"
)

func serveLeak(release <-chan struct{}) (port int) {
	files := http.FileServer(http.Dir(filepath.Join(web.Must(web.Dev()), "e2e", "dist")))
	return web.Must(web.Serve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
}

func toggle(p playwright.Page, cdp playwright.CDPSession) (nodes, listeners float64) {
	for range 3 {
		web.Must(p.Evaluate(`async () => { const b = document.getElementById('toggle'); for (let i = 0; i < 60; i++) { b.click(); if (i % 4 === 0) document.dispatchEvent(new Event('roots')); await new Promise((r) => setTimeout(r)); } }`))
		web.Must(cdp.Send("HeapProfiler.collectGarbage", nil))
		time.Sleep(200 * time.Millisecond)
	}
	c := web.Must(cdp.Send("Memory.getDOMCounters", nil)).(map[string]any)
	return number(c["nodes"]), number(c["jsEventListeners"])
}

func number(v any) float64 {
	switch v := v.(type) {
	case int:
		return float64(v)
	case float64:
		return v
	}
	panic(fmt.Sprintf("not a number: %v", v))
}
