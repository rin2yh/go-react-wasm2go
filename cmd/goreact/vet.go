package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const reactPath = "github.com/rin2yh/go-react-wasm2go/react"

//go:embed names.json
var namesJSON []byte

func vet(*flag.FlagSet) func(string) error {
	return func(pkg string) error {
		found, err := checkPackage(pkg)
		if err == nil && len(found) > 0 {
			err = errors.New(strings.Join(found, "\n"))
		}
		return err
	}
}

func checkPackage(pkg string) (found []string, err error) {
	files, err := output("go", "list", "-deps", "-f", `{{with .Module}}{{if .Main}}{{range $.GoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}{{end}}{{end}}`, pkg)
	if err != nil {
		return nil, err
	}
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	for file := range strings.FieldsFuncSeq(files, func(r rune) bool { return r == '\n' }) {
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
	names := map[string]string{}
	if err := json.Unmarshal(namesJSON, &names); err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	react := findReact(f)
	if react == "" {
		return nil, nil
	}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) < 2 || !isCreateElement(call.Fun, react) {
			return true
		}
		tag := readString(call.Args[0])
		props, ok := call.Args[1].(*ast.CompositeLit)
		if !ok || tag == "" || strings.Contains(tag, "-") {
			return true
		}
		for _, e := range props.Elts {
			kv, ok := e.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			name := readString(kv.Key)
			if want := names[strings.ToLower(name)]; want != "" && want != name {
				found = append(found, fmt.Sprintf("%s: %s の %s は %s の間違いです", fset.Position(kv.Pos()), tag, name, want))
			}
		}
		return true
	})
	return found, nil
}

func findReact(f *ast.File) string {
	for _, i := range f.Imports {
		if readString(i.Path) != reactPath {
			continue
		}
		if i.Name != nil {
			return i.Name.Name
		}
		return "react"
	}
	return ""
}

func isCreateElement(fun ast.Expr, react string) bool {
	switch f := fun.(type) {
	case *ast.Ident:
		return react == "." && f.Name == "CreateElement"
	case *ast.SelectorExpr:
		x, ok := f.X.(*ast.Ident)
		return ok && x.Name == react && f.Sel.Name == "CreateElement"
	}
	return false
}

func readString(e ast.Expr) string {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return ""
	}
	s, _ := strconv.Unquote(lit.Value)
	return s
}
