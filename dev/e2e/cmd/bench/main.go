package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/go-react-wasm2go/dev/e2e/web"
)

var (
	names = []string{"rows", "rows-go", "window", "window-go", "pe-functional-components", "pe-class-components", "pe-no-components", "hacker-news"}
	steps = map[string][]string{
		"rows":   {"inc", "create", "update", "select", "clear", "mount", "clear"},
		"window": {"inc", "create", "update", "select", "scroll", "jump", "clear", "mount", "clear"},
	}
)

const run = `async ([steps, n]) => {
  // From the scroll event to the DOM update. scroll moves by 3 rows, and jump moves off the screen
  const SCROLL = { scroll: 60, jump: 10000 };
  const scroll = (y) => new Promise((done, fail) => {
    const view = document.getElementById("view");
    let t;
    document.addEventListener("scroll", () => { t = performance.now(); }, { capture: true, once: true });
    const seen = new MutationObserver(() => { const d = performance.now() - t; seen.disconnect(); clearTimeout(timer); done(d); });
    seen.observe(view, { childList: true, subtree: true });
    const timer = setTimeout(() => fail(new Error("scrolling did not update the DOM")), 5000);
    view.scrollTop += y;
  });
  const click = async (id) => {
    const t = performance.now();
    document.getElementById(id).click();
    await null; await null;
    return performance.now() - t;
  };
  const out = Object.fromEntries(steps.map((s) => [s, []]));
  for (let i = 0; i < n + 2; i++) for (const s of steps) {
    await new Promise((r) => setTimeout(r, 20));
    const d = await (SCROLL[s] ? scroll(SCROLL[s]) : click(s));
    if (i >= 2) out[s].push(d);
  }
  return Object.fromEntries(steps.map((s) => [s, out[s].sort((a, b) => a - b)[out[s].length >> 1]]));
}`

func main() {
	port := web.Must(web.Serve(http.FileServer(http.Dir(web.Must(web.Dev())))))
	browser := web.Must(web.Launch())
	if len(os.Args) > 1 {
		names = os.Args[1:]
	}
	for _, name := range names {
		base := strings.TrimSuffix(name, "-go")
		todo, ok := steps[base]
		if !ok {
			todo = []string{"mount", "update", "unmount"}
		}
		measure := func(page, name string) map[string]any {
			p := web.Must(browser.NewPage())
			defer p.Close()
			p.OnConsole(func(m playwright.ConsoleMessage) {
				if !strings.Contains(m.Text(), "404") {
					fmt.Printf("  console: %.300s\n", m.Text())
				}
			})
			web.Must(p.Goto(fmt.Sprintf("http://127.0.0.1:%d/bench/%s.html#%s", port, page, name)))
			web.Must(p.WaitForSelector("#"+todo[0], playwright.PageWaitForSelectorOptions{Timeout: playwright.Float(60000)}))
			p.WaitForTimeout(2500)
			return web.Must(p.Evaluate(run, []any{todo, 9})).(map[string]any)
		}
		plain, converted, seen := measure("plain", base), measure("go", name), map[string]bool{}
		for _, s := range todo {
			if !seen[s] {
				a, b := number(plain[s]), number(converted[s])
				fmt.Printf("%-26s %-8s %8.1f %9.1f  x%.0f\n", name, s, a, b, b/max(a, 0.05))
			}
			seen[s] = true
		}
	}
	web.Do(browser.Close())
}

func number(v any) float64 {
	if n, ok := v.(int); ok {
		return float64(n)
	}
	return v.(float64)
}
