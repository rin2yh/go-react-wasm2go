package page

import (
	"slices"
	"testing"
	"testing/fstest"
)

func TestSite_Convert(t *testing.T) {
	sources := map[string]string{"index": "README.md", "guide": "site/content/guide.md"}
	tests := []struct {
		name, readme, guide string
		title, html         string
		assets              []string
		problem             string
	}{
		{"links between pages", "# Home\n\n[guide](site/content/guide.md#part-two)\n", "# The `guide`\n\n[home](../../README.md)\n\n## Part two\n", "Home", "<h1 id=\"home\">Home</h1>\n<p><a href=\"guide.html#part-two\">guide</a></p>\n", nil, ""},
		{"links to other files go to the repository", "# Home\n\n[code](main.go#L3), [examples](examples) and [React](https://react.dev/learn?a=1&b=2)\n", "# Guide\n", "Home", "<h1 id=\"home\">Home</h1>\n<p><a href=\"https://example.com/repo/blob/main/main.go#L3\">code</a>, <a href=\"https://example.com/repo/tree/main/examples\">examples</a> and <a href=\"https://react.dev/learn?a=1&amp;b=2\">React</a></p>\n", nil, ""},
		{"images are served with the site", "# Home\n\n<img src=\"docs/a.png\" width=\"450\">\n\n![b](docs/a.png)\n", "# Guide\n", "Home", "<h1 id=\"home\">Home</h1>\n<img src=\"docs/a.png\" width=\"450\">\n<p><img src=\"docs/a.png\" alt=\"b\"></p>\n", []string{"docs/a.png", "docs/a.png"}, ""},
		{"code is left as written", "# Home\n\n```html\n<a href=\"gone.md\">\n```\n\n[here](#home)\n", "# Guide\n", "Home", "<h1 id=\"home\">Home</h1>\n<pre><code class=\"language-html\">&lt;a href=&quot;gone.md&quot;&gt;\n</code></pre>\n<p><a href=\"#home\">here</a></p>\n", nil, ""},
		{"a link to a missing file", "# Home\n\n[gone](docs/gone.md)\n", "# Guide\n", "", "", nil, "README.md: \"docs/gone.md\": open docs/gone.md: file does not exist"},
		{"a link to a missing heading", "# Home\n", "# Guide\n\n[home](../../README.md#install)\n", "", "", nil, "site/content/guide.md: no heading #install in README.md"},
		{"a link to a missing heading of the same page", "# Home\n\n[here](#install)\n", "# Guide\n", "", "", nil, "README.md: no heading #install in README.md"},
		{"a reference without double quotes", "# Home\n\n<img src='docs/a.png'>\n\n`<a href=x>`\n", "# Guide\n", "", "", nil, "README.md: write href and src in double quotes: <img src='docs/a.png'>"},
		{"a page without a title", "Home\n", "# Guide\n", "", "", nil, "README.md: no heading of level 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := fstest.MapFS{"README.md": {Data: []byte(tt.readme)}, "site/content/guide.md": {Data: []byte(tt.guide)}, "main.go": {}, "examples/todo/main.go": {}, "docs/a.png": {}}
			pages, err := Site{Files: files, Sources: sources, Repository: "https://example.com/repo"}.Convert()
			if problem := ""; err != nil {
				problem = err.Error()
				if problem != tt.problem {
					t.Fatalf("problem = %q, want %q", problem, tt.problem)
				}
				return
			}
			got := pages["index"]
			if got.Slug != "index" || got.Title != tt.title || got.HTML != tt.html || !slices.Equal(got.Assets, tt.assets) || tt.problem != "" || pages["guide"].Slug != "guide" {
				t.Errorf("Convert() = %+v, want title %q, HTML %q, assets %q, problem %q", got, tt.title, tt.html, tt.assets, tt.problem)
			}
		})
	}
}
