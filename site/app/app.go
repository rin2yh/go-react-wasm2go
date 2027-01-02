package app

import (
	"path"
	"strings"

	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

const (
	Home       = "index"
	Repository = "https://github.com/rin2yh/goreact"
)

type Entry struct{ Slug, Title string }

var Entries = []Entry{
	{Home, "Get started"},
	{"from-react", "Coming from React"},
	{"fullstack", "Writing the server in Go too"},
	{"server-rendering", "Rendering on the server"},
	{"api", "The goreact command"},
	{"performance", "Performance"},
	{"conformance", "Compatibility"},
}

func FindSlug(location string) string {
	slug := strings.TrimSuffix(path.Base(location), ".html")
	for _, e := range Entries {
		if e.Slug == slug {
			return slug
		}
	}
	return Home
}

var counter = react.Component(func(c *react.Ctx) react.Node {
	n, setN := c.UseState(0)
	return tag.Button(
		tag.ButtonProps{
			Type:    "button",
			ID:      "counter",
			OnClick: func(*react.Event) { setN.Set(n + 1) },
		},
		"count: ",
		n,
	)
})

type PageProps struct{ Slug, HTML string }

var Page = react.Component(renderPage)

func renderPage(c *react.Ctx, p PageProps) react.Node {
	var links []react.Node
	for _, e := range Entries {
		link := tag.AProps{Key: e.Slug, Href: e.Slug + ".html"}
		if e.Slug == p.Slug {
			link.AriaCurrent = "page"
		}
		links = append(links, tag.A(link, e.Title))
	}
	var demo react.Node
	if p.Slug == Home {
		demo = tag.Aside(
			tag.AsideProps{ID: "demo"},
			tag.P("This site is written with goreact. The button is the component in the code below, running on this page."),
			react.CreateElement(counter, react.Props{}),
		)
	}
	return react.Fragment(
		tag.Header(
			tag.A(tag.AProps{ID: "brand", Href: Home + ".html"}, "goreact"),
			tag.A(tag.AProps{Href: Repository}, "GitHub"),
		),
		tag.Nav(tag.NavProps{AriaLabel: "Documentation"}, links),
		tag.Main(
			demo,
			tag.Article(tag.ArticleProps{ID: "content", DangerouslySetInnerHTML: react.Props{"__html": p.HTML}}),
		),
	)
}
