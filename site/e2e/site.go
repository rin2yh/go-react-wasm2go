package e2e

import (
	"time"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/goreact/dev/e2e/web"
)

func watch(p playwright.Page) *web.Log {
	log := &web.Log{}
	p.OnPageError(func(err error) { log.Add(err.Error()) })
	p.OnConsole(func(m playwright.ConsoleMessage) {
		if m.Type() == "error" || m.Type() == "warning" {
			log.Add(m.Text())
		}
	})
	return log
}

func clickCounter(p playwright.Page, limit time.Duration) bool {
	for start := time.Now(); time.Since(start) < limit; time.Sleep(100 * time.Millisecond) {
		switch web.Must(p.InnerText("#counter")) {
		case "count: 0":
			web.Do(p.Click("#counter"))
		case "count: 1":
			return true
		}
	}
	return false
}
