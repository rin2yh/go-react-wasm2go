package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

type book struct{ title, author, about string }

var books = []book{
	{"Alice's Adventures in Wonderland", "Lewis Carroll", "A girl follows a white rabbit down a hole."},
	{"Frankenstein", "Mary Shelley", "A student brings a creature to life, and runs away from it."},
	{"Journey to the Center of the Earth", "Jules Verne", "A professor climbs into a volcano to see where it leads."},
	{"Kokoro", "Natsume Sōseki", "A student meets an older man who keeps a secret."},
	{"Pride and Prejudice", "Jane Austen", "Elizabeth Bennet and Mr. Darcy misjudge each other."},
	{"The Time Machine", "H. G. Wells", "An inventor travels to the year 802,701."},
	{"Treasure Island", "Robert Louis Stevenson", "A boy finds a map, and sails with pirates."},
}

var loaded = map[string]*react.Promise[string]{}

func load(b book) *react.Promise[string] {
	p := loaded[b.title]
	if p == nil {
		p = react.NewPromise(func() (string, error) {
			time.Sleep(time.Second)
			return b.about, nil
		})
		loaded[b.title] = p
	}
	return p
}

var (
	subscribe = shared.subscribe
	contents  = shared.contents
)

func useCart(c *react.Ctx) []string {
	return c.UseSyncExternalStore(subscribe, contents, nil)
}

var CartButton = react.Component(func(c *react.Ctx) react.Node {
	titles := useCart(c)
	open, setOpen := c.UseState(false)
	button := c.UseNodeRef()
	var shown react.Node
	if open {
		shown = react.CreatePortal(react.CreateElement(dialog, dialogProps{
			titles,
			func() { setOpen.Set(false); button.Focus() },
		}), "dialogs")
	}
	return react.Fragment(
		tag.Button(
			tag.ButtonProps{
				ID:           "open-cart",
				Ref:          button,
				Type:         "button",
				AriaHaspopup: "dialog",
				OnClick:      func(*react.Event) { setOpen.Set(true) },
			},
			"Cart: ",
			len(titles),
		),
		shown,
	)
})

type dialogProps struct {
	titles []string
	close  func()
}

var dialog = react.Component(func(c *react.Ctx, p dialogProps) react.Node {
	heading := c.UseID()
	button := c.UseNodeRef()
	c.UseEffect(func() func() { button.Focus(); return nil }, react.Deps{})
	var items []react.Node
	for i, title := range p.titles {
		items = append(items, tag.Li(tag.LiProps{Key: i}, title))
	}
	var body react.Node = tag.P("Nothing yet")
	if len(items) > 0 {
		body = tag.Ol(items)
	}
	return tag.Div(
		tag.HTMLAttributes{
			Role:           "dialog",
			AriaLabelledby: heading,
			OnKeyDown: func(e *react.Event) {
				if e.Key() == "Escape" {
					p.close()
				}
			},
		},
		tag.H2(tag.H2Props{ID: heading}, "Cart"),
		body,
		tag.Button(
			tag.ButtonProps{
				Ref:     button,
				Type:    "button",
				OnClick: func(*react.Event) { p.close() },
			},
			"Close",
		),
	)
})

var Shop = react.Component(func(c *react.Ctx) react.Node {
	text, setText := c.UseState("")
	query := c.UseDeferredValue(text)
	selected, setSelected := c.UseState(books[0])
	pending, start := c.UseTransition()
	choose := c.UseCallback(func(b book) { start(func() { setSelected.Set(b) }) }, react.Deps{})
	return react.Fragment(
		tag.Section(
			tag.Label(
				"Search",
				tag.Input(tag.InputProps{
					ID:       "search",
					Value:    text,
					OnChange: func(e *react.Event) { setText.Set(e.Value()) },
				}),
			),
			react.CreateElement(list, listProps{
				query,
				selected.title,
				choose,
			}),
		),
		tag.Section(
			tag.HTMLAttributes{ID: "book", AriaBusy: pending},
			react.Suspense(tag.P("Loading"),
				react.CreateElement(details, selected),
			),
		),
	)
})

type listProps struct {
	query, selected string
	choose          func(book)
}

var list = react.Component(func(c *react.Ctx, p listProps) react.Node {
	query := strings.ToLower(p.query)
	var items []react.Node
	for _, b := range books {
		if !strings.Contains(strings.ToLower(b.title+" "+b.author), query) {
			continue
		}
		items = append(items, tag.Li(
			tag.LiProps{Key: b.title},
			tag.Button(
				tag.ButtonProps{
					Type:        "button",
					AriaPressed: b.title == p.selected,
					OnClick:     func(*react.Event) { p.choose(b) },
				},
				b.title,
			),
		))
	}
	if len(items) == 0 {
		return tag.P(fmt.Sprintf("No book matches %q", p.query))
	}
	return tag.Ul(items)
}, react.Memo())

var details = react.Component(func(c *react.Ctx, b book) react.Node {
	about := c.Use(load(b))
	inCart := 0
	for _, title := range useCart(c) {
		if title == b.title {
			inCart++
		}
	}
	return react.Fragment(
		tag.H2(b.title),
		tag.P(b.author),
		tag.P(about),
		tag.Button(
			tag.ButtonProps{
				ID:      "add",
				Type:    "button",
				OnClick: func(*react.Event) { shared.add(b.title) },
			},
			"Add to cart",
		),
		tag.P(inCart, " in the cart"),
	)
})
