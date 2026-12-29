package spa

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rin2yh/react-go/wasm2go-spa/go/react"
	"github.com/rin2yh/react-go/wasm2go-spa/go/todo"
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

type start = func() (*App, *Update, error)

func startGo() (*App, *Update, error) { return Render(react.C0(todo.App)) }

// both は、JSXで書いたアプリとGoで書いたアプリに同じテストをする。
func both(t *testing.T, f func(*testing.T, start)) {
	t.Run("jsx", func(t *testing.T) { f(t, Start) })
	t.Run("go", func(t *testing.T) { f(t, startGo) })
}

func open(t *testing.T, start start) *page {
	t.Helper()
	app, u, err := start()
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
		n := p.nodes[o.ID]
		switch o.Code {
		case Root:
			if o.Name == "root" {
				p.root = o.ID
			}
			p.nodes[o.ID] = &node{tag: o.Name}
		case Element:
			p.nodes[o.ID] = &node{tag: o.Name, attrs: map[string]string{}, props: map[string]any{}}
		case Text, Comment:
			p.nodes[o.ID] = &node{text: o.Value}
		case Data:
			n.text = o.Value
		case TextContent:
			for _, k := range n.kids {
				p.nodes[k].parent = 0
			}
			n.kids, n.text = nil, o.Value
		case Attr:
			n.attrs[o.Name] = o.Value
		case Unattr:
			delete(n.attrs, o.Name)
		case Prop:
			n.props[o.Name] = o.Value
		case Flag:
			n.props[o.Name] = o.Arg == 1
		case Insert:
			detach(o.Arg)
			i := slices.Index(n.kids, o.Ref)
			if i < 0 {
				i = len(n.kids)
			}
			n.kids = slices.Insert(n.kids, i, o.Arg)
			p.nodes[o.Arg].parent = o.ID
		case Remove:
			detach(o.ID)
		case Free:
			if n.parent != 0 && p.nodes[n.parent] != nil {
				p.t.Fatalf("木に残っているノードが解放された: %v", o)
			}
			delete(p.nodes, o.ID)
		case BindText:
			p.nodes[o.Arg] = &node{text: n.text, parent: o.ID}
			n.kids, n.text = []int{o.Arg}, ""
		case Log:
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
	e.Bubbles, e.Cancelable = true, true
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

func TestCounter(t *testing.T) { both(t, testCounter) }

func testCounter(t *testing.T, start start) {
	p := open(t, start)
	p.click("nav-counter")
	for range 3 {
		p.click("inc")
	}
	p.click("dec")
	want(t, p.text(p.id("count")), "2")
}

func TestTodo(t *testing.T) { both(t, testTodo) }

func testTodo(t *testing.T, start start) {
	p := open(t, start)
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
	p := open(t, Start)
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

// Go版のタイマーはgoroutineで動く。
func TestGoroutine(t *testing.T) {
	p := open(t, startGo)
	p.click("nav-timer")
	<-p.app.Wake()
	p.apply(p.app.Flush())
	want(t, p.text(p.id("sec")), "1秒")
	p.click("timer")
	select {
	case <-p.app.Wake():
		t.Fatal("止めたあとも動いている")
	case <-time.After(1200 * time.Millisecond):
	}
}

func (p *page) html(id int) string {
	n := p.nodes[id]
	if n.tag == "" {
		return n.text
	}
	var a []string
	for k, v := range n.attrs {
		a = append(a, k+"="+v)
	}
	for k, v := range n.props {
		a = append(a, fmt.Sprintf(".%s=%v", k, v))
	}
	slices.Sort(a)
	s := "<" + strings.Join(append([]string{n.tag}, a...), " ") + ">" + n.text
	for _, k := range n.kids {
		s += p.html(k)
	}
	return s + "</>"
}

// 同じ操作をすれば、JSX版とGo版の画面は属性まで一致する。
func TestSame(t *testing.T) {
	a, b := open(t, Start), open(t, startGo)
	check := func(step string) {
		t.Helper()
		if x, y := a.html(a.root), b.html(b.root); x != y {
			t.Fatalf("%s:\njsx %s\ngo  %s", step, x, y)
		}
	}
	check("start")
	for _, id := range []string{"filter-open", "filter-done", "filter-all", "nav-counter", "inc", "inc", "dec", "nav-timer", "timer", "nav-todo"} {
		a.click(id)
		b.click(id)
		check(id)
	}
}

// 画面を行き来しても、外した分のノードはすべて解放される。
func TestFree(t *testing.T) { both(t, testFree) }

func testFree(t *testing.T, start start) {
	p := open(t, start)
	n := len(p.nodes)
	for range 3 {
		p.click("nav-counter")
		p.click("nav-todo")
		want(t, len(p.nodes), n)
	}
}

func TestDecode(t *testing.T) {
	good := []byte{byte(Attr), 0x81, 0x01, 2, 'i', 'd', 3, 0xe3, 0x81, 0x82, byte(Insert), 1, 2, 0}
	ops, err := decode(good, 2)
	if err != nil {
		t.Fatal(err)
	}
	want(t, ops[0], Op{Code: Attr, ID: 129, Name: "id", Value: "あ"})
	want(t, ops[1], Op{Code: Insert, ID: 1, Arg: 2})
	for _, b := range [][]byte{good[:1], good[:5], good[:12], {0, 1}, {99, 1}} {
		if _, err := decode(b, 0); err == nil {
			t.Errorf("%v: エラーにならない", b)
		}
	}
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
			if o.Code == Attr && o.Name == "id" && o.Value == id {
				u, err := app.Dispatch(Event{Type: "click", Target: o.ID, Bubbles: true})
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
