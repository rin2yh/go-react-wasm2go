//go:build js && wasm

package tag

import (
	_ "embed"
	"regexp"
	"strings"
	"testing"

	"github.com/rin2yh/go-react-wasm2go/browser"
	"github.com/rin2yh/go-react-wasm2go/internal/page"
	"github.com/rin2yh/go-react-wasm2go/react"
)

//go:embed tag.go
var source string

func Test_define(t *testing.T) {
	x := define("x-y")
	for _, c := range []struct {
		name string
		node react.Node
		want string
	}{
		{"引数なし", x(), `<x-y></x-y>`},
		{"propsだけ", x(react.Props{"id": "a"}), `<x-y id="a"></x-y>`},
		{"propsと子", x(react.Props{"id": "a"}, "b", 1), `<x-y id="a">b1</x-y>`},
		{"mapのpropsと子", x(map[string]any{"id": "a"}, "b"), `<x-y id="a">b</x-y>`},
		{"子だけ", x("b", 1), `<x-y>b1</x-y>`},
		{"最初の子がnil", x(nil, "b"), `<x-y>b</x-y>`},
		{"子のスライス", x([]react.Node{x("a").Key(1), x(react.Props{"key": 2}, "b")}), `<x-y><x-y>a</x-y><x-y>b</x-y></x-y>`},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := page.Mount(t, browser.Mount, c.node)
			page.Want(t, p.Root.Get("innerHTML").String(), c.want)
		})
	}
	t.Run("変数の名前とタグが揃う", func(t *testing.T) {
		tags := regexp.MustCompile(`(\w+) += define\("(.*)"\)`).FindAllStringSubmatch(source, -1)
		page.Want(t, len(tags), 112)
		for _, m := range tags {
			page.Want(t, m[2], strings.ToLower(m[1]))
		}
	})
}
