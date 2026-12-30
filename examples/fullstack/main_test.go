package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func Test_handler(t *testing.T) {
	root := t.TempDir()
	dist := filepath.Join(root, "dist")
	if err := os.Mkdir(dist, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{filepath.Join(root, "secret.txt"), filepath.Join(dist, "index.html"), filepath.Join(dist, "app.js")} {
		if err := os.WriteFile(file, []byte("content"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h := handler(dist)
	tests := []struct {
		name, path string
		status     int
		tagged     bool
	}{
		{"top page", "/", http.StatusOK, true},
		{"file", "/app.js", http.StatusOK, true},
		{"missing file", "/missing.js", http.StatusNotFound, false},
		{"outside the directory", "/../secret.txt", http.StatusNotFound, false},
		{"outside the directory with a backslash", `/..\secret.txt`, http.StatusNotFound, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.URL.Path = tt.path
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code == http.StatusMovedPermanently || w.Code == http.StatusTemporaryRedirect {
				r.URL.Path = w.Header().Get("Location")
				w = httptest.NewRecorder()
				h.ServeHTTP(w, r)
			}
			if tagged := w.Header().Get("ETag") != ""; w.Code != tt.status || tagged != tt.tagged {
				t.Errorf("got %d, tagged %t, want %d, tagged %t", w.Code, tagged, tt.status, tt.tagged)
			}
		})
	}
}
