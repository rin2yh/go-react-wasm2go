package main

import (
	"cmp"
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

//go:embed fields.json
var fieldsJSON []byte

var readFields = sync.OnceValue(func() (f map[string][2]string) {
	if err := json.Unmarshal(fieldsJSON, &f); err != nil {
		panic(err)
	}
	return f
})

var hyphen = regexp.MustCompile(`-(.)`)

type props struct {
	name   string
	values map[string]*ast.KeyValueExpr
	open   bool
}

type element struct {
	tag      string
	props    props
	children []ast.Expr
}

func readElement(call *ast.CallExpr, react, tag string) (e element, ok bool) {
	if findName(call.Fun, react) == "CreateElement" && len(call.Args) > 1 {
		return element{readString(call.Args[0]), readProps(call.Args[1]), call.Args[2:]}, true
	}
	name := findName(call.Fun, tag)
	if name == "" {
		return element{}, false
	}
	e = element{tag: strings.ToLower(name), children: call.Args}
	if len(call.Args) > 0 && !isNode(call.Args[0], react, tag) {
		e.props, e.children = readTyped(call.Args[0], tag), call.Args[1:]
	}
	return e, true
}

func isNode(e ast.Expr, react, tag string) bool {
	switch x := e.(type) {
	case *ast.BasicLit:
		return true
	case *ast.CompositeLit:
		_, ok := x.Type.(*ast.ArrayType)
		return ok
	case *ast.CallExpr:
		_, ok := readElement(findElement(x), react, tag)
		return ok
	}
	return false
}

func checkElement(call *ast.CallExpr, react, tagName string) (found []mistake) {
	e, ok := readElement(call, react, tagName)
	tag, p := e.tag, e.props
	if !ok || tag == "" || strings.Contains(tag, "-") {
		return nil
	}
	report := func(at ast.Node, format string, args ...any) {
		found = append(found, mistake{at.Pos(), fmt.Sprintf(format, args...)})
	}
	if p.name != "" && p.name != "HTMLAttributes" && !strings.EqualFold(p.name, tag+"Props") {
		report(call, "%s passed to <%s>. Use %sProps", p.name, tag, strings.ToUpper(tag[:1])+tag[1:])
	}
	r := readRules()
	if p.values["is"] == nil {
		for name, key := range p.values {
			if want := r.Names[strings.ToLower(name)]; want != "" && want != name {
				report(key, "invalid prop %s on <%s>. Did you mean %s?", name, tag, want)
			}
			lit, ok := key.Value.(*ast.BasicLit)
			value := readString(key.Value)
			switch {
			case name == "style":
				found = append(found, checkStyle(key.Value)...)
			case !ok || lit.Kind != token.STRING:
			case slices.Contains(r.Booleans, name) && (value == "true" || value == "false"):
				report(key, "received the string %q for the boolean prop %s on <%s>. Did you mean %s?", value, name, tag, value)
			case value == "" && (name == "src" || name == "href" && tag != "a"):
				report(key, "empty string passed to %s on <%s>. Pass nil instead", name, tag)
			}
		}
	}
	found = append(found, checkInput(tag, p)...)
	for _, child := range e.children {
		if slices.Contains(r.Empty, tag) {
			report(child, "<%s> cannot have children", tag)
			continue
		}
		name, shown := "", ""
		if lit, ok := child.(*ast.BasicLit); ok && lit.Value != `""` {
			name, shown = "#text", "text"
		}
		if c := findElement(child); c != nil {
			if inner, ok := readElement(c, react, tagName); ok {
				name, shown = inner.tag, "<"+inner.tag+">"
			}
		}
		if slices.Contains(strings.Fields(r.Nesting[tag]), name) {
			report(child, "%s cannot be a child of <%s>", shown, tag)
		}
	}
	return found
}

func readProps(e ast.Expr) props {
	p := props{values: map[string]*ast.KeyValueExpr{}}
	lit, ok := e.(*ast.CompositeLit)
	if !ok {
		p.open = true
		return p
	}
	for _, e := range lit.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok && readString(kv.Key) != "" {
			p.values[readString(kv.Key)] = kv
		} else {
			p.open = true
		}
	}
	return p
}

func readTyped(e ast.Expr, tag string) props {
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
		e = u.X
	}
	lit, _ := e.(*ast.CompositeLit)
	if lit == nil || findName(lit.Type, tag) == "" {
		return readProps(e)
	}
	p := props{values: map[string]*ast.KeyValueExpr{}, name: findName(lit.Type, tag)}
	for _, e := range lit.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if !ok {
			p.open = true
			continue
		}
		field, ok := kv.Key.(*ast.Ident)
		switch {
		case !ok || field.Name == "HTMLAttributes":
			p.open = true
		case field.Name == "Attrs":
			attrs := readProps(kv.Value)
			p.open = p.open || attrs.open
			for name, value := range attrs.values {
				if p.values[name] == nil {
					p.values[name] = value
				}
			}
		default:
			known := readFields()[field.Name]
			id, _ := kv.Value.(*ast.Ident)
			text, _ := kv.Value.(*ast.BasicLit)
			if known[1] == "bool" && id != nil && id.Name == "false" || known[1] == "string" && text != nil && text.Value == `""` {
				continue
			}
			p.values[cmp.Or(known[0], field.Name)] = kv
		}
	}
	return p
}

func checkStyle(value ast.Expr) (found []mistake) {
	if readString(value) != "" {
		return []mistake{{value.Pos(), "style must be Props, not a string"}}
	}
	for name, kv := range readProps(value).values {
		if strings.HasPrefix(name, "--") {
			continue
		}
		if strings.Contains(name, "-") {
			want := hyphen.ReplaceAllStringFunc(strings.Replace(name, "-ms-", "ms-", 1), func(s string) string { return strings.ToUpper(s[1:]) })
			found = append(found, mistake{kv.Pos(), fmt.Sprintf("unsupported style property %s. Did you mean %s?", name, want)})
		}
		if s := readString(kv.Value); strings.HasSuffix(strings.TrimSpace(s), ";") {
			found = append(found, mistake{kv.Pos(), fmt.Sprintf("value of style property %s must not end with a semicolon", name)})
		}
	}
	return found
}

func checkInput(tag string, p props) (found []mistake) {
	if p.open || tag != "input" && tag != "textarea" && tag != "select" {
		return nil
	}
	report := func(name, format string) {
		found = append(found, mistake{p.values[name].Pos(), fmt.Sprintf(format, tag)})
	}
	has := func(name string, off ...string) bool {
		kv := p.values[name]
		if kv == nil {
			return false
		}
		id, ok := kv.Value.(*ast.Ident)
		return !ok || id.Name != "nil" && !slices.Contains(off, id.Name)
	}
	handled := func(names ...string) bool {
		return slices.ContainsFunc(names, func(name string) bool { return has(name, "false") })
	}
	unknown := false
	if kv := p.values["type"]; kv != nil {
		kind := readString(kv.Value)
		unknown = kind == "" || slices.Contains(readRules().Readonly, kind)
	}
	if has("value") && !unknown && !handled("onChange", "onInput", "readOnly", "disabled") {
		report("value", "value without onChange makes <%s> read-only. Add onChange or use defaultValue")
	}
	if has("checked") && !handled("onChange", "readOnly", "disabled") {
		report("checked", "checked without onChange makes <%s> read-only. Add onChange or use defaultChecked")
	}
	if has("value") && has("defaultValue") {
		report("defaultValue", "<%s> has both value and defaultValue. Use only one")
	}
	if has("checked") && has("defaultChecked") {
		report("defaultChecked", "<%s> has both checked and defaultChecked. Use only one")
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
