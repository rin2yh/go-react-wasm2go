package main

import "testing"

func Test_checkHook(t *testing.T) {
	const (
		late     = " is called conditionally. Call Hooks before any if or return"
		loop     = " is called in a loop. Hooks must be called in the same order on every render"
		ordinary = " is called in load, which is neither a component returning Node nor a Hook named use..."
		callback = " is called inside a callback. Call Hooks at the top level of a component or a Hook"
	)
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{"top level", "func page(c *react.Ctx) react.Node {\nc.UseID()\nreturn nil }", nil},
		{"if", "func page(c *react.Ctx) react.Node {\nif a { c.UseID() }\nreturn nil }", []string{"a.go:4:8: c.UseID" + late}},
		{"else", "func page(c *react.Ctx) react.Node {\nif a {} else { c.UseID() }\nreturn nil }", []string{"a.go:4:16: c.UseID" + late}},
		{"condition of if", "func page(c *react.Ctx) react.Node {\nif c.UseID() == b {}\nreturn nil }", nil},
		{"switch", "func page(c *react.Ctx) react.Node {\nswitch a { case 1: c.UseID() }\nreturn nil }", []string{"a.go:4:20: c.UseID" + late}},
		{"right of &&", "func page(c *react.Ctx) react.Node {\nx := a && c.UseContext(x)\nreturn x }", []string{"a.go:4:11: c.UseContext" + late}},
		{"left of &&", "func page(c *react.Ctx) react.Node {\nx := c.UseContext(x) && a\nreturn x }", nil},
		{"after return", "func page(c *react.Ctx) react.Node {\nif a { return nil }\nc.UseID()\nreturn nil }", []string{"a.go:5:1: c.UseID" + late}},
		{"inside return", "func useA(c *react.Ctx) string {\nreturn c.UseID() }", nil},
		{"after return in a callback", "func page(c *react.Ctx) react.Node {\nf := func() { return }\nc.UseID()\nreturn f }", nil},
		{"for", "func page(c *react.Ctx) react.Node {\nfor a { c.UseID() }\nreturn nil }", []string{"a.go:4:9: c.UseID" + loop}},
		{"range", "func page(c *react.Ctx) react.Node {\nfor range a { c.UseID() }\nreturn nil }", []string{"a.go:4:15: c.UseID" + loop}},
		{"range operand", "func page(c *react.Ctx) react.Node {\nfor range c.UseContext(x) {}\nreturn nil }", nil},
		{"callback", "func page(c *react.Ctx) react.Node {\nf := func() { c.UseID() }\nreturn f }", []string{"a.go:4:15: c.UseID" + callback}},
		{"Component", "var page = react.Component(func(c *react.Ctx, p int) react.Node {\nc.UseID()\nreturn nil })", nil},
		{"Component in Memo", "var page = react.Memo(react.Component(func(c *react.Ctx, p int) react.Node {\nc.UseID()\nreturn nil }))", nil},
		{"Component returning any", "var page = react.Component(func(c *react.Ctx) any {\nc.UseID()\nreturn nil })", nil},
		{"component passed to CreateElement", "func page(c *react.Ctx) react.Node {\nreturn react.CreateElement(react.Component(func(c *react.Ctx) react.Node { return c.UseID() }), react.Props{}) }", nil},
		{"component in an ordinary function", "func main() {\npage := func(c *react.Ctx) react.Node { return c.UseID() }\nrun(page) }", nil},
		{"callback returning Node", "func page(c *react.Ctx) react.Node {\nreturn c.UseMemo(func() react.Node { return c.UseID() }, react.Deps{}) }", []string{"a.go:4:45: c.UseID" + callback}},
		{"function returning Node in a loop", "func page(c *react.Ctx) react.Node {\nfor range a { f(func() react.Node { return c.UseID() }) }\nreturn nil }", []string{"a.go:4:44: c.UseID" + callback}},
		{"function returning Node in a callback", "func page(c *react.Ctx) react.Node {\nf(func() { g(func() react.Node { return c.UseID() }) })\nreturn nil }", []string{"a.go:4:41: c.UseID" + callback}},
		{"Hook in a variable", "var useA = func(c *react.Ctx) string { return c.UseID() }", nil},
		{"Hook assigned in a function", "func main() {\nuseA := func(c *react.Ctx) string { return c.UseID() }\nrun(useA) }", nil},
		{"slice of Node", "func load(c *react.Ctx) []react.Node {\nc.UseID()\nreturn nil }", []string{"a.go:4:1: c.UseID" + ordinary}},
		{"function returning a component", "func load(c *react.Ctx) func(*react.Ctx) react.Node {\nc.UseID()\nreturn nil }", []string{"a.go:4:1: c.UseID" + ordinary}},
		{"custom Hook with a type argument", "func page(c *react.Ctx) react.Node {\nif a { useStored[int](1) }\nreturn nil }", []string{"a.go:4:8: useStored[int]" + late}},
		{"custom Hook with type arguments", "func page(c *react.Ctx) react.Node {\nif a { useStored[int, string](1) }\nreturn nil }", []string{"a.go:4:8: useStored[int, string]" + late}},
		{"function returning any", "func page(c *react.Ctx) any {\nc.UseID()\nreturn nil }", nil},
		{"function returning an element", "func page(c *react.Ctx) *react.Element {\nc.UseID()\nreturn nil }", nil},
		{"other function", "func load(c *react.Ctx) {\nc.UseID() }", []string{"a.go:4:1: c.UseID" + ordinary}},
		{"outside a function", "var id = useA()", []string{"a.go:3:10: useA is called outside a function. Call Hooks in a component or a Hook"}},
		{"custom Hook", "func page(c *react.Ctx) react.Node {\nif a { useMessages() }\nreturn nil }", []string{"a.go:4:8: useMessages" + late}},
		{"other names starting with use", "func load() {\nuser()\nx.UseTLS() }", nil},
		{"Ctx under another name", "func page(x *react.Ctx) react.Node {\nif a { x.UseID() }\nreturn nil }", []string{"a.go:4:8: x.UseID" + late}},
		{"method of another type", "func load(x *tls.Config) {\nx.UseTLS() }", nil},
	} {
		t.Run(c.name, func(t *testing.T) { wantFound(t, plain+c.src, c.want...) })
	}
}

