package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/rin2yh/go-react-wasm2go/examples/fullstack/message"
	"github.com/rin2yh/go-react-wasm2go/react"
)

type (
	Node  = react.Node
	Props = react.Props
)

type result struct {
	done     bool
	q        string
	messages []message.Message
	err      error
}

func useMessages(q string) (r result, loading bool) {
	r, setResult := react.UseState(result{})
	react.UseEffect(func() func() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		go func() {
			messages, err := list(ctx, q)
			if errors.Is(ctx.Err(), context.Canceled) {
				return
			}
			setResult.Set(result{done: true, q: q, messages: messages, err: err})
		}()
		return cancel
	}, react.Deps{q})
	return r, !r.done || r.q != q
}

func listPage() Node {
	q, setQ := react.UseState("")
	r, loading := useMessages(q)
	items := make([]Node, len(r.messages))
	for i, m := range r.messages {
		items[i] = react.CreateElement("li", Props{}, react.CreateElement("b", Props{}, m.Name), " ", m.Text).Key(m.ID)
	}
	var status, problem Node
	switch {
	case loading:
		status = "Loading"
	case r.err != nil:
		problem = alert("load-error", explain(r.err))
	default:
		status = fmt.Sprintf("Messages: %d", len(items))
	}
	return react.CreateElement("section", Props{},
		react.CreateElement("input", Props{"id": "q", "type": "search", "aria-label": "Search", "placeholder": "Search by name or message", "value": q, "onChange": func(e *react.Event) { setQ.Set(e.Value()) }}),
		react.CreateElement("ul", Props{"id": "messages", "aria-busy": loading}, items),
		react.CreateElement("p", Props{"id": "status", "role": "status"}, status),
		problem)
}

type sending struct {
	busy     bool
	sent     string
	problems message.Problems
	failure  string
}

func writePage() Node {
	draft, setDraft := react.UseState(message.Draft{})
	s, setSending := react.UseState(sending{})
	submit := func(e *react.Event) {
		e.PreventDefault()
		if p := draft.Validate(); p != (message.Problems{}) {
			setSending.Set(sending{problems: p})
			return
		}
		setSending.Set(sending{busy: true})
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			m, p, err := create(ctx, draft)
			next := sending{problems: p}
			switch {
			case errors.Is(err, context.DeadlineExceeded):
				next.failure = "The message may have been posted. Check the list"
			case err != nil:
				next.failure = explain(err)
			case p == (message.Problems{}):
				next.sent = "Posted the message from " + m.Name
				setDraft.Set(message.Draft{Name: m.Name})
			}
			setSending.Set(next)
		}()
	}
	return react.CreateElement("form", Props{"onSubmit": submit},
		field("name", "Name", "input", draft.Name, s.busy, s.problems.Name, func(v string) { setDraft.Update(func(d message.Draft) message.Draft { d.Name = v; return d }) }),
		field("text", "Message", "textarea", draft.Text, s.busy, s.problems.Text, func(v string) { setDraft.Update(func(d message.Draft) message.Draft { d.Text = v; return d }) }),
		react.CreateElement("button", Props{"id": "send", "disabled": s.busy}, "Post"),
		react.CreateElement("p", Props{"id": "sent", "role": "status"}, s.sent),
		alert("send-error", s.failure))
}

func field(id, label, tag, value string, busy bool, problem string, set func(string)) Node {
	return react.CreateElement("label", Props{}, label,
		react.CreateElement(tag, Props{"id": id, "value": value, "readOnly": busy, "aria-invalid": problem != "", "aria-describedby": id + "-problem", "onChange": func(e *react.Event) { set(e.Value()) }}),
		react.CreateElement("span", Props{"id": id + "-problem", "className": "problem"}, problem))
}

func explain(err error) string {
	return "Could not reach the server: " + err.Error()
}

func alert(id, text string) Node {
	if text == "" {
		return nil
	}
	return react.CreateElement("p", Props{"id": id, "role": "alert", "className": "problem"}, text)
}

var pages = []struct {
	id, label string
	page      func() Node
}{{"list", "Read", listPage}, {"write", "Write", writePage}}

func App() Node {
	page, setPage := react.UseState(0)
	nav := make([]Node, len(pages))
	for i, p := range pages {
		var current any
		if i == page {
			current = "page"
		}
		nav[i] = react.CreateElement("button", Props{"key": p.id, "type": "button", "id": "nav-" + p.id, "aria-current": current, "onClick": func() { setPage.Set(i) }}, p.label)
	}
	return react.Fragment(react.CreateElement("nav", Props{}, nav), react.CreateElement(pages[page].page, Props{}))
}
