package server

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rin2yh/goreact/internal/served"
	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

var theme = react.CreateContext("light")

var hooks = react.Component(func(c *react.Ctx) react.Node {
	n, _ := c.UseState(1)
	next := c.UseMemo(func() int { return n + 1 }, react.Deps{n})
	ref := c.UseRef(3)
	sum, _ := c.UseReducer(func(s, a int) int { return s + a }, 4)
	c.UseEffect(func() func() { panic("an effect ran on the server") }, nil)
	c.UseLayoutEffect(func() func() { panic("an effect ran on the server") }, nil)
	_, start := c.UseTransition()
	if start == nil {
		panic("no function to start a transition")
	}
	stored := c.UseSyncExternalStore(func(func()) func() { panic("a store was subscribed to on the server") }, func() int { panic("the value of the browser was read on the server") }, func() int { return sum })
	return tag.Output(react.Props{"id": c.UseID()}, n, next, ref.Current, c.UseDeferredValue(stored), c.UseContext(theme))
})

var numbered = react.Component(func(c *react.Ctx, i int) react.Node {
	n, _ := c.UseState(i)
	return tag.P(tag.PProps{ID: c.UseID()}, n)
})

func ExampleRenderToString() {
	html, err := RenderToString(tag.P(tag.PProps{ClassName: "greeting"}, "Hello"))
	fmt.Println(html, err)
}

func TestRenderToString(t *testing.T) {
	boom := errors.New("boom")
	fail := react.Component(func(c *react.Ctx) react.Node { panic(boom) })
	tests := []struct {
		name string
		node react.Node
		want string
		err  error
	}{
		{"escapes text and attributes, and leaves handlers out", tag.P(react.Props{"title": `"a"`, "onClick": func() {}}, "1 < 2"), `<p title="&quot;a&quot;">1 &lt; 2</p>`, nil},
		{"keeps characters outside ASCII", tag.P("日本語 é"), "<p>日本語 é</p>", nil},
		{"keeps characters outside the basic plane", tag.P("a😀b"), "<p>a😀b</p>", nil},
		{"a page larger than one chunk of the stream", tag.P(strings.Repeat("日本語", 2000)), "<p>" + strings.Repeat("日本語", 2000) + "</p>", nil},
		{"hooks return their first values and effects do not run", react.CreateElement(hooks, react.Props{}), `<output id="_R_0_">1<!-- -->2<!-- -->3<!-- -->4<!-- -->light</output>`, nil},
		{"each component gets its own id and reads the context above it", react.Fragment(react.CreateElement(hooks, react.Props{}), theme.Provider("dark", react.CreateElement(hooks, react.Props{}))), `<output id="_R_1_">1<!-- -->2<!-- -->3<!-- -->4<!-- -->light</output><output id="_R_2_">1<!-- -->2<!-- -->3<!-- -->4<!-- -->dark</output>`, nil},
		{"the page that the tests of browser take over", react.CreateElement(served.Counter, react.Props{}), served.HTML, nil},
		{"nothing", nil, "", nil},
		{"a list", []react.Node{1, "a"}, "1<!-- -->a", nil},
		{"a panic becomes the error", react.CreateElement(fail, react.Props{}), "", boom},
		{"an error boundary does not catch on the server", react.ErrorBoundary(func(error) react.Node { return "caught" }, react.CreateElement(fail, react.Props{})), "", boom},
		{"renders again after an error", tag.P("ok"), "<p>ok</p>", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RenderToString(tt.node)
			if got != tt.want || !errors.Is(err, tt.err) {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.err)
			}
		})
	}
	t.Run("a promise that a failed render left does not reach the next render", func(t *testing.T) {
		release := make(chan struct{})
		defer close(release)
		never := react.NewPromise(func() (string, error) { <-release; return "", nil })
		read := react.Component(func(c *react.Ctx) react.Node { return c.Use(never) })
		if _, err := RenderToString(react.Fragment(react.Suspense("wait", react.CreateElement(read, react.Props{})), react.CreateElement(fail, react.Props{}))); !errors.Is(err, boom) {
			t.Errorf("got %v, want %v", err, boom)
		}
		for _, h := range idle {
			if h.react.Waits() {
				t.Error("a React that waits for the promise is used again")
			}
		}
	})
	t.Run("a portal does not work on the server", func(t *testing.T) {
		if got, err := RenderToString(react.CreatePortal("x", "dialogs")); got != "" || err == nil || !strings.Contains(err.Error(), "react.dev/errors/257") {
			t.Errorf("got %q, %v", got, err)
		}
	})
	t.Run("waits for the promises inside Suspense", func(t *testing.T) {
		long := strings.Repeat("x", 20000)
		tests := []struct {
			name string
			give func() (string, error)
			want string
			err  error
		}{
			{"a value", func() (string, error) { time.Sleep(20 * time.Millisecond); return "late", nil }, "<!--$--><p>late</p><!--/$-->", nil},
			{"a value longer than a chunk is not sent after its fallback", func() (string, error) { time.Sleep(20 * time.Millisecond); return long, nil }, "<!--$--><p>" + long + "</p><!--/$-->", nil},
			{"an error", func() (string, error) { time.Sleep(20 * time.Millisecond); return "", boom }, "", boom},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				from := react.NewPromise(tt.give)
				var wg sync.WaitGroup
				for range 4 {
					wg.Go(func() {
						got, err := RenderToString(react.Suspense("wait", react.CreateElement(react.Component(func(c *react.Ctx) react.Node { return tag.P(c.Use(from)) }), react.Props{})))
						if got != tt.want || !errors.Is(err, tt.err) {
							t.Errorf("got %.100q, %v, want %.100q, %v", got, err, tt.want, tt.err)
						}
					})
				}
				wg.Wait()
			})
		}
	})
	t.Run("starts again after the converted React stops", func(t *testing.T) {
		var deep react.Node = "x"
		for range 4000 {
			deep = tag.Div(deep)
		}
		if got, err := RenderToString(deep); got != "" || err == nil {
			t.Errorf("got %d bytes, %v", len(got), err)
		}
		if got, err := RenderToString(tag.P("ok")); got != "<p>ok</p>" || err != nil {
			t.Errorf("got %q, %v", got, err)
		}
	})
	t.Run("goroutines get their own results", func(t *testing.T) {
		var wg sync.WaitGroup
		for i := range 8 {
			wg.Go(func() {
				for range 50 {
					want := fmt.Sprintf(`<p id="_R_0_">%d</p>`, i)
					if got, err := RenderToString(react.CreateElement(numbered, i)); got != want || err != nil {
						t.Errorf("got %q, %v, want %q", got, err, want)
					}
				}
			})
		}
		wg.Wait()
	})
	t.Run("releases the Go values of earlier renders", func(t *testing.T) {
		row := react.Component(func(*react.Ctx, int) react.Node { return react.CreateElement(hooks, react.Props{}) })
		most := 0
		for range 300 {
			rows := make([]react.Node, 50)
			for i := range rows {
				rows[i] = react.CreateElement(row, i).Key(i)
			}
			if _, err := RenderToString(rows); err != nil {
				t.Fatal(err)
			}
			most = max(most, idle[len(idle)-1].react.Boxes())
		}
		if most > 20000 {
			t.Errorf("%d Go values were held at once", most)
		}
	})
}

