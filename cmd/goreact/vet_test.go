package main

import (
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
		{"explicit types", plain + `var x = react.CreateElement[string, react.Props]("a", react.Props{"class": "a"})`, []string{"a.go:3:67: invalid prop class on <a>" + wrong}},
		{"silence one line", plain + `var x = react.CreateElement("a", react.Props{"class": "a"}) //nolint:goreact // reason`, nil},
		{"other function", plain + `var x = react.Create("a", react.Props{"class": "a"})`, nil},
		{"another react", "import \"example.com/react\"\n" + `var x = react.CreateElement("a", react.Props{"class": "a"})`, nil},
		{"variable with the same name", plain + `func f(react T) { react.CreateElement("a", Props{"class": "a"}) }`, nil},
	} {
		t.Run(c.name, func(t *testing.T) { wantFound(t, c.src, c.want...) })
	}
}
