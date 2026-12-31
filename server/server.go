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

const Slot = "<!--goreact-->"

var (
	slots = make(chan struct{}, runtime.GOMAXPROCS(0))
	mu    sync.Mutex
	idle  []*host
)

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
