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
		{"top level", "func page() react.Node {\nreact.UseID()\nreturn nil }", nil},
		{"if", "func page() react.Node {\nif a { react.UseID() }\nreturn nil }", []string{"a.go:4:8: react.UseID" + late}},
		{"else", "func page() react.Node {\nif a {} else { react.UseID() }\nreturn nil }", []string{"a.go:4:16: react.UseID" + late}},
		{"condition of if", "func page() react.Node {\nif react.UseID() == b {}\nreturn nil }", nil},
		{"switch", "func page() react.Node {\nswitch a { case 1: react.UseID() }\nreturn nil }", []string{"a.go:4:20: react.UseID" + late}},
		{"right of &&", "func page() react.Node {\nx := a && react.UseContext(c)\nreturn x }", []string{"a.go:4:11: react.UseContext" + late}},
		{"left of &&", "func page() react.Node {\nx := react.UseContext(c) && a\nreturn x }", nil},
		{"after return", "func page() react.Node {\nif a { return nil }\nreact.UseID()\nreturn nil }", []string{"a.go:5:1: react.UseID" + late}},
		{"inside return", "func useA() string {\nreturn react.UseID() }", nil},
		{"after return in a callback", "func page() react.Node {\nf := func() { return }\nreact.UseID()\nreturn f }", nil},
		{"for", "func page() react.Node {\nfor a { react.UseID() }\nreturn nil }", []string{"a.go:4:9: react.UseID" + loop}},
		{"range", "func page() react.Node {\nfor range a { react.UseID() }\nreturn nil }", []string{"a.go:4:15: react.UseID" + loop}},
		{"range operand", "func page() react.Node {\nfor range react.UseContext(c) {}\nreturn nil }", nil},
		{"callback", "func page() react.Node {\nf := func() { react.UseID() }\nreturn f }", []string{"a.go:4:15: react.UseID" + callback}},
		{"Memo", "var page = react.Memo(func(p int) react.Node {\nreact.UseID()\nreturn nil })", nil},
		{"component passed to CreateElement", "func page() react.Node {\nreturn react.CreateElement(func() react.Node { return react.UseID() }, react.Props{}) }", nil},
		{"component in an ordinary function", "func main() {\npage := func() react.Node { return react.UseID() }\nrun(page) }", nil},
		{"callback returning Node", "func page() react.Node {\nreturn react.UseMemo(func() react.Node { return react.UseID() }, react.Deps{}) }", []string{"a.go:4:49: react.UseID" + callback}},
		{"function returning Node in a loop", "func page() react.Node {\nfor range a { f(func() react.Node { return react.UseID() }) }\nreturn nil }", []string{"a.go:4:44: react.UseID" + callback}},
		{"function returning Node in a callback", "func page() react.Node {\nf(func() { g(func() react.Node { return react.UseID() }) })\nreturn nil }", []string{"a.go:4:41: react.UseID" + callback}},
		{"Hook in a variable", "var useA = func() string { return react.UseID() }", nil},
		{"Hook assigned in a function", "func main() {\nuseA := func() string { return react.UseID() }\nrun(useA) }", nil},
		{"slice of Node", "func load() []react.Node {\nreact.UseID()\nreturn nil }", []string{"a.go:4:1: react.UseID" + ordinary}},
		{"function returning a component", "func load() func() react.Node {\nreact.UseID()\nreturn nil }", []string{"a.go:4:1: react.UseID" + ordinary}},
		{"custom Hook with a type argument", "func page() react.Node {\nif a { useStored[int](1) }\nreturn nil }", []string{"a.go:4:8: useStored[int]" + late}},
		{"custom Hook with type arguments", "func page() react.Node {\nif a { useStored[int, string](1) }\nreturn nil }", []string{"a.go:4:8: useStored[int, string]" + late}},
		{"function returning an element", "func page() *react.Element {\nreact.UseID()\nreturn nil }", nil},
		{"other function", "func load() {\nreact.UseID() }", []string{"a.go:4:1: react.UseID" + ordinary}},
		{"outside a function", "var id = react.UseID()", []string{"a.go:3:10: react.UseID is called outside a function. Call Hooks in a component or a Hook"}},
		{"custom Hook", "func page() react.Node {\nif a { useMessages() }\nreturn nil }", []string{"a.go:4:8: useMessages" + late}},
		{"other names starting with use", "func load() {\nuser()\nx.UseTLS() }", nil},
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
		{"complete", "react.UseEffect(func() func() { f(q, s.a); return nil }, react.Deps{q, s})", nil},
		{"parameter", "react.UseEffect(func() func() { f(q); return nil }, react.Deps{})", []string{"a.go:4:53: UseEffect" + missing + "q"}},
		{"once per name", "react.UseMemo(func() int { return q + q }, react.Deps{})", []string{"a.go:4:44: UseMemo" + missing + "q"}},
		{"variable", "n := q\nreact.UseCallback(func() { f(n) }, react.Deps{})", []string{"a.go:5:36: UseCallback" + missing + "n"}},
		{"field", "react.UseLayoutEffect(func() func() { f(s.a); return nil }, react.Deps{s.b})", []string{"a.go:4:61: UseLayoutEffect" + missing + "s.a"}},
		{"method", "react.UseMemo(func() int { return s.a.sum(q) }, react.Deps{q})", []string{"a.go:4:49: UseMemo" + missing + "s.a"}},
		{"computed value", "react.UseMemo(func() int { return q }, react.Deps{q / 2})", nil},
		{"stable values", "_, set := react.UseState(0)\n_, dispatch := react.UseReducer(r, 0)\nref := react.UseRef(0)\nnode := react.UseNodeRef()\nreact.UseEffect(func() func() { set.Set(ref.Current); dispatch(1); node.Focus(); return nil }, react.Deps{})", nil},
		{"state", "n, _ := react.UseState(0)\nreact.UseEffect(func() func() { f(n); return nil }, react.Deps{})", []string{"a.go:5:53: UseEffect" + missing + "n"}},
		{"inner variable", "react.UseEffect(func() func() { n := 1; f(n); return func() { f(n) } }, react.Deps{})", nil},
		{"package variable", "react.UseEffect(func() func() { f(global); return nil }, react.Deps{})", nil},
		{"struct field name", "react.UseEffect(func() func() { f(T{q: 1}); return nil }, react.Deps{})", nil},
		{"struct value", "react.UseEffect(func() func() { f(T{a: q}); return nil }, react.Deps{})", []string{"a.go:4:59: UseEffect" + missing + "q"}},
		{"map key", "react.UseEffect(func() func() { f(map[string]int{q: 1}); return nil }, react.Deps{})", []string{"a.go:4:72: UseEffect" + missing + "q"}},
		{"key of Props", "react.UseEffect(func() func() { f(react.Props{q: 1}); return nil }, react.Deps{})", []string{"a.go:4:69: UseEffect" + missing + "q"}},
		{"key of a named map", "react.UseEffect(func() func() { f(M{q: 1}); return nil }, react.Deps{})", []string{"a.go:4:59: UseEffect" + missing + "q"}},
		{"field of a named struct", "react.UseEffect(func() func() { f(S{q: 1}); return nil }, react.Deps{})", nil},
		{"stable values declared with var", "var ref = react.UseRef(0)\nvar n, set = react.UseState(0)\nreact.UseEffect(func() func() { set.Set(ref.Current); return nil }, react.Deps{})\nreact.UseEffect(func() func() { f(n); return nil }, react.Deps{})", []string{"a.go:7:53: UseEffect" + missing + "n"}},
		{"runs every time", "react.UseEffect(func() func() { f(q); return nil }, nil)", nil},
		{"function in a variable", "react.UseEffect(q, react.Deps{})", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			wantFound(t, plain+"func page(q string, s S) react.Node {\n"+c.body+"\nreturn nil }\nvar global = 1\ntype P = react.Props\ntype M P\ntype S struct{ q int }", c.want...)
		})
	}
}
