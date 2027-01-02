package app

import (
	"strings"
	"testing"

	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/server"
)

func Test_renderPage(t *testing.T) {
	tests := []struct {
		name, slug string
		demo       bool
	}{
		{"the first page shows the counter", Home, true},
		{"other pages show only their content", "api", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := server.RenderToString(react.CreateElement(Page, PageProps{Slug: tt.slug, HTML: "<h1>Title</h1>"}))
			if err != nil {
				t.Fatal(err)
			}
			current := `<a aria-current="page" href="` + tt.slug + `.html">`
			if !strings.Contains(got, `<article data-slug="`+tt.slug+`" id="content"><h1>Title</h1></article>`) || strings.Count(got, "aria-current") != 1 || !strings.Contains(got, current) || strings.Contains(got, `id="counter"`) != tt.demo {
				t.Errorf("the page %q rendered %s", tt.slug, got)
			}
		})
	}
}
