package spa

import (
	"slices"
	"strings"
	"testing"
	"time"
)

type node struct {
	tag, text string
	attrs     map[string]string
	props     map[string]any
	kids      []int
	parent    int
}

// page はDOM操作を適用するだけの、テスト用のDOM。
type page struct {
	t     *testing.T
	app   *App
	root  int
	nodes map[int]*node
	next  float64
}

func open(t *testing.T) *page {
	t.Helper()
	app, u, err := Start()
	p := &page{t: t, app: app, nodes: map[int]*node{}}
	p.apply(u, err)
	return p
}

func (p *page) apply(u *Update, err error) {
	p.t.Helper()
	if err != nil {
		p.t.Fatal(err)
	}
	detach := func(id int) {
		if n := p.nodes[id]; n.parent != 0 {
			pp := p.nodes[n.parent]
			pp.kids = slices.DeleteFunc(pp.kids, func(k int) bool { return k == id })
			n.parent = 0
		}
	}
	for _, o := range u.Ops {
		id := o.ID()
		switch o.Name() {
		case "root":
			p.root = id
			p.nodes[id] = &node{tag: "root"}
		case "element":
			p.nodes[id] = &node{tag: o[2].(string), attrs: map[string]string{}, props: map[string]any{}}
		case "text", "comment":
			p.nodes[id] = &node{text: o[2].(string)}
		case "data":
			p.nodes[id].text = o[2].(string)
		case "attr":
			p.nodes[id].attrs[o[2].(string)] = o[3].(string)
		case "unattr":
			delete(p.nodes[id].attrs, o[2].(string))
		case "prop":
			p.nodes[id].props[o[2].(string)] = o[3]
		case "insert":
			c, ref := int(o[2].(float64)), int(o[3].(float64))
			detach(c)
			par := p.nodes[id]
			i := slices.Index(par.kids, ref)
			if i < 0 {
				i = len(par.kids)
			}
			par.kids = slices.Insert(par.kids, i, c)
			p.nodes[c].parent = id
		case "remove":
			detach(id)
		case "log":
			p.t.Fatalf("console: %v", o)
		}
	}
	p.next = u.Next
}

func (p *page) text(id int) string {
	n := p.nodes[id]
	var b strings.Builder
	b.WriteString(n.text)
	for _, k := range n.kids {
		b.WriteString(p.text(k))
	}
	return b.String()
}

func (p *page) find(match func(*node) bool) []int {
	var out []int
	var walk func(int)
	walk = func(id int) {
		if match(p.nodes[id]) {
			out = append(out, id)
		}
		for _, k := range p.nodes[id].kids {
			walk(k)
		}
	}
	walk(p.root)
	return out
}

func (p *page) id(s string) int {
	p.t.Helper()
	r := p.find(func(n *node) bool { return n.attrs["id"] == s })
	if len(r) != 1 {
		p.t.Fatalf("#%s: %d件", s, len(r))
	}
	return r[0]
}

func (p *page) items() (out []string) {
	for _, id := range p.find(func(n *node) bool { return n.tag == "label" }) {
		out = append(out, p.text(id))
	}
	return
}

func (p *page) fire(e Event) bool {
	p.t.Helper()
	u, err := p.app.Dispatch(e)
	p.apply(u, err)
	return u.Prevented
}

func (p *page) click(s string) { p.t.Helper(); p.fire(Event{Type: "click", Target: p.id(s)}) }

func want[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCounter(t *testing.T) {
	p := open(t)
	p.click("nav-counter")
	for range 3 {
		p.click("inc")
	}
	p.click("dec")
	want(t, p.text(p.id("count")), "2")
}

func TestTodo(t *testing.T) {
	p := open(t)
	want(t, len(p.items()), 3)

	s := "牛乳を買う"
	in := p.id("todo-text")
	for _, typ := range []string{"focusin", "keydown", "keyup"} {
		p.fire(Event{Type: typ, Target: in, Init: map[string]any{"key": "a"}})
	}
	p.fire(Event{Type: "input", Target: in, Value: &s})
	if _, disabled := p.nodes[p.id("todo-add")].attrs["disabled"]; disabled {
		t.Fatal("入力後も追加ボタンが無効のまま")
	}
	form := p.find(func(n *node) bool { return n.tag == "form" })[0]
	want(t, p.fire(Event{Type: "submit", Target: form}), true)
	want(t, strings.Join(p.items()[3:], ","), s)
	want(t, p.nodes[in].props["value"], any(""))

	boxes := p.find(func(n *node) bool { return n.attrs["type"] == "checkbox" })
	on := true
	p.fire(Event{Type: "click", Target: boxes[3], Checked: &on})
	p.click("filter-open")
	want(t, strings.Join(p.items(), ","), "ここを触ってみる")

	del := p.find(func(n *node) bool { return strings.HasSuffix(n.attrs["aria-label"], "を削除") })
	p.fire(Event{Type: "click", Target: del[0]})
	want(t, len(p.items()), 0)
	p.click("filter-all")
	want(t, len(p.items()), 3)
}

func TestTimer(t *testing.T) {
	p := open(t)
	want(t, p.next, -1)
	p.click("nav-timer")
	if p.next < 0 {
		t.Fatal("useEffectのsetIntervalが登録されていない")
	}
	time.Sleep(time.Duration(p.next+5) * time.Millisecond)
	u, err := p.app.Tick()
	p.apply(u, err)
	want(t, p.text(p.id("sec")), "1秒")
	p.click("timer")
	want(t, p.next, -1)
}

func BenchmarkStart(b *testing.B) {
	for b.Loop() {
		if _, _, err := Start(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkClick(b *testing.B) {
	app, u, err := Start()
	if err != nil {
		b.Fatal(err)
	}
	click := func(id string, u *Update) *Update {
		for _, o := range u.Ops {
			if o.Name() == "attr" && o[2] == "id" && o[3] == id {
				u, err := app.Dispatch(Event{Type: "click", Target: o.ID()})
				if err != nil {
					b.Fatal(err)
				}
				return u
			}
		}
		b.Fatalf("#%s がない", id)
		return nil
	}
	u = click("nav-counter", u)
	for b.Loop() {
		if n := len(click("inc", u).Ops); n == 0 {
			b.Fatal("DOMが更新されていない")
		}
	}
}
