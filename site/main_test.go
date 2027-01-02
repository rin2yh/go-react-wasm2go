package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rin2yh/goreact/site/page"
)

func Test_sources(t *testing.T) {
	found := sources()
	var listed, written []string
	for _, source := range found {
		if _, err := os.Stat(filepath.Join("..", filepath.FromSlash(source))); err != nil {
			t.Error(err)
		}
		if strings.HasPrefix(source, "site/content/") {
			listed = append(listed, filepath.Base(source))
		}
	}
	entries, err := os.ReadDir("content")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		written = append(written, e.Name())
	}
	slices.Sort(listed)
	if found["index"] != "README.md" || !slices.Equal(listed, written) {
		t.Errorf("sources() = %v, and content has %v", found, written)
	}
}

func Test_render(t *testing.T) {
	const layout = "<title>goreact</title><div id=\"root\"><!--goreact--></div>"
	tests := []struct {
		name, layout string
		page         page.Page
		start, end   string
		problem      string
	}{
		{"the first page keeps the name of the site", layout, page.Page{Slug: "index", Title: "goreact", HTML: "<h1>goreact</h1>"}, "<title>goreact</title><div id=\"root\"><header>", "<article data-slug=\"index\" id=\"content\"><h1>goreact</h1></article></main></div>", ""},
		{"other pages put their title first", layout, page.Page{Slug: "api", Title: "A <b> & C", HTML: "<h1>A</h1>"}, "<title>A &lt;b&gt; &amp; C - goreact</title><div id=\"root\"><header>", "<article data-slug=\"api\" id=\"content\"><h1>A</h1></article></main></div>", ""},
		{"a layout without the place to render into", "<title>goreact</title>", page.Page{Slug: "api"}, "", "", "the page has no <title>goreact</title> or no <!--goreact-->"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := render(tt.layout, tt.page)
			if problem := ""; err != nil {
				problem = err.Error()
				if problem != tt.problem {
					t.Fatalf("problem = %q, want %q", problem, tt.problem)
				}
				return
			}
			if !strings.HasPrefix(got, tt.start) || !strings.HasSuffix(got, tt.end) || tt.problem != "" {
				t.Errorf("render() = %s, want %s ... %s", got, tt.start, tt.end)
			}
		})
	}
}