func Test_checkComponent(t *testing.T) {
	const (
		shape    = "Component takes func(*react.Ctx) react.Node, or one that also takes props"
		literal  = " is given a function that is not a component. Create it with react.Component"
		declared = " is not a component. Create it with react.Component"
	)
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{"without props", "var page = react.Component(func(c *react.Ctx) react.Node { return nil })", nil},
		{"with props", "var page = react.Component(func(c *react.Ctx, p int) react.Node { return nil })", nil},
		{"aliased Node", "type Node = react.Node\nvar page = react.Component(func(*react.Ctx) Node { return nil })", nil},
		{"function in a variable", "var page = react.Component(f)", nil},
		{"no Ctx", "var page = react.Component(func(p int) react.Node { return nil })", []string{"a.go:3:28: " + shape}},
		{"Ctx by value", "var page = react.Component(func(c react.Ctx) react.Node { return nil })", []string{"a.go:3:28: " + shape}},
		{"three arguments", "var page = react.Component(func(c *react.Ctx, a, b int) react.Node { return nil })", []string{"a.go:3:28: " + shape}},
		{"two Ctx", "var page = react.Component(func(a, b *react.Ctx) react.Node { return nil })", []string{"a.go:3:28: " + shape}},
		{"no result", "var page = react.Component(func(c *react.Ctx) {})", []string{"a.go:3:28: " + shape}},
		{"other result", "var page = react.Component(func(c *react.Ctx) *react.Element { return nil })", []string{"a.go:3:28: " + shape}},
		{"no argument", "var page = react.Component()", nil},
		{"component in CreateElement", "var page = react.Component(f)\nvar e = react.CreateElement(page, react.Props{})", nil},
		{"component in Memo", "var page = react.Memo(react.Component(f))", nil},
		{"literal in Memo", "var page = react.Memo(func(c *react.Ctx) react.Node { return nil })", []string{"a.go:3:23: Memo" + literal}},
		{"declared function in Memo", "func row(c *react.Ctx) react.Node { return nil }\nvar page = react.Memo(row)", []string{"a.go:4:23: row" + declared}},
		{"declared function in SetDisplayName", "func row(c *react.Ctx) react.Node { return nil }\nfunc init() { react.SetDisplayName(row, \"row\") }", []string{"a.go:4:36: row" + declared}},
		{"tag in CreateElement", "var e = react.CreateElement(\"p\", react.Props{})", nil},
		{"function literal in CreateElement", "var e = react.CreateElement(func(c *react.Ctx) react.Node { return nil }, react.Props{})", []string{"a.go:3:29: CreateElement" + literal}},
		{"declared function in CreateElement", "func page(c *react.Ctx) react.Node { return nil }\nvar e = react.CreateElement(page, react.Props{})", []string{"a.go:4:29: page" + declared}},
	} {
		t.Run(c.name, func(t *testing.T) { wantFound(t, plain+c.src, c.want...) })
	}
}

