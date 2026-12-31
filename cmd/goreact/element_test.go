package main

import (
	"strings"
	"testing"
)

func wantSuffix(t *testing.T, src, want string) {
	t.Helper()
	got, err := checkSource("a.go", []byte("package p\n"+plain+src))
	if err != nil || !strings.HasSuffix(strings.Join(got, "\n"), want) || len(got) != min(len(want), 1) {
		t.Errorf("%s\ngot  %q, %v\nwant %q", src, got, err, want)
	}
}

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
			wantSuffix(t, "var x = react.CreateElement(\""+c.tag+"\", react.Props{"+c.props+"})", c.want)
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
			wantSuffix(t, `var x = react.CreateElement("`+c.tag+`", nil, `+c.child+")", c.want)
		}
	})
	t.Run("tag", func(t *testing.T) {
		for _, c := range []struct{ src, want string }{
			{`tag.Label(react.Props{"for": "a"}, "b")`, "invalid prop for on <label>. Did you mean htmlFor?"},
			{`tag.Label(Props{"for": "a"})`, "invalid prop for on <label>. Did you mean htmlFor?"},
			{`tag.Input(react.Props{"value": v})`, "value without onChange makes <input> read-only. Add onChange or use defaultValue"},
			{`tag.P(tag.Div())`, "<div> cannot be a child of <p>"},
			{`tag.P(react.Props{}, tag.Div().Key(1))`, "<div> cannot be a child of <p>"},
			{`tag.P(react.CreateElement("div", nil))`, "<div> cannot be a child of <p>"},
			{`react.CreateElement("p", nil, tag.Div())`, "<div> cannot be a child of <p>"},
			{`tag.Table("a")`, "text cannot be a child of <table>"},
			{`tag.Br("a")`, "<br> cannot have children"},
			{`tag.Br([]react.Node{x})`, "<br> cannot have children"},
			{`tag.Br(p, x)`, "<br> cannot have children"},
			{`tag.Br()`, ""},
			{`tag.Br(p)`, ""},
			{`tag.Input(f())`, ""},
			{`tag.Ul(tag.Li("a"))`, ""},
			{`tag.Input(tag.InputProps{Value: v})`, "value without onChange makes <input> read-only. Add onChange or use defaultValue"},
			{`tag.Input(tag.InputProps{Value: v, ReadOnly: false})`, "value without onChange makes <input> read-only. Add onChange or use defaultValue"},
			{`tag.Input(tag.InputProps{Value: v, Attrs: react.Props{"onclick": f}, OnChange: f})`, "invalid prop onclick on <input>. Did you mean onClick?"},
			{`tag.Input(tag.InputProps{Attrs: react.Props{"value": nil}, Value: v})`, "value without onChange makes <input> read-only. Add onChange or use defaultValue"},
			{`tag.P(tag.PProps{Style: react.Props{"background-color": c}})`, "unsupported style property background-color. Did you mean backgroundColor?"},
			{`tag.P(tag.PProps{ID: "a"}, tag.Div())`, "<div> cannot be a child of <p>"},
			{`tag.Div(tag.ButtonProps{})`, "ButtonProps passed to <div>. Use DivProps"},
			{`tag.Div(&tag.ButtonProps{})`, "ButtonProps passed to <div>. Use DivProps"},
			{`tag.Input(&tag.InputProps{Value: v})`, "value without onChange makes <input> read-only. Add onChange or use defaultValue"},
			{`tag.Img(tag.ImgProps{Attrs: react.Props{"src": ""}})`, "empty string passed to src on <img>. Pass nil instead"},
			{`tag.Input(tag.InputProps{Type: "", Value: v})`, "value without onChange makes <input> read-only. Add onChange or use defaultValue"},
			{`tag.Div(tag.DivProps{Is: "", Attrs: react.Props{"onclick": f}})`, "invalid prop onclick on <div>. Did you mean onClick?"},
			{`tag.Img(tag.ImgProps{Src: ""})`, ""},
			{`tag.Link(tag.LinkProps{Href: ""})`, ""},
			{`tag.Input(tag.InputProps{Checked: c, DefaultChecked: false, OnChange: f})`, ""},
			{`tag.Input(tag.InputProps{Value: v, OnChange: f})`, ""},
			{`tag.Input(tag.InputProps{Value: v, Attrs: attrs})`, ""},
			{`tag.Input(tag.InputProps{Value: v, HTMLAttributes: common})`, ""},
			{`tag.Input(tag.InputProps{common, v})`, ""},
			{`tag.Label(tag.LabelProps{Key: 1, ID: "a", HtmlFor: "b", AriaLabel: "c", TabIndex: 0})`, ""},
			{`tag.Div(tag.HTMLAttributes{ID: "a"})`, ""},
		} {
			wantSuffix(t, "import \""+tagPath+"\"\nvar x = "+c.src, c.want)
		}
	})
}
