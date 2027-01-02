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

func TestE2EPlayground(t *testing.T) {
	defer failOnPanic(t)
	repo, tool := project{web.Must(web.Root())}, filepath.Join(t.TempDir(), "playground")
	repo.run("go", "build", "-o", tool, "./examples/playground")
	addr, stop := repo.serve(10*time.Minute, tool)
	defer stop()

	browser := web.Must(web.Launch())
	defer browser.Close()
	p := web.Must(browser.NewPage())
	p.SetDefaultTimeout(10_000)
	log := watch(p, func(m playwright.ConsoleMessage) bool { return m.Type() == "error" || m.Type() == "warning" })
	web.Must(p.Goto("http://" + addr))
	expect := playwright.NewPlaywrightAssertions(180_000)
	preview := p.FrameLocator("#preview")
	built := regexp.MustCompile(`^Built in `)
	step := func(name string, f func(t *testing.T)) {
		t.Run(name, func(t *testing.T) { defer failOnPanic(t); f(t) })
	}

	step("the first example that needs no server is built and shown", func(t *testing.T) {
		web.Do(expect.Locator(p.Locator("#status")).ToHaveText(built))
		web.Do(expect.Locator(preview.Locator("#search")).ToBeVisible())
		if got := text(p, "#examples [aria-current=true]"); got != "shop" {
			t.Errorf("the example shown is %q", got)
		}
		if got := text(p, "#examples"); !strings.Contains(got, "fullstack") || !strings.Contains(got, "ssr") || !strings.Contains(got, "todo") || strings.Contains(got, "playground") {
			t.Errorf("the menu lists %q", got)
		}
	})
	var source string
	step("an edit is built and shown", func(t *testing.T) {
		openExample(p, "todo")
		web.Do(expect.Locator(preview.GetByText("Try clicking here")).ToBeVisible())
		source = value(p, "#source")
		web.Do(p.Fill("#source", strings.Replace(source, `"Try clicking here"`, `"Edited in the browser"`, 1)))
		click(p, "#run")
		web.Do(expect.Locator(preview.GetByText("Edited in the browser")).ToBeVisible())
	})
	step("a file picked in the tree is shown", func(t *testing.T) {
		if got := text(p, "#files"); !strings.Contains(got, "app/") || !strings.Contains(got, "public/") {
			t.Errorf("the tree lists %q", got)
		}
		click(p, `#files button:text-is("main.go")`)
		if got := value(p, "#source"); !strings.Contains(got, "package main") || text(p, "#path") != "main.go" {
			t.Errorf("path: %q, source: %q", text(p, "#path"), got)
		}
		click(p, `#files button:text-is("app.go")`)
	})
	step("a mistake is reported with its position", func(t *testing.T) {
		web.Do(p.Fill("#source", strings.Replace(source, "id := 0", "id := zero", 1)))
		click(p, "#run")
		web.Do(expect.Locator(p.Locator("#status")).ToHaveText("Build failed"))
		if got := text(p, "#log"); !regexp.MustCompile(`^app/app\.go:\d+:\d+: undefined: zero\n?$`).MatchString(got) {
			t.Errorf("log = %q", got)
		}
	})
	step("Tab indents instead of leaving the editor", func(t *testing.T) {
		web.Do(p.Fill("#source", "ab"))
		eval(p, `document.querySelector("#source").setSelectionRange(1, 1)`)
		press(p, "Tab")
		web.Do(p.Keyboard().Type("c"))
		if got := value(p, "#source"); got != "a\tcb" {
			t.Errorf("source = %q", got)
		}
	})
	step("an example with a server is shown without running it", func(t *testing.T) {
		openExample(p, "fullstack")
		web.Do(expect.Locator(p.Locator("#log")).ToContainText("go run ./examples/fullstack"))
		if shown := web.Must(p.Locator("#preview").Count()); shown != 0 || !strings.Contains(value(p, "#source"), "package") {
			t.Errorf("previews: %d, source: %q", shown, value(p, "#source"))
		}
		web.Do(p.Fill("#source", "package edited"))
		if !web.Must(p.IsDisabled("#run")) {
			t.Error("Run is enabled after an edit")
		}
	})
	step("a page without a service worker marks the example as busy, then shows it", func(t *testing.T) {
		alone := web.Must(browser.NewPage(playwright.BrowserNewPageOptions{ServiceWorkers: playwright.ServiceWorkerPolicyBlock}))
		defer alone.Close()
		web.Must(alone.Goto("http://" + addr))
		web.Do(expect.Locator(alone.Locator("#examples [aria-busy=true]")).ToHaveText("shop"))
		web.Do(expect.Locator(alone.Locator("#status")).ToHaveText(built))
		web.Do(expect.Locator(alone.Locator("[aria-busy=true]")).ToHaveCount(0))
		web.Do(expect.Locator(alone.FrameLocator("#preview").Locator("#search")).ToBeVisible())
		if src := web.Must(alone.Locator("#preview").GetAttribute("src")); src != "" {
			t.Errorf("the preview is loaded from %q", src)
		}
	})
	for _, l := range log.Lines() {
		t.Error("page error: ", l)
	}
}
