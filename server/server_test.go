package server

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

var theme = react.CreateContext("light")

func hooks() react.Node {
	n, _ := react.UseState(1)
	next := react.UseMemo(func() int { return n + 1 }, react.Deps{n})
	ref := react.UseRef(3)
	sum, _ := react.UseReducer(func(s, a int) int { return s + a }, 4)
	react.UseEffect(func() func() { panic("an effect ran on the server") }, nil)
	react.UseLayoutEffect(func() func() { panic("an effect ran on the server") }, nil)
	return tag.Output(react.Props{"id": react.UseID()}, n, next, ref.Current, sum, react.UseContext(theme))
}

func ExampleRenderToString() {
	html, err := RenderToString(tag.P(tag.PProps{ClassName: "greeting"}, "Hello"))
	fmt.Println(html, err)
}

func TestRenderToString(t *testing.T) {
	boom := errors.New("boom")
	fail := func() react.Node { panic(boom) }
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
					want := fmt.Sprintf(`<p id="p%d">%d</p>`, i, i)
					if got, err := RenderToString(tag.P(tag.PProps{ID: fmt.Sprint("p", i)}, i)); got != want || err != nil {
						t.Errorf("got %q, %v, want %q", got, err, want)
					}
				}
			})
		}
		wg.Wait()
	})
	t.Run("releases the Go values of earlier renders", func(t *testing.T) {
		row := func(int) react.Node { return react.CreateElement(hooks, react.Props{}) }
		most := 0
		for range 300 {
			rows := make([]react.Node, 50)
			for i := range rows {
				rows[i] = react.CreateElement(row, i).Key(i)
			}
			if _, err := RenderToString(rows); err != nil {
				t.Fatal(err)
			}
			most = max(most, shared.react.Boxes())
		}
		if most > 20000 {
			t.Errorf("%d Go values were held at once", most)
		}
	})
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
		{"hides the cause of a failure", react.CreateElement(func() react.Node { panic("secret") }, react.Props{}), http.StatusInternalServerError, "text/plain; charset=utf-8", "Internal Server Error\n"},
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
