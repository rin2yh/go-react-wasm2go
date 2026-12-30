package main

import "testing"

func Test_checkHook(t *testing.T) {
	const (
		late     = " is called conditionally. Call Hooks before any if or return"
		loop     = " is called in a loop. Hooks must be called in the same order on every render"
		callback = " is called inside a callback. Call Hooks at the top level of a component or a Hook"
	)
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{"直下", "func page() react.Node {\nreact.UseID()\nreturn nil }", nil},
		{"if", "func page() react.Node {\nif a { react.UseID() }\nreturn nil }", []string{"a.go:4:8: react.UseID" + late}},
		{"else", "func page() react.Node {\nif a {} else { react.UseID() }\nreturn nil }", []string{"a.go:4:16: react.UseID" + late}},
		{"ifの条件", "func page() react.Node {\nif react.UseID() == b {}\nreturn nil }", nil},
		{"switch", "func page() react.Node {\nswitch a { case 1: react.UseID() }\nreturn nil }", []string{"a.go:4:20: react.UseID" + late}},
		{"&&の右", "func page() react.Node {\nx := a && react.UseContext(c)\nreturn x }", []string{"a.go:4:11: react.UseContext" + late}},
		{"&&の左", "func page() react.Node {\nx := react.UseContext(c) && a\nreturn x }", nil},
		{"returnのあと", "func page() react.Node {\nif a { return nil }\nreact.UseID()\nreturn nil }", []string{"a.go:5:1: react.UseID" + late}},
		{"returnの中", "func useA() string {\nreturn react.UseID() }", nil},
		{"コールバックのreturnのあと", "func page() react.Node {\nf := func() { return }\nreact.UseID()\nreturn f }", nil},
		{"for", "func page() react.Node {\nfor a { react.UseID() }\nreturn nil }", []string{"a.go:4:9: react.UseID" + loop}},
		{"range", "func page() react.Node {\nfor range a { react.UseID() }\nreturn nil }", []string{"a.go:4:15: react.UseID" + loop}},
		{"rangeの対象", "func page() react.Node {\nfor range react.UseContext(c) {}\nreturn nil }", nil},
		{"コールバック", "func page() react.Node {\nf := func() { react.UseID() }\nreturn f }", []string{"a.go:4:15: react.UseID" + callback}},
		{"Memo", "var page = react.Memo(func(p int) react.Node {\nreact.UseID()\nreturn nil })", nil},
		{"要素を返す関数", "func page() *react.Element {\nreact.UseID()\nreturn nil }", nil},
		{"ほかの関数", "func load() {\nreact.UseID() }", []string{"a.go:4:1: react.UseID is called in load, which is neither a component returning Node nor a Hook named use..."}},
		{"関数の外", "var id = react.UseID()", []string{"a.go:3:10: react.UseID is called outside a function. Call Hooks in a component or a Hook"}},
		{"自分で書いたHook", "func page() react.Node {\nif a { useMessages() }\nreturn nil }", []string{"a.go:4:8: useMessages" + late}},
		{"useで始まる別の名前", "func load() {\nuser()\nx.UseTLS() }", nil},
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
		{"揃っている", "react.UseEffect(func() func() { f(q, s.a); return nil }, react.Deps{q, s})", nil},
		{"引数", "react.UseEffect(func() func() { f(q); return nil }, react.Deps{})", []string{"a.go:4:53: UseEffect" + missing + "q"}},
		{"1つに1回だけ", "react.UseMemo(func() int { return q + q }, react.Deps{})", []string{"a.go:4:44: UseMemo" + missing + "q"}},
		{"変数", "n := q\nreact.UseCallback(func() { f(n) }, react.Deps{})", []string{"a.go:5:36: UseCallback" + missing + "n"}},
		{"フィールド", "react.UseLayoutEffect(func() func() { f(s.a); return nil }, react.Deps{s.b})", []string{"a.go:4:61: UseLayoutEffect" + missing + "s.a"}},
		{"メソッド", "react.UseMemo(func() int { return s.a.sum(q) }, react.Deps{q})", []string{"a.go:4:49: UseMemo" + missing + "s.a"}},
		{"計算した値", "react.UseMemo(func() int { return q }, react.Deps{q / 2})", nil},
		{"変わらない値", "_, set := react.UseState(0)\n_, dispatch := react.UseReducer(r, 0)\nref := react.UseRef(0)\nnode := react.UseNodeRef()\nreact.UseEffect(func() func() { set.Set(ref.Current); dispatch(1); node.Focus(); return nil }, react.Deps{})", nil},
		{"状態", "n, _ := react.UseState(0)\nreact.UseEffect(func() func() { f(n); return nil }, react.Deps{})", []string{"a.go:5:53: UseEffect" + missing + "n"}},
		{"中の変数", "react.UseEffect(func() func() { n := 1; f(n); return func() { f(n) } }, react.Deps{})", nil},
		{"パッケージの変数", "react.UseEffect(func() func() { f(global); return nil }, react.Deps{})", nil},
		{"構造体のフィールド名", "react.UseEffect(func() func() { f(T{q: 1}); return nil }, react.Deps{})", nil},
		{"構造体の値", "react.UseEffect(func() func() { f(T{a: q}); return nil }, react.Deps{})", []string{"a.go:4:59: UseEffect" + missing + "q"}},
		{"mapのキー", "react.UseEffect(func() func() { f(map[string]int{q: 1}); return nil }, react.Deps{})", []string{"a.go:4:72: UseEffect" + missing + "q"}},
		{"毎回動かす", "react.UseEffect(func() func() { f(q); return nil }, nil)", nil},
		{"関数が変数", "react.UseEffect(q, react.Deps{})", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			wantFound(t, plain+"func page(q string, s S) react.Node {\n"+c.body+"\nreturn nil }\nvar global = 1", c.want...)
		})
	}
}
