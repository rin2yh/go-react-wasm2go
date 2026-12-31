package server

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"runtime"
	"strings"
	"sync"

	"github.com/rin2yh/goreact/react"
)

// Slot is where [Handler] puts the HTML in a page. Write it directly inside the element that Hydrate of package browser takes over, with no spaces around it.
const Slot = "<!--goreact-->"

var (
	slots = make(chan struct{}, runtime.GOMAXPROCS(0))
	mu    sync.Mutex
	idle  []*host
)

// RenderToString returns the HTML of the first render of n. Hooks return their first values, and effects do not run. A node may depend on the request, but must render the same in the browser, so pass what both sides need as props.
//
// A panic in a component becomes the error, and react.ErrorBoundary does not catch it. So does a tree nested several thousand levels deep, or a page too large for the memory of the converted React. The next render starts again.
//
// It can be called from any goroutine. Up to GOMAXPROCS renders run side by side, and the rest wait. Do not call it from inside a component.
func RenderToString(n react.Node) (html string, err error) {
	slots <- struct{}{}
	defer func() { <-slots }()
	h := take()
	defer func() {
		if r := recover(); r != nil {
			h.close()
			html, err = "", fmt.Errorf("server: the render stopped: %v", r)
			return
		}
		put(h)
	}()
	h.react.Enter(func() { html, err = h.react.RenderToString(n) })
	return html, err
}

func take() *host {
	mu.Lock()
	n := len(idle)
	if n == 0 {
		mu.Unlock()
		return open()
	}
	h := idle[n-1]
	idle = idle[:n-1]
	mu.Unlock()
	return h
}

func put(h *host) {
	mu.Lock()
	idle = append(idle, h)
	mu.Unlock()
}

// Handler answers with page, with the HTML of the node in place of [Slot]. It panics if the page has no slot. When rendering fails, it logs the error and answers 500.
func Handler(page string, node func(*http.Request) react.Node) http.Handler {
	before, after, ok := strings.Cut(page, Slot)
	if !ok {
		panic("server: the page has no " + Slot)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		html, err := RenderToString(node(r))
		if err != nil {
			log.Printf("server: cannot render %s: %v", r.URL.Path, err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		for _, part := range []string{before, html, after} {
			io.WriteString(w, part)
		}
	})
}
