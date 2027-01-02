package e2e

import (
	"time"

	"github.com/mxschmitt/playwright-go"
)

func clickCounter(p playwright.Page, limit time.Duration) bool {
	for start := time.Now(); time.Since(start) < limit; time.Sleep(100 * time.Millisecond) {
		switch text(p, "#counter") {
		case "count: 0":
			click(p, "#counter")
		case "count: 1":
			return true
		}
	}
	return false
}
