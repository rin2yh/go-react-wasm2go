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

	step("入力チェックは画面とサーバーで同じ", func(t *testing.T) {
		waitText(p, "#status", "0件")
		click(p, "#nav-write")
		sent := 0
		p.OnRequest(func(playwright.Request) { sent++ })
		writeMessage(p, strings.Repeat("あ", 21), " ")
		waitText(p, "#text-problem", "本文を入力してください")
		if sent != 0 {
			t.Errorf("画面のチェックで止まらず、%d回送った", sent)
		}
		status, reply := post(url, `{"name":"`+strings.Repeat("あ", 21)+`","text":" "}`)
		if want := `{"name":"` + text(p, "#name-problem") + `","text":"` + text(p, "#text-problem") + `"}`; status != http.StatusUnprocessableEntity || reply != want {
			t.Errorf("got %d %s, want %s", status, reply, want)
		}
	})
	step("書き込んで読む", func(t *testing.T) {
		writeMessage(p, "Gopher", "こんにちは")
		waitText(p, "#sent", "Gopherさんの伝言を書き込みました")
		if name, body := value(p, "#name"), value(p, "#text"); name != "Gopher" || body != "" {
			t.Errorf("書き込んだあとの入力欄: %q %q", name, body)
		}
		click(p, "#nav-list")
		waitText(p, "#messages", "Gopher こんにちは")
	})
	search := func(q string) func() { return func() { web.Do(p.Fill("#q", q)) } }
	step("探す言葉を変えると、前の通信を中断する", func(t *testing.T) {
		held := g.hold("GET "+messages+"?q=Go", search("Go"))
		waitText(p, "#status", "読み込んでいます")
		search("Alice")()
		held.waitCanceled()
		waitText(p, "#status", "0件")
	})
	step("返事の途中で止まっても、読み込みを中断する", func(t *testing.T) {
		held := g.hold("GET "+messages+"?q=Go", search("Go"))
		web.Must(p.ExpectResponse("**"+messages+"?q=Go", func() error { held.release <- http.HandlerFunc(hang); return nil }))
		search("Alice")()
		held.waitCanceled()
		waitText(p, "#status", "0件")
	})
	step("画面から外れると、読み込みを中断する", func(t *testing.T) {
		held := g.hold("GET "+messages+"?q=Bob", search("Bob"))
		click(p, "#nav-write")
		held.waitCanceled()
	})
	step("画面から外れても、書き込みは最後まで送る", func(t *testing.T) {
		held := g.hold("POST "+messages, func() { writeMessage(p, "Bob", "あとから届く") })
		if !web.Must(p.IsDisabled("#send")) {
			t.Error("送っている間も、もう一度送れる")
		}
		click(p, "#nav-list")
		waitText(p, "#status", "1件")
		web.Must(p.ExpectResponse("**"+messages, func() error { held.release <- g.next; return nil }))
		search("Bob")()
		waitText(p, "#messages", "Bob あとから届く")
	})
	step("書き込みの時間切れでは、書き込めた可能性を伝える", func(t *testing.T) {
		click(p, "#nav-write")
		g.hold("POST "+messages, func() { writeMessage(p, "Carol", "返事が遅い") })
		waitText(p, "#send-error", "書き込めた可能性があります。一覧で確かめてください")
		if body := value(p, "#text"); body != "返事が遅い" {
			t.Errorf("本文が残っていない: %q", body)
		}
		click(p, "#nav-list")
	})
	step("サーバーの失敗を画面に出し、次は読み込める", func(t *testing.T) {
		held := g.hold("GET "+messages+"?q=x", search("x"))
		held.release <- http.HandlerFunc(fail)
		waitText(p, "#load-error", "サーバーとの通信に失敗しました: サーバーの返事が 500 Internal Server Error でした")
		search("")()
		waitText(p, "#status", "2件")
		if n := web.Must(p.Locator("#load-error").Count()); n != 0 {
			t.Error("エラーが残っている")
		}
	})
	for _, l := range log.Lines() {
		t.Error("ページのエラー: ", l)
	}
}
