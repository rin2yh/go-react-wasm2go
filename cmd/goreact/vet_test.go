package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const plain = "import \"" + reactPath + "\"\n"

func wantFound(t *testing.T, src string, want ...string) {
	t.Helper()
	got, err := checkSource("a.go", []byte("package p\n"+src))
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("%s\ngot  %q, %v\nwant %q", src, got, err, want)
	}
}

func Test_checkSource(t *testing.T) {
	const wrong = ". Did you mean className?"
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{"inside children", plain + `var x = react.CreateElement(page, nil, react.CreateElement("a", react.Props{"class": "a"}))`, []string{"a.go:3:77: invalid prop class on <a>" + wrong}},
		{"sorted from the top", plain + `var x = react.CreateElement("a", react.Props{"class": "a"}, react.CreateElement("b", react.Props{"class": "a"}))`, []string{"a.go:3:46: invalid prop class on <a>" + wrong, "a.go:3:98: invalid prop class on <b>" + wrong}},
		{"import with an alias", `import r "` + reactPath + "\"\n" + `var x = r.CreateElement("a", r.Props{"class": "a"})`, []string{"a.go:3:38: invalid prop class on <a>" + wrong}},
		{"dot import", `import . "` + reactPath + "\"\n" + `var x = CreateElement("a", Props{"class": "a"})`, []string{"a.go:3:34: invalid prop class on <a>" + wrong}},
		{"only tag", "import \"" + tagPath + "\"\n" + `var x = tag.Table("a")`, []string{"a.go:3:19: text cannot be a child of <table>"}},
		{"tag with an alias", "import h \"" + tagPath + "\"\n" + `var x = h.Table("a")`, []string{"a.go:3:17: text cannot be a child of <table>"}},
		{"dot import of tag", "import . \"" + tagPath + "\"\n" + `var x = Table("a")`, nil},
		{"explicit types", plain + `var x = react.CreateElement[string, react.Props]("a", react.Props{"class": "a"})`, []string{"a.go:3:67: invalid prop class on <a>" + wrong}},
		{"silence one line", plain + `var x = react.CreateElement("a", react.Props{"class": "a"}) //nolint:goreact // reason`, nil},
		{"other function", plain + `var x = react.Create("a", react.Props{"class": "a"})`, nil},
		{"another react", "import \"example.com/react\"\n" + `var x = react.CreateElement("a", react.Props{"class": "a"})`, nil},
		{"variable with the same name", plain + `func f(react T) { react.CreateElement("a", Props{"class": "a"}) }`, nil},
	} {
		t.Run(c.name, func(t *testing.T) { wantFound(t, c.src, c.want...) })
	}
}

func Test_checkPackages(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	for name, text := range map[string]string{
		"go.mod":    "module a\ngo 1.27\nrequire github.com/rin2yh/go-react-wasm2go v0.0.0\nreplace github.com/rin2yh/go-react-wasm2go => " + root,
		"a/main.go": "package main\n" + plain + `var x = react.CreateElement("a", react.Props{"class": "a"})` + "\nfunc main() {}",
		"b/main.go": "package main\n" + plain + `var x = react.CreateElement("b", react.Props{"class": "a"})` + "\nfunc main() {}",
		"c/main.go": "package main\nimport \"" + tagPath + "\"\nimport _ \"" + reactPath + "\"\nvar x = tag.Table(1)\nfunc main() {}",
	} {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const a, b = "a/main.go:3:46: invalid prop class on <a>. Did you mean className?", "b/main.go:3:46: invalid prop class on <b>. Did you mean className?"
	const table = "c/main.go:4:19: text cannot be a child of <table>"
	for _, c := range []struct{ pkgs, want []string }{
		{[]string{"./a"}, []string{a}},
		{[]string{"./a", "./b"}, []string{a, b}},
		{[]string{"./..."}, []string{a, b, table}},
		{[]string{"b/main.go"}, []string{b}},
	} {
		got, err := checkPackages(c.pkgs...)
		slices.Sort(got)
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%q\ngot  %q, %v\nwant %q", c.pkgs, got, err, c.want)
		}
	}
}
