package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/rin2yh/go-react-wasm2go/react"
)

type (
	Node  = react.Node
	Props = react.Props
)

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

func todoPage() Node {
	s := react.UseContext(todosContext)
	text, setText := react.UseState("")
	filter, setFilter := react.UseState("all")
	input := react.UseNodeRef()
	shown := react.UseMemo(func() (r []Todo) {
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
		buttons = append(buttons, react.CreateElement("button", Props{"key": f.key, "type": "button", "id": "filter-" + f.key, "aria-pressed": filter == f.key, "onClick": func() { setFilter.Set(f.key) }}, f.label))
	}
	for _, t := range shown {
		var class any
		if t.Done {
			class = "done"
		}
		items = append(items, react.CreateElement("li", Props{"key": t.ID},
			react.CreateElement("label", Props{"className": class},
				react.CreateElement("input", Props{"type": "checkbox", "checked": t.Done, "onChange": func() { s.dispatch(toggle{t.ID}) }}),
				t.Text),
			react.CreateElement("button", Props{"type": "button", "aria-label": "Delete " + t.Text, "onClick": func() { s.dispatch(remove{t.ID}) }}, "Delete")))
	}
	left := 0
	for _, t := range s.todos {
		if !t.Done {
			left++
		}
	}
	return react.CreateElement("section", Props{},
		react.CreateElement("form", Props{"onSubmit": submit},
			react.CreateElement("input", Props{"id": "todo-text", "ref": input, "aria-label": "New TODO", "placeholder": "What needs to be done?", "value": text, "onChange": func(e *react.Event) { setText.Set(e.Value()) }}),
			react.CreateElement("button", Props{"id": "todo-add", "disabled": strings.TrimSpace(text) == ""}, "Add")),
		react.CreateElement("div", Props{"className": "filters"}, buttons),
		react.CreateElement("ul", Props{}, items),
		react.CreateElement("p", Props{"className": "note"}, left, " left"))
}

func counterPage() Node {
	n, setN := react.UseState(0)
	by := func(d int) func() { return func() { setN.Update(func(v int) int { return v + d }) } }
	return react.CreateElement("section", Props{"className": "big"},
		react.CreateElement("output", Props{"id": "count"}, n),
		react.CreateElement("div", Props{},
			react.CreateElement("button", Props{"type": "button", "id": "dec", "onClick": by(-1)}, "−1"),
			react.CreateElement("button", Props{"type": "button", "id": "inc", "onClick": by(1)}, "+1")))
}

func timerPage() Node {
	sec, setSec := react.UseState(0)
	on, setOn := react.UseState(true)
	react.UseEffect(func() func() {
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
	return react.CreateElement("section", Props{"className": "big"},
		react.CreateElement("output", Props{"id": "sec"}, fmt.Sprintf("%d s", sec)),
		react.CreateElement("div", Props{}, react.CreateElement("button", Props{"type": "button", "id": "timer", "onClick": func() { setOn.Set(!on) }}, label)))
}

var pages = []struct {
	key, label string
	page       func() Node
}{{"todo", "TODO", todoPage}, {"counter", "Counter", counterPage}, {"timer", "Timer", timerPage}}

func App() Node {
	page, setPage := react.UseState(0)
	todos, dispatch := react.UseReducer(reducer, []Todo{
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
		nav = append(nav, react.CreateElement("button", Props{"key": p.key, "type": "button", "id": "nav-" + p.key, "aria-current": current, "onClick": func() { setPage.Set(i) }}, p.label))
	}
	return todosContext.Provider(store{todos, dispatch},
		react.CreateElement("nav", Props{}, nav),
		react.CreateElement(pages[page].page, Props{}),
		react.CreateElement("p", Props{"className": "note"}, "React ", react.Version()))
}
