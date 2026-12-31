package e2e

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/goreact/dev/e2e/web"
)

type ime struct {
	compose func(text string)
	commit  func(text string)
	close   func()
}

func newIme(p playwright.Page) ime {
	switch engine := p.Context().Browser().BrowserType().Name(); engine {
	case "chromium":
		return newChromiumIme(p)
	case "firefox":
		return newFirefoxIme()
	default:
		panic("cannot compose text in " + engine)
	}
}

func newChromiumIme(p playwright.Page) ime {
	cdp := web.Must(p.Context().NewCDPSession(p))
	return ime{
		compose: func(text string) {
			end := len([]rune(text))
			web.Must(cdp.Send("Input.imeSetComposition", map[string]any{"text": text, "selectionStart": end, "selectionEnd": end}))
		},
		commit: func(text string) { web.Must(cdp.Send("Input.insertText", map[string]any{"text": text})) },
		close:  func() {},
	}
}

const firefoxIme = `
const w = Services.wm.getMostRecentWindow("navigator:browser"), [text, done] = arguments;
const tip = (w.goreactIme ??= Cc["@mozilla.org/text-input-processor;1"].createInstance(Ci.nsITextInputProcessor));
if (!tip.beginInputTransactionForTests(w)) throw new Error("no input transaction");
if (done) tip.commitCompositionWith(text);
else {
  tip.setPendingCompositionString(text);
  if (text) tip.appendClauseToPendingComposition(text.length, tip.ATTR_RAW_CLAUSE);
  tip.setCaretInPendingComposition(text.length);
  tip.flushPendingComposition();
}`

func newFirefoxIme() ime {
	c := web.Must(net.Dial("tcp", "127.0.0.1:2828"))
	web.Do(c.SetDeadline(time.Now().Add(time.Minute)))
	m := &marionette{conn: c, in: bufio.NewReader(c)}
	m.read()
	m.send("WebDriver:NewSession", map[string]any{})
	m.send("Marionette:SetContext", map[string]any{"value": "chrome"})
	run := func(text string, done bool) {
		m.send("WebDriver:ExecuteScript", map[string]any{"script": firefoxIme, "args": []any{text, done}})
	}
	return ime{
		compose: func(text string) { run(text, false) },
		commit:  func(text string) { run(text, true) },
		close: func() {
			m.send("WebDriver:DeleteSession", map[string]any{})
			c.Close()
		},
	}
}

type marionette struct {
	conn net.Conn
	in   *bufio.Reader
	id   int
}

func (m *marionette) read() []byte {
	var n int
	web.Must(fmt.Fscanf(m.in, "%d:", &n))
	b := make([]byte, n)
	web.Must(io.ReadFull(m.in, b))
	return b
}

func (m *marionette) send(name string, params map[string]any) {
	m.id++
	b := web.Must(json.Marshal([]any{0, m.id, name, params}))
	web.Must(fmt.Fprintf(m.conn, "%d:%s", len(b), b))
	reply := decode(string(m.read())).([]any)
	if reply[2] != nil {
		panic(fmt.Sprintf("%s: %v", name, reply[2]))
	}
}
