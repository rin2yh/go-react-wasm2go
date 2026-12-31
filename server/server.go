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
	h := take()
	defer func() {
		if r := recover(); r != nil {
			h.close()
			h = nil
			html, err = "", fmt.Errorf("server: the render stopped: %v", r)
		}
		put(h)
	}()
	h.react.Enter(func() { html, err = h.react.RenderToString(n) })
	return html, err
}

func take() *host {
	slots <- struct{}{}
	mu.Lock()
	n := len(idle)
	if n > 0 {
		h := idle[n-1]
		idle = idle[:n-1]
		mu.Unlock()
		return h
	}
	mu.Unlock()
	opened := false
	defer func() {
		if !opened {
			<-slots
		}
	}()
	h := open()
	opened = true
	return h
}

func put(h *host) {
	mu.Lock()
	if h != nil {
		idle = append(idle, h)
	}
	mu.Unlock()
	<-slots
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