func BenchmarkRenderToString(b *testing.B) {
	list := react.Component(func(*react.Ctx) react.Node {
		rows := make([]react.Node, 100)
		for i := range rows {
			rows[i] = react.CreateElement(numbered, i).Key(i)
		}
		return tag.Ul(rows)
	})
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, err := RenderToString(react.CreateElement(list, react.Props{})); err != nil {
				b.Error(err)
				return
			}
		}
	})
}

func Test_take(t *testing.T) {
	a := take()
	put(a)
	if b := take(); b != a {
		t.Errorf("took %p, want the one put back, %p", b, a)
	}
	put(a)
}

func Test_put(t *testing.T) {
	h := take()
	before := len(idle)
	put(h)
	if len(idle) != before+1 || idle[before] != h {
		t.Errorf("%d idle after putting one back to %d", len(idle), before)
	}
}

func TestHandler(t *testing.T) {
	page := "<body><div id=root>" + Slot + "</div></body>"
	tests := []struct {
		name   string
		node   react.Node
		status int
		kind   string
		body   string
	}{
		{"puts the HTML in the slot", tag.H1("Hello"), http.StatusOK, "text/html; charset=utf-8", "<body><div id=root><h1>Hello</h1></div></body>"},
		{"hides the cause of a failure", react.CreateElement(react.Component(func(c *react.Ctx) react.Node { panic("secret") }), react.Props{}), http.StatusInternalServerError, "text/plain; charset=utf-8", "Internal Server Error\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var path string
			h := Handler(page, func(r *http.Request) react.Node { path = r.URL.Path; return tt.node })
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/a", nil))
			if got := w.Header().Get("Content-Type"); w.Code != tt.status || got != tt.kind || w.Body.String() != tt.body || path != "/a" {
				t.Errorf("got %d %s %q for %s", w.Code, got, w.Body, path)
			}
		})
	}
	t.Run("a page without the slot is refused", func(t *testing.T) {
		defer func() {
			if s := fmt.Sprint(recover()); !strings.Contains(s, Slot) {
				t.Errorf("panicked with %q", s)
			}
		}()
		Handler("<body></body>", func(*http.Request) react.Node { return nil })
	})
}
