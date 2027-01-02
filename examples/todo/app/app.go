package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

type Node = react.Node

type Todo struct {
	ID   int
	Text string
	Done bool
}

type (
	add    struct{ text string }
	toggle struct{ id int }
	remove struct{ id int }
)

func reducer(todos []Todo, action any) []Todo {
	next := make([]Todo, 0, len(todos)+1)
	switch a := action.(type) {
	case add:
		id := 0
		for _, t := range todos {
			id = max(id, t.ID)
		}
		return append(append(next, todos...), Todo{ID: id + 1, Text: a.text})
	case toggle:
		for _, t := range todos {
			if t.ID == a.id {
				t.Done = !t.Done
			}
			next = append(next, t)
		}
	case remove:
		for _, t := range todos {
			if t.ID != a.id {
				next = append(next, t)
			}
		}
	}
	return next
}

type store struct {
	todos    []Todo
	dispatch func(any)
}

var todosContext = react.CreateContext(store{})

var filters = []struct{ key, label string }{{"all", "All"}, {"open", "Open"}, {"done", "Done"}}

var todoPage = react.Component(func(c *react.Ctx) Node {
	s := c.UseContext(todosContext)
	text, setText := c.UseState("")
	filter, setFilter := c.UseState("all")
	input := c.UseNodeRef()
	shown := c.UseMemo(func() (r []Todo) {
		for _, t := range s.todos {
			if filter == "all" || t.Done == (filter == "done") {
				r = append(r, t)
			}
		}
		return r
	}, react.Deps{s.todos, filter})

	submit := func(e *react.Event) {
		e.PreventDefault()
		if t := strings.TrimSpace(text); t != "" {
			s.dispatch(add{t})
			setText.Set("")
			input.Focus()
		}
	}
	var buttons, items []Node
	for _, f := range filters {
		buttons = append(buttons, tag.Button(
			tag.ButtonProps{
				Key:         f.key,
				Type:        "button",
				ID:          "filter-" + f.key,
				AriaPressed: filter == f.key,
				OnClick:     func(*react.Event) { setFilter.Set(f.key) },
			},
			f.label,
		))
	}
	for _, t := range shown {
		var class string
		if t.Done {
			class = "done"
		}
		items = append(items, tag.Li(
			tag.LiProps{Key: t.ID},
			tag.Label(
				tag.LabelProps{ClassName: class},
				tag.Input(tag.InputProps{
					Type:     "checkbox",
					Checked:  t.Done,
					OnChange: func(*react.Event) { s.dispatch(toggle{t.ID}) },
				}),
				t.Text,
			),
			tag.Button(
				tag.ButtonProps{
					Type:      "button",
					AriaLabel: "Delete " + t.Text,
					OnClick:   func(*react.Event) { s.dispatch(remove{t.ID}) },
				},
				"Delete",
			),
		))
	}
	left := 0
	for _, t := range s.todos {
		if !t.Done {
			left++
		}
	}
	return tag.Section(
		tag.Form(
			tag.FormProps{OnSubmit: submit},
			tag.Input(tag.InputProps{
				ID:          "todo-text",
				Ref:         input,
				AriaLabel:   "New TODO",
				Placeholder: "What needs to be done?",
				Value:       text,
				OnChange:    func(e *react.Event) { setText.Set(e.Value()) },
			}),
			tag.Button(tag.ButtonProps{ID: "todo-add", Disabled: strings.TrimSpace(text) == ""}, "Add"),
		),
		tag.Div(tag.DivProps{ClassName: "filters"}, buttons),
		tag.Ul(items),
		tag.P(tag.PProps{ClassName: "note"}, left, " left"),
	)
})

var counterPage = react.Component(func(c *react.Ctx) Node {
	n, setN := c.UseState(0)
	by := func(d int) func(*react.Event) {
		return func(*react.Event) { setN.Update(func(v int) int { return v + d }) }
	}
	return tag.Section(
		tag.SectionProps{ClassName: "big"},
		tag.Output(tag.OutputProps{ID: "count"}, n),
		tag.Div(
			tag.Button(
				tag.ButtonProps{
					Type:    "button",
					ID:      "dec",
					OnClick: by(-1),
				},
				"−1",
			),
			tag.Button(
				tag.ButtonProps{
					Type:    "button",
					ID:      "inc",
					OnClick: by(1),
				},
				"+1",
			),
		),
	)
})

var timerPage = react.Component(func(c *react.Ctx) Node {
	sec, setSec := c.UseState(0)
	on, setOn := c.UseState(true)
	c.UseEffect(func() func() {
		if !on {
			return nil
		}
		t := time.NewTicker(time.Second)
		done := make(chan struct{})
		go func() {
			for {
				select {
				case <-t.C:
					setSec.Update(func(s int) int { return s + 1 })
				case <-done:
					return
				}
			}
		}()
		return func() { t.Stop(); close(done) }
	}, react.Deps{on})
	label := "Resume"
	if on {
		label = "Stop"
	}
	return tag.Section(
		tag.SectionProps{ClassName: "big"},
		tag.Output(tag.OutputProps{ID: "sec"}, fmt.Sprintf("%d s", sec)),
		tag.Div(
			tag.Button(
				tag.ButtonProps{
					Type:    "button",
					ID:      "timer",
					OnClick: func(*react.Event) { setOn.Set(!on) },
				},
				label,
			),
		),
	)
})

var pages = []struct {
	key, label string
	page       func(*react.Ctx) Node
}{{"todo", "TODO", todoPage}, {"counter", "Counter", counterPage}, {"timer", "Timer", timerPage}}

var App = react.Component(func(c *react.Ctx) Node {
	page, setPage := c.UseState(0)
	todos, dispatch := c.UseReducer(reducer, []Todo{
		{1, "Convert React to C", true},
		{2, "Turn it into Go with wasm2go", true},
		{3, "Try clicking here", false},
	})
	var nav []Node
	for i, p := range pages {
		var current any
		if i == page {
			current = "page"
		}
		nav = append(nav, tag.Button(
			tag.ButtonProps{
				Key:         p.key,
				Type:        "button",
				ID:          "nav-" + p.key,
				AriaCurrent: current,
				OnClick:     func(*react.Event) { setPage.Set(i) },
			},
			p.label,
		))
	}
	return todosContext.Provider(store{todos, dispatch},
		tag.Nav(nav),
		react.CreateElement(pages[page].page, react.Props{}),
		tag.P(tag.PProps{ClassName: "note"}, "React ", c.Version()),
	)
})
