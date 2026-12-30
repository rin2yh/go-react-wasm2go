package main

import (
	"strings"
	"testing"
)

func Test_checkElement(t *testing.T) {
	for _, c := range []struct{ name, tag, props, want string }{
		{"イベント", "button", `"onclick": f`, "button の onclick は onClick の間違いです"},
		{"HTMLでの名前", "label", `"for": "b"`, "label の for は htmlFor の間違いです"},
		{"大文字と小文字", "a", `"TabIndex": 1`, "a の TabIndex は tabIndex の間違いです"},
		{"aria", "a", `"ariaLabel": "a"`, "a の ariaLabel は aria-label の間違いです"},
		{"innerHTML", "a", `"innerHTML": "a"`, "a の innerHTML は dangerouslySetInnerHTML の間違いです"},
		{"真偽値に文字列", "button", `"disabled": "false"`, `button の disabled には、文字列の "false" でなく、真偽値の false を渡します`},
		{"空のsrc", "img", `"src": ""`, "img の src が空です。値がないときは nil を渡します"},
		{"空のhref", "link", `"href": ""`, "link の href が空です。値がないときは nil を渡します"},
		{"styleが文字列", "p", `"style": "color:red"`, "style には、文字列でなく Props を渡します"},
		{"styleの名前", "p", `"style": Props{"background-color": c}`, "style の background-color は backgroundColor の間違いです"},
		{"styleの値", "p", `"style": Props{"color": "red;"}`, "style の color の値に、セミコロンは要りません"},
		{"valueだけ", "input", `"value": v`, "input に value だけを渡すと、入力できなくなります。onChange を加えるか、defaultValue を使います"},
		{"checkedだけ", "input", `"type": "checkbox", "checked": v`, "input に checked だけを渡すと、切り替えられなくなります。onChange を加えるか、defaultChecked を使います"},
		{"valueとdefaultValue", "textarea", `"onChange": f, "value": v, "defaultValue": v`, "textarea の value と defaultValue は、どちらか1つにします"},
		{"checkedとdefaultChecked", "input", `"onChange": f, "checked": v, "defaultChecked": v`, "input の checked と defaultChecked は、どちらか1つにします"},
		{"正しい名前", "a", `"key": 1, "className": "a", "onClick": f, "aria-label": "a", "href": "", "hidden": false`, ""},
		{"独自の名前", "a", `"data-id": 1, "myattr": ""`, ""},
		{"正しいstyle", "p", `"style": Props{"--my-color": "a", "color": "red", "class": 1}`, ""},
		{"valueとonChange", "select", `"value": v, "onChange": f`, ""},
		{"valueがnil", "input", `"value": nil`, ""},
		{"ボタンのvalue", "input", `"type": "submit", "value": "送る"`, ""},
		{"種類が変数", "input", `"type": kind, "value": v`, ""},
		{"名前が変数", "input", `name: f, "value": v`, ""},
		{"inputでないvalue", "li", `"value": 1`, ""},
		{"カスタム要素", "my-a", `"class": "a"`, ""},
		{"is", "a", `"is": "my-a", "class": "a"`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := plain + "var x = react.CreateElement(\"" + c.tag + "\", react.Props{" + c.props + "})"
			got, err := checkSource("a.go", []byte("package p\n"+src))
			if err != nil || !strings.HasSuffix(strings.Join(got, "\n"), c.want) || len(got) != min(len(c.want), 1) {
				t.Errorf("got %q, %v\nwant %q", got, err, c.want)
			}
		})
	}
	t.Run("子", func(t *testing.T) {
		for _, c := range []struct{ tag, child, want string }{
			{"p", `react.CreateElement("div", nil)`, "div は p のすぐ下に置けません"},
			{"ul", `react.CreateElement("tr", nil).Key(1)`, "tr は ul のすぐ下に置けません"},
			{"table", `"a"`, "文字 は table のすぐ下に置けません"},
			{"br", `x`, "br には子を置けません"},
			{"p", `react.CreateElement("span", nil)`, ""},
			{"p", `react.CreateElement(page, nil)`, ""},
			{"table", `""`, ""},
			{"p", `f("div")`, ""},
			{"p", `x`, ""},
		} {
			got, err := checkSource("a.go", []byte("package p\n"+plain+`var x = react.CreateElement("`+c.tag+`", nil, `+c.child+")"))
			if err != nil || !strings.HasSuffix(strings.Join(got, "\n"), c.want) || len(got) != min(len(c.want), 1) {
				t.Errorf("%s, %s\ngot %q, %v\nwant %q", c.tag, c.child, got, err, c.want)
			}
		}
	})
}
