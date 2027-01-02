package e2e

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/goreact/dev/e2e/web"
)

func TestE2ESite(t *testing.T) {
	defer failOnPanic(t)
	site, tool := project{filepath.Join(web.Must(web.Root()), "site")}, filepath.Join(t.TempDir(), "site")
	site.run("go", "build", "-o", tool, ".")
	addr, stop := site.serve(5*time.Minute, tool)
	defer stop()
	url := "http://" + addr

	if served := fetch(url + "/from-react.html"); !strings.Contains(served, `<title>Coming from React - goreact</title>`) || !strings.Contains(served, `<h1 id="coming-from-react">Coming from React</h1>`) || !strings.Contains(served, `<a aria-current="page" href="from-react.html">`) {
		t.Fatalf("the page was not written as HTML:\n%s", served)
	}
	if image := fetch(url + "/docs/todo.png"); !strings.HasPrefix(image, "\x89PNG") {
		t.Errorf("the image of the first page is not served: %.20q", image)
	}

	browser := web.Must(web.Launch())
	defer browser.Close()
	p := web.Must(browser.NewPage())
	p.SetDefaultTimeout(10_000)
	log := watch(p, func(m playwright.ConsoleMessage) bool { return m.Type() == "error" || m.Type() == "warning" })
	web.Must(p.Goto(url))
	served := web.Must(p.InnerHTML("#content"))
	if !clickCounter(p, time.Minute) {
		t.Fatal("the page did not start responding")
	}
	if got := web.Must(p.InnerHTML("#content")); got != served || !strings.Contains(got, `<h1 id="goreact">goreact</h1>`) {
		t.Errorf("the content changed when the wasm took the page over:\n%s", got)
	}
	click(p, `nav a[href="api.html"]`)
	web.Do(p.WaitForURL(url + "/api.html"))
	if got := web.Must(p.Title()); got != "The goreact command - goreact" {
		t.Errorf("the link in the menu opened %q", got)
	}
	for _, l := range log.Lines() {
		t.Error("page error: ", l)
	}
}
