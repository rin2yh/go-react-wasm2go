package main

import (
	"bytes"
	"flag"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const module = "github.com/rin2yh/go-react-wasm2go/"

func formatAll(*flag.FlagSet) func(string) error {
	return func(root string) error {
		return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if path != root && (strings.HasPrefix(d.Name(), ".") || slices.Contains([]string{"node_modules", "testdata", "vendor"}, d.Name())) {
					return filepath.SkipDir
				}
				return nil
			}
			if filepath.Ext(path) != ".go" {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			out, err := formatSource(path, src)
			if err != nil || bytes.Equal(src, out) {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			log.Print(path)
			return os.WriteFile(path, out, info.Mode().Perm())
		})
	}
}

type edit struct {
	from, to int
	text     string
}

type formatter struct {
	src        []byte
	file       *token.File
	tag, react string
	edits      []edit
}

func formatSource(name string, src []byte) ([]byte, error) {
	fset := token.NewFileSet()
	tree, err := parser.ParseFile(fset, name, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	f := formatter{src: src, file: fset.File(tree.FileStart), tag: findImport(tree, "tag"), react: findImport(tree, "react")}
	if f.tag == "" && f.react == "" || ast.IsGenerated(tree) {
		return src, nil
	}
	ast.Inspect(tree, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			f.editCall(call)
		}
		return true
	})
	slices.SortFunc(f.edits, func(a, b edit) int { return a.from - b.from })
	var out bytes.Buffer
	at := 0
	for _, e := range f.edits {
		out.Write(src[at:e.from])
		out.WriteString(e.text)
		at = e.to
	}
	out.Write(src[at:])
	return format.Source(out.Bytes())
}

func findImport(tree *ast.File, pkg string) string {
	for _, i := range tree.Imports {
		if path, _ := strconv.Unquote(i.Path.Value); path == module+pkg {
			if i.Name != nil {
				return i.Name.Name
			}
			return pkg
		}
	}
	return ""
}

func (f *formatter) editCall(call *ast.CallExpr) {
	head, ok := f.countHead(call)
	if !ok || len(call.Args) == 0 {
		return
	}
	split := f.isSplit(call)
	for i := range len(call.Args) + 1 {
		from, to := f.findGap(call, i)
		gap := string(f.src[from:to])
		if strings.Trim(gap, ", \t\r\n") != "" {
			continue
		}
		last := i == len(call.Args)
		text := gap
		switch broken := strings.Contains(gap, "\n"); {
		case i < head || last && !split:
			if broken && (i == 0 || last) {
				text = ""
			} else if broken {
				text = ", "
			}
		case split && !broken && i == 0:
			text = "\n"
		case split && !broken:
			text = ",\n"
		}
		if text != gap {
			f.edits = append(f.edits, edit{from, to, text})
		}
	}
}

func (f *formatter) countHead(call *ast.CallExpr) (head int, ok bool) {
	fun, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return 0, false
	}
	pkg, _ := fun.X.(*ast.Ident)
	switch {
	case pkg != nil && pkg.Name == f.tag:
		if len(call.Args) > 0 && isProps(call.Args[0]) {
			return 1, true
		}
		return 0, true
	case pkg != nil && pkg.Name == f.react:
		head, ok = map[string]int{"CreateElement": 2, "ErrorBoundary": 1, "Fragment": 0}[fun.Sel.Name]
	default:
		head, ok = 1, fun.Sel.Name == "Provider" && slices.ContainsFunc(call.Args, func(a ast.Expr) bool { return f.findElement(a) != nil })
	}
	return min(head, len(call.Args)), ok
}

func isProps(arg ast.Expr) bool {
	lit, ok := arg.(*ast.CompositeLit)
	if !ok {
		return false
	}
	switch t := lit.Type.(type) {
	case *ast.Ident:
		return t.Name == "Props"
	case *ast.SelectorExpr:
		return t.Sel.Name == "Props"
	case *ast.MapType:
		return true
	}
	return false
}

func (f *formatter) isSplit(call *ast.CallExpr) bool {
	head, _ := f.countHead(call)
	if head == len(call.Args) {
		return false
	}
	for i := head; i <= len(call.Args); i++ {
		if from, to := f.findGap(call, i); bytes.Contains(f.src[from:to], []byte("\n")) {
			return true
		}
	}
	return slices.ContainsFunc(call.Args[head:], func(a ast.Expr) bool {
		child := f.findElement(a)
		return child != nil && f.isSplit(child)
	})
}

func (f *formatter) findElement(arg ast.Expr) *ast.CallExpr {
	call, ok := arg.(*ast.CallExpr)
	if !ok {
		return nil
	}
	if _, ok := f.countHead(call); ok {
		return call
	}
	if fun, ok := call.Fun.(*ast.SelectorExpr); ok && fun.Sel.Name == "Key" {
		return f.findElement(fun.X)
	}
	return nil
}

func (f *formatter) findGap(call *ast.CallExpr, i int) (from, to int) {
	start, end := call.Lparen+1, call.Rparen
	if i > 0 {
		start = call.Args[i-1].End()
	}
	if i < len(call.Args) {
		end = call.Args[i].Pos()
	} else if call.Ellipsis.IsValid() {
		start = call.Ellipsis + 3
	}
	return f.file.Offset(start), f.file.Offset(end)
}
