package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"slices"
	"strings"
	"sync"
)

//go:embed react.json
var reactJSON []byte

type rules struct {
	Names                     map[string]string
	Booleans, Empty, Readonly []string
	Nesting                   map[string]string
}

var readRules = sync.OnceValue(func() (r rules) {
	if err := json.Unmarshal(reactJSON, &r); err != nil {
		panic(err)
	}
	return r
})

var hyphen = regexp.MustCompile(`-(.)`)

type props struct {
	values map[string]ast.Expr
	open   bool
}

func checkElement(call *ast.CallExpr, react string) (found []mistake) {
	if len(call.Args) < 2 {
		return nil
	}
	tag := readString(call.Args[0])
	if tag == "" || strings.Contains(tag, "-") {
		return nil
	}
	report := func(at ast.Node, format string, args ...any) {
		found = append(found, mistake{at.Pos(), fmt.Sprintf(format, args...)})
	}
	r := readRules()
	p := readProps(call.Args[1])
	if p.values["is"] == nil {
		for name, v := range p.values {
			key := v.(*ast.KeyValueExpr)
			if want := r.Names[strings.ToLower(name)]; want != "" && want != name {
				report(key, "%s の %s は %s の間違いです", tag, name, want)
			}
			lit, ok := key.Value.(*ast.BasicLit)
			value := readString(key.Value)
			switch {
			case name == "style":
				found = append(found, checkStyle(key.Value)...)
			case !ok || lit.Kind != token.STRING:
			case slices.Contains(r.Booleans, name) && (value == "true" || value == "false"):
				report(key, "%s の %s には、文字列の %q でなく、真偽値の %s を渡します", tag, name, value, value)
			case value == "" && (name == "src" || name == "href" && tag != "a"):
				report(key, "%s の %s が空です。値がないときは nil を渡します", tag, name)
			}
		}
	}
	for _, m := range checkInput(tag, p) {
		report(p.values[m.name], "%s", m.text)
	}
	for _, child := range call.Args[2:] {
		if slices.Contains(r.Empty, tag) {
			report(child, "%s には子を置けません", tag)
			continue
		}
		name := ""
		if lit, ok := child.(*ast.BasicLit); ok && lit.Value != `""` {
			name = "#text"
		}
		if c := findElement(child); c != nil && len(c.Args) > 0 && findName(c.Fun, react) == "CreateElement" {
			name = readString(c.Args[0])
		}
		if name == "" || !slices.Contains(strings.Fields(r.Nesting[tag]), name) {
			continue
		}
		if name == "#text" {
			name = "文字"
		}
		report(child, "%s は %s のすぐ下に置けません", name, tag)
	}
	return found
}

func readProps(e ast.Expr) props {
	p := props{values: map[string]ast.Expr{}}
	lit, ok := e.(*ast.CompositeLit)
	if !ok {
		p.open = true
		return p
	}
	for _, e := range lit.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if name := ""; ok {
			name = readString(kv.Key)
			if name != "" {
				p.values[name] = kv
				continue
			}
		}
		p.open = true
	}
	return p
}

func checkStyle(value ast.Expr) (found []mistake) {
	if readString(value) != "" {
		return []mistake{{value.Pos(), "style には、文字列でなく Props を渡します"}}
	}
	for name, v := range readProps(value).values {
		kv := v.(*ast.KeyValueExpr)
		if strings.HasPrefix(name, "--") {
			continue
		}
		if strings.Contains(name, "-") {
			want := hyphen.ReplaceAllStringFunc(strings.Replace(name, "-ms-", "ms-", 1), func(s string) string { return strings.ToUpper(s[1:]) })
			found = append(found, mistake{kv.Pos(), fmt.Sprintf("style の %s は %s の間違いです", name, want)})
		}
		if s := readString(kv.Value); strings.HasSuffix(strings.TrimSpace(s), ";") {
			found = append(found, mistake{kv.Pos(), fmt.Sprintf("style の %s の値に、セミコロンは要りません", name)})
		}
	}
	return found
}

type inputMistake struct{ name, text string }

func checkInput(tag string, p props) (found []inputMistake) {
	if p.open || tag != "input" && tag != "textarea" && tag != "select" {
		return nil
	}
	has := func(names ...string) bool {
		return slices.ContainsFunc(names, func(name string) bool {
			kv, ok := p.values[name].(*ast.KeyValueExpr)
			if !ok {
				return false
			}
			id, ok := kv.Value.(*ast.Ident)
			return !ok || id.Name != "nil"
		})
	}
	unknown := false
	if kv, ok := p.values["type"].(*ast.KeyValueExpr); ok {
		kind := readString(kv.Value)
		unknown = kind == "" || slices.Contains(readRules().Readonly, kind)
	}
	if has("value") && !unknown && !has("onChange", "onInput", "readOnly", "disabled") {
		found = append(found, inputMistake{"value", tag + " に value だけを渡すと、入力できなくなります。onChange を加えるか、defaultValue を使います"})
	}
	if has("checked") && !has("onChange", "readOnly", "disabled") {
		found = append(found, inputMistake{"checked", tag + " に checked だけを渡すと、切り替えられなくなります。onChange を加えるか、defaultChecked を使います"})
	}
	if has("value") && has("defaultValue") {
		found = append(found, inputMistake{"defaultValue", tag + " の value と defaultValue は、どちらか1つにします"})
	}
	if has("checked") && has("defaultChecked") {
		found = append(found, inputMistake{"defaultChecked", tag + " の checked と defaultChecked は、どちらか1つにします"})
	}
	return found
}

func findElement(e ast.Expr) *ast.CallExpr {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return nil
	}
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Key" {
		if inner, ok := sel.X.(*ast.CallExpr); ok {
			return inner
		}
	}
	return call
}
