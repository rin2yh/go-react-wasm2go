package server

import (
	"errors"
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
// It waits for the promises that components read with [react.Ctx.Use], and the HTML has their values and no fallbacks. A render keeps its place while it waits, so give the work in a promise a timeout.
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
		if h.react.Waits() {
			h.close()
			return
		}
		put(h)
	}()
	var stream *react.Object
	h.react.Enter(func() { stream, err = h.react.Start(n) })
	var out []byte
	for done := false; err == nil && !done; {
		var part []byte
		var ran int
		h.react.Enter(func() { part, done, ran, err = h.react.Pump(stream) })
		out = append(out, part...)
		if err == nil && !done && ran == 0 {
			if !h.react.Waits() {
				return "", errors.New("server: the render waits for something that never comes")
			}
			<-h.react.Wake()
			h.react.Enter(func() { err = h.react.Apply() })
		}
	}
	if err != nil {
		return "", err
	}
	return string(out), nil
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