func Test_checkDeps(t *testing.T) {
	const missing = " has a missing dependency: "
	for _, c := range []struct {
		name, body string
		want       []string
	}{
		{"complete", "c.UseEffect(func() func() { f(q, s.a); return nil }, react.Deps{q, s})", nil},
		{"parameter", "c.UseEffect(func() func() { f(q); return nil }, react.Deps{})", []string{"a.go:4:49: UseEffect" + missing + "q"}},
		{"once per name", "c.UseMemo(func() int { return q + q }, react.Deps{})", []string{"a.go:4:40: UseMemo" + missing + "q"}},
		{"variable", "n := q\nc.UseCallback(func() { f(n) }, react.Deps{})", []string{"a.go:5:32: UseCallback" + missing + "n"}},
		{"field", "c.UseLayoutEffect(func() func() { f(s.a); return nil }, react.Deps{s.b})", []string{"a.go:4:57: UseLayoutEffect" + missing + "s.a"}},
		{"method", "c.UseMemo(func() int { return s.a.sum(q) }, react.Deps{q})", []string{"a.go:4:45: UseMemo" + missing + "s.a"}},
		{"computed value", "c.UseMemo(func() int { return q }, react.Deps{q / 2})", nil},
		{"stable values", "_, set := c.UseState(0)\n_, dispatch := c.UseReducer(r, 0)\nref := c.UseRef(0)\nnode := c.UseNodeRef()\n_, start := c.UseTransition()\nc.UseEffect(func() func() { set.Set(ref.Current); dispatch(1); node.Focus(); start(f); return nil }, react.Deps{})", nil},
		{"state", "n, _ := c.UseState(0)\nc.UseEffect(func() func() { f(n); return nil }, react.Deps{})", []string{"a.go:5:49: UseEffect" + missing + "n"}},
		{"inner variable", "c.UseEffect(func() func() { n := 1; f(n); return func() { f(n) } }, react.Deps{})", nil},
		{"package variable", "c.UseEffect(func() func() { f(global); return nil }, react.Deps{})", nil},
		{"struct field name", "c.UseEffect(func() func() { f(T{q: 1}); return nil }, react.Deps{})", nil},
		{"struct value", "c.UseEffect(func() func() { f(T{a: q}); return nil }, react.Deps{})", []string{"a.go:4:55: UseEffect" + missing + "q"}},
		{"map key", "c.UseEffect(func() func() { f(map[string]int{q: 1}); return nil }, react.Deps{})", []string{"a.go:4:68: UseEffect" + missing + "q"}},
		{"key of Props", "c.UseEffect(func() func() { f(react.Props{q: 1}); return nil }, react.Deps{})", []string{"a.go:4:65: UseEffect" + missing + "q"}},
		{"key of a named map", "c.UseEffect(func() func() { f(M{q: 1}); return nil }, react.Deps{})", []string{"a.go:4:55: UseEffect" + missing + "q"}},
		{"field of a named struct", "c.UseEffect(func() func() { f(S{q: 1}); return nil }, react.Deps{})", nil},
		{"stable values declared with var", "var ref = c.UseRef(0)\nvar n, set = c.UseState(0)\nc.UseEffect(func() func() { set.Set(ref.Current); return nil }, react.Deps{})\nc.UseEffect(func() func() { f(n); return nil }, react.Deps{})", []string{"a.go:7:49: UseEffect" + missing + "n"}},
		{"runs every time", "c.UseEffect(func() func() { f(q); return nil }, nil)", nil},
		{"function in a variable", "c.UseEffect(q, react.Deps{})", nil},
		{"Ctx", "c.UseEffect(func() func() { f(c); return nil }, react.Deps{})", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			wantFound(t, plain+"func page(c *react.Ctx, q string, s S) react.Node {\n"+c.body+"\nreturn nil }\nvar global = 1\ntype P = react.Props\ntype M P\ntype S struct{ q int }", c.want...)
		})
	}
}
