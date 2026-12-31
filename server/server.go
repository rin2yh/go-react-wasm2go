package server

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/rin2yh/goreact/react"
)

// Slot is where [Handler] puts the HTML in a page. Write it directly inside the element that Hydrate of package browser takes over, with no spaces around it.
const Slot = "<!--goreact-->"

var (
	rendering sync.Mutex
	shared    *host
)

// RenderToString returns the HTML of the first render of n. Hooks return their first values, and effects do not run. A node may depend on the request, but must render the same in the browser, so pass what both sides need as props.
//
// A panic in a component becomes the error, and react.ErrorBoundary does not catch it. So does a tree nested several thousand levels deep, or a page too large for the memory of the converted React. The next render starts again.
//
// It can be called from any goroutine, and renders one node at a time. Do not call it from inside a component.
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
	var stream *react.Object
	shared.react.Enter(func() { stream, err = shared.react.Start(n) })
	var out []byte
	for done := false; err == nil && !done; {
		var part []byte
		var ran int
		shared.react.Enter(func() { part, done, ran, err = shared.react.Pump(stream) })
		out = append(out, part...)
		if err == nil && !done && ran == 0 {
			err = errors.New("server: the render waits for something that never comes")
		}
	}
	if err != nil {
		return "", err
	}
	return string(out), nil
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
