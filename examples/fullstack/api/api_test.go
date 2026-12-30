package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	h := New()
	steps := []struct {
		name, method, target, body string
		status                     int
		want                       string
	}{
		{"empty at first", "GET", "/api/messages", "", http.StatusOK, `[]`},
		{"post", "POST", "/api/messages", `{"name":" Gopher ","text":"good morning"}`, http.StatusCreated, `{"id":1,"name":"Gopher","text":"good morning"}`},
		{"one more", "POST", "/api/messages", `{"name":"Alice","text":"hello"}`, http.StatusCreated, `{"id":2,"name":"Alice","text":"hello"}`},
		{"validation", "POST", "/api/messages", `{"name":"Alice","text":" "}`, http.StatusUnprocessableEntity, `{"text":"Message is required"}`},
		{"broken JSON", "POST", "/api/messages", `{`, http.StatusBadRequest, `invalid JSON`},
		{"too large", "POST", "/api/messages", `{"name":"` + strings.Repeat("a", maxBody) + `"}`, http.StatusBadRequest, `invalid JSON`},
		{"search by name", "GET", "/api/messages?q=Goph", "", http.StatusOK, `[{"id":1,"name":"Gopher","text":"good morning"}]`},
		{"search by text", "GET", "/api/messages?q=hello", "", http.StatusOK, `[{"id":2,"name":"Alice","text":"hello"}]`},
	}
	for _, s := range steps {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(s.method, s.target, strings.NewReader(s.body)))
		if got := strings.TrimSpace(w.Body.String()); w.Code != s.status || got != s.want {
			t.Errorf("%s: got %d %s, want %d %s", s.name, w.Code, got, s.status, s.want)
		}
	}
}
