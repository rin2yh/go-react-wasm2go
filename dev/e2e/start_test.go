package e2e

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/goreact/dev/e2e/web"
)

func TestE2EStart(t *testing.T) {
	defer failOnPanic(t)
	root, dir := web.Must(web.Root()), t.TempDir()
	readme := string(web.Must(os.ReadFile(filepath.Join(root, "site", "content", "index.md"))))
	code := regexp.MustCompile("(?s)```go\n(.*?)```").FindStringSubmatch(readme)[1]
	app := project{dir}
	app.write("main.go", code)
	app.write("public/a.css", "p{}")
	app.run("go", "mod", "init", "hello")
	app.run("go", "mod", "edit", "-replace", module+"="+root, "-require", module+"@v0.0.0")
	tool := filepath.Join(dir, "goreact")
	app.run("go", "build", "-o", tool, module+"/cmd/goreact")

	browser := web.Must(web.Launch())
	defer browser.Close()
	p := web.Must(browser.NewPage())
	build := playwright.Float(300_000)
	counter := func(url string) {
		web.Must(p.Goto(url))
		web.Must(p.WaitForSelector("button", playwright.PageWaitForSelectorOptions{Timeout: build}))
		for range 3 {
			web.Do(p.Click("button"))
		}
		web.Must(p.WaitForFunction("document.querySelector('button').textContent === 'count: 3'", nil, playwright.PageWaitForFunctionOptions{Timeout: playwright.Float(5000)}))
		res := web.Must(http.Get(url + "a.css"))
		defer res.Body.Close()
		if css := string(web.Must(io.ReadAll(res.Body))); css != "p{}" {
			t.Errorf("a.css = %q", css)
		}
	}

	addr, stop := app.serve(10*time.Second, tool, "dev")
	defer stop()
	counter("http://" + addr + "/")

	warned := web.Must(p.ExpectConsoleMessage(func() error {
		app.write("main.go", strings.Replace(code, "tag.ButtonProps{OnClick:", `react.Props{"onclick":`, 1))
		_, err := p.Reload()
		return err
	}, playwright.PageExpectConsoleMessageOptions{Timeout: build, Predicate: func(m playwright.ConsoleMessage) bool { return m.Type() == "error" }}))
	if got := warned.Text(); !strings.Contains(got, "Did you mean") || !strings.Contains(got, "onclick onClick") {
		t.Errorf("warnings = %q", got)
	}

	vet := exec.Command(tool, "vet")
	vet.Dir = dir
	if out, err := vet.CombinedOutput(); err == nil || !strings.Contains(string(out), "invalid prop onclick on <button>. Did you mean onClick?") {
		t.Errorf("vet = %v\n%s", err, out)
	}

	app.write("main.go", strings.Replace(code, "c.UseState(0)", "c.UseState(zero)", 1))
	web.Must(p.Reload())
	web.Must(p.WaitForFunction("document.body.textContent.includes('undefined: zero')", nil, playwright.PageWaitForFunctionOptions{Timeout: build}))
	app.write("main.go", code)

	for range 2 {
		app.run(tool, "build")
	}
	if !strings.HasPrefix(app.read("dist/app.js"), "// "+generated+"\n") || !strings.Contains(app.read("dist/index.html"), "<!-- "+generated+" -->") {
		t.Error("no generated-code notice")
	}
	if strings.Contains(app.read("dist/app.wasm"), "Did you mean") {
		t.Error("build includes the development build of React")
	}
	counter(fmt.Sprintf("http://127.0.0.1:%d/", web.Must(web.Serve(http.FileServer(http.Dir(filepath.Join(dir, "dist")))))))
}
