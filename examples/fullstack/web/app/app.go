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

func useMessages(c *react.Ctx, q string) (r result, loading bool) {
	r, setResult := c.UseState(result{})
	c.UseEffect(func() func() {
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

var listPage = react.Component(func(c *react.Ctx) Node {
	q, setQ := c.UseState("")
	r, loading := useMessages(c, q)
	items := make([]Node, len(r.messages))
	for i, m := range r.messages {
		items[i] = tag.Li(
			tag.B(m.Name),
			" ",
			m.Text,
		).Key(m.ID)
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
		tag.Input(tag.InputProps{
			ID:          "q",
			Type:        "search",
			AriaLabel:   "Search",
			Placeholder: "Search by name or message",
			Value:       q,
			OnChange:    func(e *react.Event) { setQ.Set(e.Value()) },
		}),
		tag.Ul(tag.UlProps{ID: "messages", AriaBusy: loading}, items),
		tag.P(tag.PProps{ID: "status", Role: "status"}, status),
		problem,
	)
})

type sending struct {
	busy     bool
	sent     string
	problems message.Problems
	failure  string
}

var writePage = react.Component(func(c *react.Ctx) Node {
	draft, setDraft := c.UseState(message.Draft{})
	s, setSending := c.UseState(sending{})
	edit := func(set func(*message.Draft, string)) func(*react.Event) {
		return func(e *react.Event) {
			v := e.Value()
			setDraft.Update(func(d message.Draft) message.Draft { set(&d, v); return d })
		}
	}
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
	return tag.Form(
		tag.FormProps{OnSubmit: submit},
		field(fieldProps{
			id:       "name",
			label:    "Name",
			value:    draft.Name,
			busy:     s.busy,
			problem:  s.problems.Name,
			onChange: edit(func(d *message.Draft, v string) { d.Name = v }),
		}),
		field(fieldProps{
			id:        "text",
			label:     "Message",
			multiline: true,
			value:     draft.Text,
			busy:      s.busy,
			problem:   s.problems.Text,
			onChange:  edit(func(d *message.Draft, v string) { d.Text = v }),
		}),
		tag.Button(tag.ButtonProps{ID: "send", Disabled: s.busy}, "Post"),
		tag.P(tag.PProps{ID: "sent", Role: "status"}, s.sent),
		alert("send-error", s.failure),
	)
})

type fieldProps struct {
	id, label string
	multiline bool
	value     string
	busy      bool
	problem   string
	onChange  func(*react.Event)
}

func field(p fieldProps) Node {
	common := tag.HTMLAttributes{
		ID:              p.id,
		AriaInvalid:     p.problem != "",
		AriaDescribedby: p.id + "-problem",
		OnChange:        p.onChange,
	}
	var control Node
	if p.multiline {
		control = tag.Textarea(tag.TextareaProps{
			HTMLAttributes: common,
			Value:          p.value,
			ReadOnly:       p.busy,
		})
	} else {
		control = tag.Input(tag.InputProps{
			HTMLAttributes: common,
			Value:          p.value,
			ReadOnly:       p.busy,
		})
	}
	return tag.Label(
		p.label,
		control,
		tag.Span(tag.SpanProps{ID: p.id + "-problem", ClassName: "problem"}, p.problem),
	)
}

func explain(err error) string {
	return "Could not reach the server: " + err.Error()
}

func alert(id, text string) Node {
	if text == "" {
		return nil
	}
	return tag.P(
		tag.PProps{
			ID:        id,
			Role:      "alert",
			ClassName: "problem",
		},
		text,
	)
}

var pages = []struct {
	id, label string
	page      func(*react.Ctx) Node
}{{"list", "Read", listPage}, {"write", "Write", writePage}}

var App = react.Component(func(c *react.Ctx) Node {
	page, setPage := c.UseState(0)
	nav := make([]Node, len(pages))
	for i, p := range pages {
		var current any
		if i == page {
			current = "page"
		}
		nav[i] = tag.Button(
			tag.ButtonProps{
				Key:         p.id,
				Type:        "button",
				ID:          "nav-" + p.id,
				AriaCurrent: current,
				OnClick:     func(*react.Event) { setPage.Set(i) },
			},
			p.label,
		)
	}
	return react.Fragment(
		tag.Nav(nav),
		react.CreateElement(pages[page].page, react.Props{}),
	)
})
