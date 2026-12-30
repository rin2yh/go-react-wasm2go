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

func TestE2EFullstack(t *testing.T) {
	defer failOnPanic(t)
	repo, tool := project{web.Must(web.Root())}, filepath.Join(t.TempDir(), "fullstack")
	repo.run("go", "build", "-o", tool, "./examples/fullstack")
	addr, stop := repo.serve(5*time.Minute, tool)
	defer stop()
	g := newGate(addr)
	url := fmt.Sprintf("http://127.0.0.1:%d", web.Must(web.Serve(g)))

	browser := web.Must(web.Launch())
	defer browser.Close()
	p := web.Must(browser.NewPage())
	p.SetDefaultTimeout(10_000)
	log := watch(p, func(m playwright.ConsoleMessage) bool {
		return strings.Contains(m.Text(), "panic") || strings.Contains(m.Text(), "Warning")
	})
	web.Must(p.Goto(url))
	web.Must(p.WaitForSelector("#nav-list", playwright.PageWaitForSelectorOptions{Timeout: playwright.Float(60_000)}))
	step := func(name string, f func(t *testing.T)) {
		t.Run(name, func(t *testing.T) { defer failOnPanic(t); f(t) })
	}

	step("validation is the same in the UI and on the server", func(t *testing.T) {
		waitText(p, "#status", "Messages: 0")
		click(p, "#nav-write")
		sent := 0
		p.OnRequest(func(playwright.Request) { sent++ })
		writeMessage(p, strings.Repeat("あ", 21), " ")
		waitText(p, "#text-problem", "Message is required")
		if sent != 0 {
			t.Errorf("the check in the UI did not stop it, sent %d times", sent)
		}
		status, reply := post(url, `{"name":"`+strings.Repeat("あ", 21)+`","text":" "}`)
		if want := `{"name":"` + text(p, "#name-problem") + `","text":"` + text(p, "#text-problem") + `"}`; status != http.StatusUnprocessableEntity || reply != want {
			t.Errorf("got %d %s, want %s", status, reply, want)
		}
	})
	step("write and read", func(t *testing.T) {
		writeMessage(p, "Gopher", "good morning")
		waitText(p, "#sent", "Posted the message from Gopher")
		if name, body := value(p, "#name"), value(p, "#text"); name != "Gopher" || body != "" {
			t.Errorf("inputs after posting: %q %q", name, body)
		}
		click(p, "#nav-list")
		waitText(p, "#messages", "Gopher good morning")
	})
	search := func(q string) func() { return func() { web.Do(p.Fill("#q", q)) } }
	step("changing the search cancels the previous request", func(t *testing.T) {
		held := g.hold("GET "+messages+"?q=Go", search("Go"))
		waitText(p, "#status", "Loading")
		search("Alice")()
		held.waitCanceled()
		waitText(p, "#status", "Messages: 0")
	})
	step("a read is canceled even when the response stalls halfway", func(t *testing.T) {
		held := g.hold("GET "+messages+"?q=Go", search("Go"))
		web.Must(p.ExpectResponse("**"+messages+"?q=Go", func() error { held.release <- http.HandlerFunc(hang); return nil }))
		search("Alice")()
		held.waitCanceled()
		waitText(p, "#status", "Messages: 0")
	})
	step("leaving the screen cancels a read", func(t *testing.T) {
		held := g.hold("GET "+messages+"?q=Bob", search("Bob"))
		click(p, "#nav-write")
		held.waitCanceled()
	})
	step("a write runs to completion after leaving the screen", func(t *testing.T) {
		held := g.hold("POST "+messages, func() { writeMessage(p, "Bob", "arrives later") })
		if !web.Must(p.IsDisabled("#send")) {
			t.Error("can send again while sending")
		}
		click(p, "#nav-list")
		waitText(p, "#status", "Messages: 1")
		web.Must(p.ExpectResponse("**"+messages, func() error { held.release <- g.next; return nil }))
		search("Bob")()
		waitText(p, "#messages", "Bob arrives later")
	})
	step("a write that times out says it may have been posted", func(t *testing.T) {
		click(p, "#nav-write")
		g.hold("POST "+messages, func() { writeMessage(p, "Carol", "slow response") })
		waitText(p, "#send-error", "The message may have been posted. Check the list")
		if body := value(p, "#text"); body != "slow response" {
			t.Errorf("the text is gone: %q", body)
		}
		click(p, "#nav-list")
	})
	step("shows a server failure, and the next read works", func(t *testing.T) {
		held := g.hold("GET "+messages+"?q=x", search("x"))
		held.release <- http.HandlerFunc(fail)
		waitText(p, "#load-error", "Could not reach the server: the server responded 500 Internal Server Error")
		search("")()
		waitText(p, "#status", "Messages: 2")
		if n := web.Must(p.Locator("#load-error").Count()); n != 0 {
			t.Error("the error is still shown")
		}
	})
	for _, l := range log.Lines() {
		t.Error("page error: ", l)
	}
}
