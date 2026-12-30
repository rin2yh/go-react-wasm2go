package main

import (
	"strings"
	"testing"
)

func Test_checkElement(t *testing.T) {
	for _, c := range []struct{ name, tag, props, want string }{
		{"イベント", "button", `"onclick": f`, "invalid prop onclick on <button>. Did you mean onClick?"},
		{"HTMLでの名前", "label", `"for": "b"`, "invalid prop for on <label>. Did you mean htmlFor?"},
		{"大文字と小文字", "a", `"TabIndex": 1`, "invalid prop TabIndex on <a>. Did you mean tabIndex?"},
		{"aria", "a", `"ariaLabel": "a"`, "invalid prop ariaLabel on <a>. Did you mean aria-label?"},
		{"innerHTML", "a", `"innerHTML": "a"`, "invalid prop innerHTML on <a>. Did you mean dangerouslySetInnerHTML?"},
		{"真偽値に文字列", "button", `"disabled": "false"`, `received the string "false" for the boolean prop disabled on <button>. Did you mean false?`},
		{"空のsrc", "img", `"src": ""`, "empty string passed to src on <img>. Pass nil instead"},
		{"空のhref", "link", `"href": ""`, "empty string passed to href on <link>. Pass nil instead"},
		{"styleが文字列", "p", `"style": "color:red"`, "style must be Props, not a string"},
		{"styleの名前", "p", `"style": Props{"background-color": c}`, "unsupported style property background-color. Did you mean backgroundColor?"},
		{"styleの値", "p", `"style": Props{"color": "red;"}`, "value of style property color must not end with a semicolon"},
		{"valueだけ", "input", `"value": v`, "value without onChange makes <input> read-only. Add onChange or use defaultValue"},
		{"checkedだけ", "input", `"type": "checkbox", "checked": v`, "checked without onChange makes <input> read-only. Add onChange or use defaultChecked"},
		{"valueとdefaultValue", "textarea", `"onChange": f, "value": v, "defaultValue": v`, "<textarea> has both value and defaultValue. Use only one"},
		{"checkedとdefaultChecked", "input", `"onChange": f, "checked": v, "defaultChecked": v`, "<input> has both checked and defaultChecked. Use only one"},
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
			{"p", `react.CreateElement("div", nil)`, "<div> cannot be a child of <p>"},
			{"ul", `react.CreateElement("tr", nil).Key(1)`, "<tr> cannot be a child of <ul>"},
			{"table", `"a"`, "text cannot be a child of <table>"},
			{"br", `x`, "<br> cannot have children"},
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
