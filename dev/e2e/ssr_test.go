package e2e

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/goreact/dev/e2e/web"
)

func TestE2ESSR(t *testing.T) {
	defer failOnPanic(t)
	repo, tool := project{web.Must(web.Root())}, filepath.Join(t.TempDir(), "ssr")
	repo.run("go", "build", "-o", tool, "./examples/ssr")
	addr, stop := repo.serve(5*time.Minute, tool)
	defer stop()
	url := "http://" + addr

	if served := fetch(url); !strings.Contains(served, `<p id="hello">Hello</p>`) {
		t.Fatalf("the server did not render the page:\n%s", served)
	}

	browser := web.Must(web.Launch())
	defer browser.Close()
	p := web.Must(browser.NewPage())
	p.SetDefaultTimeout(10_000)
	log := watch(p, func(m playwright.ConsoleMessage) bool { return m.Type() == "error" || m.Type() == "warning" })
	web.Do(p.AddInitScript(playwright.Script{Content: playwright.String(showServed)}))
	web.Must(p.Goto(url))
	if got := web.Must(p.Title()); got != "Hello" {
		t.Errorf("before the wasm started, the page showed %q", got)
	}
	name := p.GetByLabel("Name")
	for start := time.Now(); text(p, "#hello") != "Hello, Gopher"; time.Sleep(100 * time.Millisecond) {
		if time.Since(start) > time.Minute {
			t.Fatal("the page did not start responding")
		}
		web.Do(name.Fill(""))
		web.Do(name.Fill("Gopher"))
	}
	for _, l := range log.Lines() {
		t.Error("page error: ", l)
	}
}
