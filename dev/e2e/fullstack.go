package e2e

import (
	"errors"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/mxschmitt/playwright-go"

	"github.com/rin2yh/go-react-wasm2go/dev/e2e/web"
)

const messages = "/api/messages"

type gate struct {
	next  http.Handler
	mu    sync.Mutex
	holds map[string]chan heldRequest
}

type heldRequest struct {
	canceled <-chan struct{}
	release  chan http.Handler
}

func newGate(addr string) *gate {
	return &gate{next: httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: addr}), holds: map[string]chan heldRequest{}}
}

func (g *gate) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key := r.Method + " " + r.RequestURI
	g.mu.Lock()
	held, ok := g.holds[key]
	delete(g.holds, key)
	g.mu.Unlock()
	if ok {
		h := heldRequest{r.Context().Done(), make(chan http.Handler, 1)}
		held <- h
		select {
		case <-h.canceled:
			return
		case next := <-h.release:
			next.ServeHTTP(w, r)
			return
		}
	}
	g.next.ServeHTTP(w, r)
}

func (g *gate) hold(key string, act func()) heldRequest {
	held := make(chan heldRequest, 1)
	g.mu.Lock()
	g.holds[key] = held
	g.mu.Unlock()
	act()
	return receive(held, key+" did not arrive")
}

func (h heldRequest) waitCanceled() { receive(h.canceled, "the request was not canceled") }

func hang(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.(http.Flusher).Flush()
	<-r.Context().Done()
}

func fail(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) }

func receive[T any](c <-chan T, problem string) T {
	select {
	case v := <-c:
		return v
	case <-time.After(10 * time.Second):
		panic(errors.New(problem))
	}
}

func post(url, body string) (status int, reply string) {
	res := web.Must(http.Post(url+messages, "application/json", strings.NewReader(body)))
	defer res.Body.Close()
	return res.StatusCode, strings.TrimSpace(string(web.Must(io.ReadAll(res.Body))))
}

func waitText(p playwright.Page, selector, want string) {
	web.Do(playwright.NewPlaywrightAssertions(15_000).Locator(p.Locator(selector)).ToHaveText(want))
}

func writeMessage(p playwright.Page, name, text string) {
	web.Do(p.Fill("#name", name))
	web.Do(p.Fill("#text", text))
	click(p, "#send")
}
