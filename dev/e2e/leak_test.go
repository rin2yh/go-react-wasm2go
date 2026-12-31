package e2e

import (
	"fmt"
	"testing"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/goreact/dev/e2e/web"
)

func TestE2ELeak(t *testing.T) {
	for _, name := range []string{"plain", "raw", "go"} {
		t.Run(name, func(t *testing.T) { leak(t, name) })
	}
}

func leak(t *testing.T, name string) {
	defer failOnPanic(t)
	release := make(chan struct{})
	port := serveLeak(release)
	browser := web.Must(web.Launch())
	defer browser.Close()
	p := web.Must(browser.NewPage())
	errs := watch(p, func(playwright.ConsoleMessage) bool { return true })
	web.Must(p.Goto(fmt.Sprintf("http://localhost:%d/leak-%s.html", port, name), playwright.PageGotoOptions{WaitUntil: playwright.WaitUntilStateCommit}))
	web.Must(p.WaitForSelector("#toggle", playwright.PageWaitForSelectorOptions{Timeout: playwright.Float(10000)}))
	cdp := web.Must(p.Context().NewCDPSession(p))
	for range 6 {
		nodes, listeners := toggle(p, cdp)
		t.Logf("elements %v, listeners %v", nodes, listeners)
		if nodes >= 6000 || listeners >= 8000 {
			t.Error("things no longer in use remain")
		}
	}
	web.Must(p.Evaluate(`() => { document.querySelector('label a').click(); document.getElementById('kept').dispatchEvent(new Event('check', { bubbles: true })); }`))
	close(release)
	web.Must(p.WaitForFunction("document.body.dataset.loaded", nil, playwright.PageWaitForFunctionOptions{Timeout: playwright.Float(5000)}))
	for _, c := range []struct{ expr, want string }{
		{"document.title", "kept 1 true true"},
		{"document.body.dataset.loaded", "1IMG"},
		{"document.body.dataset.retries", "270"},
	} {
		if got := fmt.Sprint(web.Must(p.Evaluate(c.expr))); got != c.want {
			t.Errorf("%s = %q", c.expr, got)
		}
	}
	for _, e := range errs.Lines() {
		t.Error(e)
	}
}
