package server

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/rin2yh/goreact/react"
)

const Slot = "<!--goreact-->"

var (
	rendering sync.Mutex
	shared    *host
)

func RenderToString(n react.Node) (html string, err error) {
	rendering.Lock()
	defer rendering.Unlock()
	if shared == nil {
		shared = open()
	}
	defer func() {
		if r := recover(); r != nil {
			shared.close()
			shared = nil
			html, err = "", fmt.Errorf("server: the render stopped: %v", r)
		}
	}()
	shared.react.Enter(func() { html, err = shared.react.RenderToString(n) })
	return html, err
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
