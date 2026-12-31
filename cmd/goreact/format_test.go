package main

import (
	"bytes"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const imports = "package p\n\nimport (\n\t\"" + reactPath + "\"\n\t\"" + tagPath + "\"\n)\n\n"

func Test_formatSource(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"stays on one line", "var x = tag.Div(Props{}, a, b)\n", "var x = tag.Div(Props{}, a, b)\n"},
		{"closing parenthesis on its own line", "var x = tag.Div(Props{},\n\ta, b)\n", "var x = tag.Div(\n\tProps{},\n\ta,\n\tb,\n)\n"},
		{"breaks from the first child", "var x = tag.Div(a,\n\tb)\n", "var x = tag.Div(\n\ta,\n\tb,\n)\n"},
		{"splits the parent when a child spans lines", "var x = tag.Ul(tag.Li(a,\n\tb).Key(1))\n", "var x = tag.Ul(\n\ttag.Li(\n\t\ta,\n\t\tb,\n\t).Key(1),\n)\n"},
		{"props on their own line", "var x = tag.Div(react.Props{},\n\ta,\n)\n", "var x = tag.Div(\n\treact.Props{},\n\ta,\n)\n"},
		{"props of a tag on their own line", "var x = tag.Div(tag.DivProps{},\n\ta,\n)\n", "var x = tag.Div(\n\ttag.DivProps{},\n\ta,\n)\n"},
		{"only props go back to one line", "var x = tag.Div(\n\tmap[string]any{},\n)\n", "var x = tag.Div(map[string]any{})\n"},
		{"no arguments", "var x = tag.Br()\n", "var x = tag.Br()\n"},
		{"a handler in the props spans lines", "var x = tag.B(Props{\"f\": func() {\n\tg()\n}}, a)\n", "var x = tag.B(\n\tProps{\"f\": func() {\n\t\tg()\n\t}},\n\ta,\n)\n"},
		{"one prop per line once broken", "var x = tag.B(tag.BProps{ID: a,\n\tRole: b})\n", "var x = tag.B(tag.BProps{\n\tID:   a,\n\tRole: b,\n})\n"},
		{"splits the parent when the props of a child span lines", "var x = tag.P(tag.B(tag.BProps{\n\tID:   a,\n\tRole: b,\n}))\n", "var x = tag.P(\n\ttag.B(tag.BProps{\n\t\tID:   a,\n\t\tRole: b,\n\t}),\n)\n"},
		{"splits every level that has an element inside", "var x = tag.Div(tag.Div(tag.Button(tag.ButtonProps{ID: a, OnClick: f}, b)))\n", "var x = tag.Div(\n\ttag.Div(\n\t\ttag.Button(tag.ButtonProps{ID: a, OnClick: f}, b),\n\t),\n)\n"},
		{"a child with a key", "var x = tag.Ul(tag.Li(a).Key(1))\n", "var x = tag.Ul(\n\ttag.Li(a).Key(1),\n)\n"},
		{"three props", "var x = tag.B(tag.BProps{ID: a, Role: b, Title: c}, d)\n", "var x = tag.B(\n\ttag.BProps{\n\t\tID:    a,\n\t\tRole:  b,\n\t\tTitle: c,\n\t},\n\td,\n)\n"},
		{"three props in a map", "var x = tag.B(map[string]any{\"a\": a, \"b\": b, \"c\": c})\n", "var x = tag.B(map[string]any{\n\t\"a\": a,\n\t\"b\": b,\n\t\"c\": c,\n})\n"},
		{"a map that is not props", "var x = map[string]any{\"a\": a, \"b\": b, \"c\": c}\n", "var x = map[string]any{\"a\": a, \"b\": b, \"c\": c}\n"},
		{"two props with a function", "var x = tag.B(tag.BProps{ID: a, OnClick: func() { f() }})\n", "var x = tag.B(tag.BProps{\n\tID:      a,\n\tOnClick: func() { f() },\n})\n"},
		{"one prop with a function", "var x = tag.B(tag.BProps{OnClick: func() { f() }}, a)\n", "var x = tag.B(tag.BProps{OnClick: func() { f() }}, a)\n"},
		{"props outside an element", "var x = tag.HTMLAttributes{ID: a, Role: b, Title: c}\n", "var x = tag.HTMLAttributes{\n\tID:    a,\n\tRole:  b,\n\tTitle: c,\n}\n"},
		{"a map as the value of a Provider", "var x = c.Provider(map[string]any{\"a\": a, \"b\": b, \"c\": c}, tag.B(d))\n", "var x = c.Provider(map[string]any{\"a\": a, \"b\": b, \"c\": c},\n\ttag.B(d),\n)\n"},
		{"long lines stay", "var x = tag.B(" + strings.Repeat("a", 200) + ")\n", "var x = tag.B(" + strings.Repeat("a", 200) + ")\n"},
		{"spread slice", "var x = tag.Ul(Props{},\n\titems...)\n", "var x = tag.Ul(\n\tProps{},\n\titems...,\n)\n"},
		{"keeps comments", "var x = tag.Div(a, // 1\n\tb /* 2 */, c)\n", "var x = tag.Div(\n\ta, // 1\n\tb /* 2 */, c,\n)\n"},
		{"CreateElement", "var x = react.CreateElement(\n\t\"g\",\n\tProps{},\n\ta)\n", "var x = react.CreateElement(\"g\",\n\tProps{},\n\ta,\n)\n"},
		{"Fragment", "var x = react.Fragment(a,\n\tb)\n", "var x = react.Fragment(\n\ta,\n\tb,\n)\n"},
		{"Provider", "var x = c.Provider(v,\n\ttag.B(a))\n", "var x = c.Provider(v,\n\ttag.B(a),\n)\n"},
		{"other functions are unchanged", "var x = f(a,\n\tb)\n", "var x = f(a,\n\tb)\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := c.src
			for range 2 {
				out, err := formatSource("a.go", []byte(imports+got))
				if err != nil {
					t.Fatal(err)
				}
				got = string(out[len(imports):])
				if got != c.want {
					t.Fatalf("got\n%s\nwant\n%s", got, c.want)
				}
				if again, err := format.Source(out); err != nil || !bytes.Equal(again, out) {
					t.Fatalf("gofmt changes it to\n%s, %v", again, err)
				}
			}
		})
	}
	t.Run("import with an alias", func(t *testing.T) {
		src := "package p\n\nimport h \"" + tagPath + "\"\n\nvar x = h.B(a,\n\tb)\n"
		out, err := formatSource("a.go", []byte(src))
		if want := "package p\n\nimport h \"" + tagPath + "\"\n\nvar x = h.B(\n\ta,\n\tb,\n)\n"; err != nil || string(out) != want {
			t.Fatalf("got %s, %v", out, err)
		}
	})
	t.Run("unrelated files and generated code are unchanged", func(t *testing.T) {
		for _, src := range []string{"package  p\n", "// Code generated by x. DO NOT EDIT.\n\n" + imports + "var x = tag.B(a,\n\tb)\n"} {
			if out, err := formatSource("a.go", []byte(src)); err != nil || string(out) != src {
				t.Fatalf("got %s, %v", out, err)
			}
		}
	})
	t.Run("syntax error", func(t *testing.T) {
		if _, err := formatSource("a.go", []byte("package p\nvar x = (")); err == nil {
			t.Fatal("no error")
		}
	})
}

func Test_formatAll(t *testing.T) {
	dir := t.TempDir()
	src, want := imports+"var x = tag.B(a,\n\tb)\n", imports+"var x = tag.B(\n\ta,\n\tb,\n)\n"
	files := map[string]string{"a.go": want, "sub/b.go": want, "e/e.go": want, "a.txt": src, "sub/node_modules/c.go": src, "sub/.git/d.go": src, "other/f.go": src}
	for name := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := formatAll(nil)([]string{filepath.Join(dir, "a.go"), filepath.Join(dir, "sub"), filepath.Join(dir, "e")}); err != nil {
		t.Fatal(err)
	}
	for name, want := range files {
		if got, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(got) != want {
			t.Errorf("%s: got %s, %v", name, got, err)
		}
	}
}
