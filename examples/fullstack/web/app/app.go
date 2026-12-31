package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/rin2yh/goreact/examples/fullstack/message"
	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/tag"
)

type Node = react.Node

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
		items[i] = tag.Li(tag.B(m.Name), " ", m.Text).Key(m.ID)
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
	return tag.Section(
		tag.Input(tag.InputProps{ID: "q", Type: "search", AriaLabel: "Search", Placeholder: "Search by name or message", Value: q, OnChange: func(e *react.Event) { setQ.Set(e.Value()) }}),
		tag.Ul(tag.UlProps{ID: "messages", AriaBusy: loading}, items),
		tag.P(tag.PProps{ID: "status", Role: "status"}, status),
		problem,
	)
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
	return tag.Form(tag.FormProps{OnSubmit: submit},
		field("name", "Name", false, draft.Name, s.busy, s.problems.Name, func(v string) { setDraft.Update(func(d message.Draft) message.Draft { d.Name = v; return d }) }),
		field("text", "Message", true, draft.Text, s.busy, s.problems.Text, func(v string) { setDraft.Update(func(d message.Draft) message.Draft { d.Text = v; return d }) }),
		tag.Button(tag.ButtonProps{ID: "send", Disabled: s.busy}, "Post"),
		tag.P(tag.PProps{ID: "sent", Role: "status"}, s.sent),
		alert("send-error", s.failure),
	)
}

func field(id, label string, multiline bool, value string, busy bool, problem string, set func(string)) Node {
	common := tag.HTMLAttributes{ID: id, AriaInvalid: problem != "", AriaDescribedby: id + "-problem", OnChange: func(e *react.Event) { set(e.Value()) }}
	var control Node
	if multiline {
		control = tag.Textarea(tag.TextareaProps{HTMLAttributes: common, Value: value, ReadOnly: busy})
	} else {
		control = tag.Input(tag.InputProps{HTMLAttributes: common, Value: value, ReadOnly: busy})
	}
	return tag.Label(
		label,
		control,
		tag.Span(tag.SpanProps{ID: id + "-problem", ClassName: "problem"}, problem),
	)
}

func explain(err error) string {
	return "Could not reach the server: " + err.Error()
}

func alert(id, text string) Node {
	if text == "" {
		return nil
	}
	return tag.P(tag.PProps{ID: id, Role: "alert", ClassName: "problem"}, text)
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
		nav[i] = tag.Button(tag.ButtonProps{Key: p.id, Type: "button", ID: "nav-" + p.id, AriaCurrent: current, OnClick: func(*react.Event) { setPage.Set(i) }}, p.label)
	}
	return react.Fragment(tag.Nav(nav), react.CreateElement(pages[page].page, react.Props{}))
}
