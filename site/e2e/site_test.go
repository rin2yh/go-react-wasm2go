package e2e

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rin2yh/goreact/dev/e2e/web"
)

func TestE2ESite(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("%v", r)
		}
	}()
	dist := t.TempDir()
	build := exec.Command("go", "run", "..", "-o", dist)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %v\n%s", build.Args, err, out)
	}
	read := func(name string) string { return string(web.Must(os.ReadFile(filepath.Join(dist, name)))) }

	if served := read("from-react.html"); !strings.Contains(served, `<title>Coming from React - goreact</title>`) || !strings.Contains(served, `<h1 id="coming-from-react">Coming from React</h1>`) || !strings.Contains(served, `<a aria-current="page" href="from-react.html">`) {
		t.Fatalf("the page was not written as HTML:\n%s", served)
	}
	if image := read("docs/todo.png"); !strings.HasPrefix(image, "\x89PNG") {
		t.Errorf("the image of the first page is not written: %.20q", image)
	}

	url := fmt.Sprintf("http://127.0.0.1:%d/goreact", web.Must(web.Serve(http.StripPrefix("/goreact", http.FileServer(http.Dir(dist))))))
	browser := web.Must(web.Launch())
	defer browser.Close()
	p := web.Must(browser.NewPage())
	p.SetDefaultTimeout(10_000)
	log := watch(p)
	web.Must(p.Goto(url + "/"))
	served := web.Must(p.InnerHTML("#content"))
	if !clickCounter(p, time.Minute) {
		t.Fatal("the page did not start responding")
	}
	if got := web.Must(p.InnerHTML("#content")); got != served || !strings.Contains(got, `<h1 id="goreact">goreact</h1>`) {
		t.Errorf("the content changed when the wasm took the page over:\n%s", got)
	}
	web.Do(p.Click(`nav a[href="api.html"]`))
	web.Do(p.WaitForURL(url + "/api.html"))
	if got := web.Must(p.Title()); got != "The goreact command - goreact" {
		t.Errorf("the link in the menu opened %q", got)
	}
	for _, l := range log.Lines() {
		t.Error("page error: ", l)
	}
}
