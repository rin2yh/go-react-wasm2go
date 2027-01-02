package page

import (
	"bytes"
	"fmt"
	"html"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

type Site struct {
	Files      fs.FS
	Sources    map[string]string
	Repository string
}

type Page struct {
	Slug   string
	Title  string
	HTML   string
	Assets []string
}

var (
	markdown  = goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithParserOptions(parser.WithAutoHeadingID()), goldmark.WithRendererOptions(gmhtml.WithUnsafe()))
	reference = regexp.MustCompile(`\b(href|src)="([^"]*)"`)
	heading   = regexp.MustCompile(`(?s)<h1[^>]*>(.*?)</h1>`)
	element   = regexp.MustCompile(`<[^>]*>`)
	unquoted  = regexp.MustCompile(`<[a-zA-Z][^>]*\b(href|src)=[^"][^>]*>`)
)

type anchor struct{ from, slug, id string }

func (s Site) Convert() (map[string]Page, error) {
	pages := map[string]Page{}
	var anchors []anchor
	for slug := range s.Sources {
		p, found, err := s.convertPage(slug)
		if err != nil {
			return nil, err
		}
		pages[slug] = p
		anchors = append(anchors, found...)
	}
	for _, a := range anchors {
		if !strings.Contains(pages[a.slug].HTML, ` id="`+html.EscapeString(a.id)+`"`) {
			return nil, fmt.Errorf("%s: no heading #%s in %s", a.from, a.id, s.Sources[a.slug])
		}
	}
	return pages, nil
}

func (s Site) convertPage(slug string) (Page, []anchor, error) {
	source := s.Sources[slug]
	text, err := fs.ReadFile(s.Files, source)
	if err != nil {
		return Page{}, nil, err
	}
	var out bytes.Buffer
	if err := markdown.Convert(text, &out); err != nil {
		return Page{}, nil, fmt.Errorf("%s: %w", source, err)
	}
	p, rendered := Page{Slug: slug}, out.String()
	title := heading.FindStringSubmatch(rendered)
	if title == nil {
		return Page{}, nil, fmt.Errorf("%s: no heading of level 1", source)
	}
	p.Title = html.UnescapeString(element.ReplaceAllString(title[1], ""))
	if found := unquoted.FindString(rendered); found != "" {
		return Page{}, nil, fmt.Errorf("%s: write href and src in double quotes: %s", source, found)
	}
	var anchors []anchor
	p.HTML = reference.ReplaceAllStringFunc(rendered, func(found string) string {
		parts := reference.FindStringSubmatch(found)
		l, failed := s.resolve(slug, html.UnescapeString(parts[2]), parts[1] == "src")
		if failed != nil {
			err = failed
			return found
		}
		if l.anchor != "" {
			anchors = append(anchors, anchor{source, l.slug, l.anchor})
		}
		if l.asset {
			p.Assets = append(p.Assets, l.target)
		}
		return parts[1] + `="` + html.EscapeString(l.target) + `"`
	})
	return p, anchors, err
}

type link struct {
	target, slug, anchor string
	asset                bool
}

func (s Site) resolve(from, ref string, embedded bool) (link, error) {
	source := s.Sources[from]
	u, err := url.Parse(ref)
	if err != nil {
		return link{}, fmt.Errorf("%s: %q: %w", source, ref, err)
	}
	if u.Scheme != "" || u.Host != "" {
		return link{target: ref}, nil
	}
	if u.Path == "" {
		return link{target: ref, slug: from, anchor: u.Fragment}, nil
	}
	file := path.Join(path.Dir(source), u.Path)
	info, err := fs.Stat(s.Files, file)
	if err != nil {
		return link{}, fmt.Errorf("%s: %q: %w", source, ref, err)
	}
	if embedded {
		return link{target: file, asset: true}, nil
	}
	for slug, other := range s.Sources {
		if other == file {
			u.Path = slug + ".html"
			return link{target: u.String(), slug: slug, anchor: u.Fragment}, nil
		}
	}
	kind := "blob"
	if info.IsDir() {
		kind = "tree"
	}
	u.Path = path.Join("/", kind, "main", file)
	return link{target: s.Repository + u.String()}, nil
}
