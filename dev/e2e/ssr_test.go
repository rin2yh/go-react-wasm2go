package e2e

import (
	"path/filepath"
	"regexp"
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

	served := fetch(url)
	id := regexp.MustCompile(`<label for="([^"]+)">Name</label><input id="([^"]+)" value=""/>`).FindStringSubmatch(served)
	if id == nil || id[1] != id[2] || !strings.Contains(served, `<p id="hello">Hello</p>`) || !strings.Contains(served, `id="todo-add"`) {
		t.Fatalf("the server did not render the page:\n%s", served)
	}

	browser := web.Must(web.Launch())
	defer browser.Close()
	p := web.Must(browser.NewPage())
	p.SetDefaultTimeout(10_000)
	log := watch(p, func(m playwright.ConsoleMessage) bool { return m.Type() == "error" || m.Type() == "warning" })
	web.Do(p.AddInitScript(playwright.Script{Content: playwright.String(markServed)}))
	web.Must(p.Goto(url))
	if got := web.Must(p.Title()); got != "Hello" {
		t.Errorf("before the wasm started, the page showed %q", got)
	}
	for start := time.Now(); text(p, "#hello") != "Hello, Gopher"; time.Sleep(100 * time.Millisecond) {
		if time.Since(start) > time.Minute {
			t.Fatal("the page did not start responding")
		}
		web.Do(p.Fill("#"+id[1], ""))
		web.Do(p.Fill("#"+id[1], "Gopher"))
	}
	web.Do(p.Fill("#todo-text", "hydrate"))
	click(p, "#todo-add")
	waitText(p, "#root ul li:last-child label", "hydrate")
	if kept := eval(p, allServedKept); kept != true {
		t.Error("the elements from the server were replaced")
	}
	if got := eval(p, `document.querySelector("#root label").htmlFor`); got != id[1] {
		t.Errorf("the label points at %q, and the server rendered %q", got, id[1])
	}
	for _, l := range log.Lines() {
		t.Error("page error: ", l)
	}
}
