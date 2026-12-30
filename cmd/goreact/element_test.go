package main

import (
	"strings"
	"testing"
)

func Test_checkElement(t *testing.T) {
	for _, c := range []struct{ name, tag, props, want string }{
		{"event", "button", `"onclick": f`, "invalid prop onclick on <button>. Did you mean onClick?"},
		{"name used in HTML", "label", `"for": "b"`, "invalid prop for on <label>. Did you mean htmlFor?"},
		{"letter case", "a", `"TabIndex": 1`, "invalid prop TabIndex on <a>. Did you mean tabIndex?"},
		{"aria", "a", `"ariaLabel": "a"`, "invalid prop ariaLabel on <a>. Did you mean aria-label?"},
		{"innerHTML", "a", `"innerHTML": "a"`, "invalid prop innerHTML on <a>. Did you mean dangerouslySetInnerHTML?"},
		{"string for a boolean", "button", `"disabled": "false"`, `received the string "false" for the boolean prop disabled on <button>. Did you mean false?`},
		{"empty src", "img", `"src": ""`, "empty string passed to src on <img>. Pass nil instead"},
		{"empty href", "link", `"href": ""`, "empty string passed to href on <link>. Pass nil instead"},
		{"string style", "p", `"style": "color:red"`, "style must be Props, not a string"},
		{"style name", "p", `"style": Props{"background-color": c}`, "unsupported style property background-color. Did you mean backgroundColor?"},
		{"style value", "p", `"style": Props{"color": "red;"}`, "value of style property color must not end with a semicolon"},
		{"only value", "input", `"value": v`, "value without onChange makes <input> read-only. Add onChange or use defaultValue"},
		{"readOnly is false", "input", `"value": v, "readOnly": false, "disabled": false`, "value without onChange makes <input> read-only. Add onChange or use defaultValue"},
		{"readOnly is true", "input", `"value": v, "readOnly": true`, ""},
		{"readOnly in a variable", "input", `"checked": false, "readOnly": busy`, ""},
		{"only checked", "input", `"type": "checkbox", "checked": v`, "checked without onChange makes <input> read-only. Add onChange or use defaultChecked"},
		{"value and defaultValue", "textarea", `"onChange": f, "value": v, "defaultValue": v`, "<textarea> has both value and defaultValue. Use only one"},
		{"checked and defaultChecked", "input", `"onChange": f, "checked": v, "defaultChecked": v`, "<input> has both checked and defaultChecked. Use only one"},
		{"correct names", "a", `"key": 1, "className": "a", "onClick": f, "aria-label": "a", "href": "", "hidden": false`, ""},
		{"custom name", "a", `"data-id": 1, "myattr": ""`, ""},
		{"correct style", "p", `"style": Props{"--my-color": "a", "color": "red", "class": 1}`, ""},
		{"value and onChange", "select", `"value": v, "onChange": f`, ""},
		{"nil value", "input", `"value": nil`, ""},
		{"value of a button", "input", `"type": "submit", "value": "Send"`, ""},
		{"type in a variable", "input", `"type": kind, "value": v`, ""},
		{"name in a variable", "input", `name: f, "value": v`, ""},
		{"value on something other than input", "li", `"value": 1`, ""},
		{"custom element", "my-a", `"class": "a"`, ""},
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
	t.Run("children", func(t *testing.T) {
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
