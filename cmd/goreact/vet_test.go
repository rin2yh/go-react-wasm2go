package main

import (
	"slices"
	"testing"
)

func Test_checkSource(t *testing.T) {
	const plain = `import "` + reactPath + `"`
	for _, c := range []struct {
		name, imports, src string
		want               []string
	}{
		{"イベント", plain, `react.CreateElement("button", react.Props{"onclick": f})`, []string{"a.go:3:51: button の onclick は onClick の間違いです"}},
		{"HTMLでの名前", plain, `react.CreateElement("label", react.Props{"class": "a", "for": "b"})`, []string{"a.go:3:50: label の class は className の間違いです", "a.go:3:64: label の for は htmlFor の間違いです"}},
		{"大文字と小文字", plain, `react.CreateElement("a", react.Props{"TabIndex": 1})`, []string{"a.go:3:46: a の TabIndex は tabIndex の間違いです"}},
		{"aria", plain, `react.CreateElement("a", react.Props{"ariaLabel": "a", "aria-Label": "b"})`, []string{"a.go:3:46: a の ariaLabel は aria-label の間違いです", "a.go:3:64: a の aria-Label は aria-label の間違いです"}},
		{"innerHTML", plain, `react.CreateElement("a", react.Props{"innerHTML": "a"})`, []string{"a.go:3:46: a の innerHTML は dangerouslySetInnerHTML の間違いです"}},
		{"map", plain, `react.CreateElement("a", map[string]any{"class": "a"})`, []string{"a.go:3:49: a の class は className の間違いです"}},
		{"子の中", plain, `react.CreateElement(page, nil, react.CreateElement("a", react.Props{"class": "a"}))`, []string{"a.go:3:77: a の class は className の間違いです"}},
		{"別名で読み込む", `import r "` + reactPath + `"`, `r.CreateElement("a", r.Props{"class": "a"})`, []string{"a.go:3:38: a の class は className の間違いです"}},
		{"名前なしで使う", `import . "` + reactPath + `"`, `CreateElement("a", Props{"class": "a"})`, []string{"a.go:3:34: a の class は className の間違いです"}},
		{"正しい名前", plain, `react.CreateElement("a", react.Props{"key": 1, "className": "a", "onClick": f, "aria-label": "a", "onDoubleClick": f})`, nil},
		{"独自の名前", plain, `react.CreateElement("a", react.Props{"data-id": 1, "myattr": "a"})`, nil},
		{"styleの中", plain, `react.CreateElement("a", react.Props{"style": react.Props{"class": "a"}})`, nil},
		{"コンポーネント", plain, `react.CreateElement(page, react.Props{"class": "a"})`, nil},
		{"カスタム要素", plain, `react.CreateElement("my-a", react.Props{"class": "a"})`, nil},
		{"変数のprops", plain, `react.CreateElement("a", props)`, nil},
		{"変数の名前", plain, `react.CreateElement("a", react.Props{name: "a"})`, nil},
		{"ほかの関数", plain, `react.Create("a", react.Props{"class": "a"})`, nil},
		{"ほかのreact", `import "example.com/react"`, `react.CreateElement("a", react.Props{"class": "a"})`, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := checkSource("a.go", []byte("package p\n"+c.imports+"\nvar x = "+c.src+"\n"))
			if err != nil || !slices.Equal(got, c.want) {
				t.Errorf("got %q, %v\nwant %q", got, err, c.want)
			}
		})
	}
}
