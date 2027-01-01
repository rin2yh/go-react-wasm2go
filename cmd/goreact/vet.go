package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	reactPath = "github.com/rin2yh/goreact/react"
	tagPath   = "github.com/rin2yh/goreact/tag"
)

type mistake struct {
	pos  token.Pos
	text string
}

func vet(*flag.FlagSet) func([]string) error {
	return func(pkgs []string) error {
		found, err := checkPackages(pkgs...)
		if err == nil && len(found) > 0 {
			err = errors.New(strings.Join(found, "\n"))
		}
		return err
	}
}

func checkPackages(pkgs ...string) (found []string, err error) {
	list, err := output("go", append([]string{"list", "-deps", "-f", `{{if not .Standard}}{{if or (not .Module) .Module.Main}}{{range .Imports}}{{if eq . "` + reactPath + `" "` + tagPath + `"}}{{range $.GoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}{{end}}{{end}}{{end}}{{end}}`}, pkgs...)...)
	if err != nil {
		return nil, err
	}
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	files := strings.FieldsFunc(list, func(r rune) bool { return r == '\n' })
	slices.Sort(files)
	for _, file := range slices.Compact(files) {
		src, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		if rel, err := filepath.Rel(wd, file); err == nil {
			file = rel
		}
		mistakes, err := checkSource(file, src)
		if err != nil {
			return nil, err
		}
		found = append(found, mistakes...)
	}
	return found, nil
}

func checkSource(file string, src []byte) (found []string, err error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	react, tag := findImport(f, reactPath), findImport(f, tagPath)
	if tag == "." {
		tag = ""
	}
	if react == "" && tag == "" {
		return nil, nil
	}
	allowed := map[int]bool{}
	for _, group := range f.Comments {
		for _, c := range group.List {
			if strings.HasPrefix(c.Text, "//nolint:goreact") {
				allowed[fset.Position(c.Pos()).Line] = true
			}
		}
	}
	var mistakes []mistake
	ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		mistakes = append(mistakes, checkElement(call, react, tag)...)
		mistakes = append(mistakes, checkComponent(call, react)...)
		if isHook(call.Fun, react) {
			if text := checkHook(call, stack, react); text != "" {
				mistakes = append(mistakes, mistake{call.Pos(), types.ExprString(call.Fun) + " " + text})
			}
			mistakes = append(mistakes, checkDeps(call, stack, react)...)
		}
		return true
	})
	slices.SortStableFunc(mistakes, func(a, b mistake) int { return cmp.Compare(a.pos, b.pos) })
	for _, m := range mistakes {
		if p := fset.Position(m.pos); !allowed[p.Line] {
			found = append(found, fmt.Sprintf("%s: %s", p, m.text))
		}
	}
	return found, nil
}

func findImport(f *ast.File, name string) string {
	for _, i := range f.Imports {
		if readString(i.Path) != name {
			continue
		}
		if i.Name != nil {
			return i.Name.Name
		}
		return path.Base(name)
	}
	return ""
}

func findName(fun ast.Expr, react string) string {
	switch f := trimTypes(fun).(type) {
	case *ast.Ident:
		if react == "." && f.Obj == nil {
			return f.Name
		}
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok && x.Name == react && x.Obj == nil {
			return f.Sel.Name
		}
	}
	return ""
}

func trimTypes(e ast.Expr) ast.Expr {
	for {
		switch x := e.(type) {
		case *ast.IndexExpr:
			e = x.X
		case *ast.IndexListExpr:
			e = x.X
		default:
			return e
		}
	}
}

func readString(e ast.Expr) string {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return ""
	}
	s, _ := strconv.Unquote(lit.Value)
	return s
}
