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
		{"最初は空", "GET", "/api/messages", "", http.StatusOK, `[]`},
		{"書き込む", "POST", "/api/messages", `{"name":" Gopher ","text":"こんにちは"}`, http.StatusCreated, `{"id":1,"name":"Gopher","text":"こんにちは"}`},
		{"もう1件", "POST", "/api/messages", `{"name":"Alice","text":"hello"}`, http.StatusCreated, `{"id":2,"name":"Alice","text":"hello"}`},
		{"入力チェック", "POST", "/api/messages", `{"name":"Alice","text":" "}`, http.StatusUnprocessableEntity, `{"text":"本文を入力してください"}`},
		{"壊れたJSON", "POST", "/api/messages", `{`, http.StatusBadRequest, `JSONを読めません`},
		{"大きすぎる", "POST", "/api/messages", `{"name":"` + strings.Repeat("a", maxBody) + `"}`, http.StatusBadRequest, `JSONを読めません`},
		{"名前で探す", "GET", "/api/messages?q=Goph", "", http.StatusOK, `[{"id":1,"name":"Gopher","text":"こんにちは"}]`},
		{"本文で探す", "GET", "/api/messages?q=hello", "", http.StatusOK, `[{"id":2,"name":"Alice","text":"hello"}]`},
	}
	for _, s := range steps {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(s.method, s.target, strings.NewReader(s.body)))
		if got := strings.TrimSpace(w.Body.String()); w.Code != s.status || got != s.want {
			t.Errorf("%s: got %d %s, want %d %s", s.name, w.Code, got, s.status, s.want)
		}
	}
}
