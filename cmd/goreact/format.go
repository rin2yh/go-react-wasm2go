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
	"strings"
)

func formatAll(*flag.FlagSet) func([]string) error {
	return func(roots []string) error {
		for _, root := range roots {
			if err := writeFormatted(root); err != nil {
				return err
			}
		}
		return nil
	}
}

func writeFormatted(root string) error {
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

type edit struct {
	from, to int
	text     string
}

const maxInlineProps = 2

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
	f := formatter{src: src, file: fset.File(tree.FileStart), tag: findImport(tree, tagPath), react: findImport(tree, reactPath)}
	if f.tag == "" && f.react == "" || ast.IsGenerated(tree) {
		return src, nil
	}
	ast.Inspect(tree, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			f.editCall(n)
		case *ast.CompositeLit:
			if _, ok := n.Type.(*ast.MapType); !ok {
				f.editProps(n)
			}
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

func (f *formatter) editCall(call *ast.CallExpr) {
	head, ok := f.countHead(call)
	if !ok || len(call.Args) == 0 {
		return
	}
	if head < len(call.Args) {
		if lit, ok := call.Args[head].(*ast.CompositeLit); ok {
			if _, ok := lit.Type.(*ast.MapType); ok {
				f.editProps(lit)
			}
		}
	}
	split := f.isSplit(call)
	for i := range len(call.Args) + 1 {
		from, to := f.findGap(call, i)
		gap := string(f.src[from:to])
		text := gap
		switch broken := strings.Contains(gap, "\n"); {
		case i < head || !split:
			if broken && (i == 0 || i == len(call.Args)) {
				text = ""
			} else if broken {
				text = ", "
			}
		case !broken && i == 0:
			text = "\n"
		case !broken:
			text = ",\n"
		}
		f.replaceGap(from, to, text)
	}
}

func (f *formatter) editProps(lit *ast.CompositeLit) {
	if !isProps(lit) || !f.isOpen(lit) {
		return
	}
	for i := range len(lit.Elts) + 1 {
		from, to := f.findPropsGap(lit, i)
		switch {
		case bytes.Contains(f.src[from:to], []byte("\n")):
		case i == 0:
			f.replaceGap(from, to, "\n")
		default:
			f.replaceGap(from, to, ",\n")
		}
	}
}

func (f *formatter) isOpen(lit *ast.CompositeLit) bool {
	if len(lit.Elts) < 2 {
		return false
	}
	for i := range len(lit.Elts) + 1 {
		if from, to := f.findPropsGap(lit, i); bytes.Contains(f.src[from:to], []byte("\n")) {
			return true
		}
	}
	return len(lit.Elts) > maxInlineProps || slices.ContainsFunc(lit.Elts, func(e ast.Expr) bool {
		kv, ok := e.(*ast.KeyValueExpr)
		if ok {
			e = kv.Value
		}
		_, ok = e.(*ast.FuncLit)
		return ok
	})
}

func (f *formatter) replaceGap(from, to int, text string) {
	gap := string(f.src[from:to])
	if text != gap && strings.Trim(gap, ", \t\r\n") == "" {
		f.edits = append(f.edits, edit{from, to, text})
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
		return 0, true
	case pkg != nil && pkg.Name == f.react:
		head, ok = map[string]int{"CreateElement": 1, "ErrorBoundary": 1, "Fragment": 0}[fun.Sel.Name]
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
	name := ""
	switch t := lit.Type.(type) {
	case *ast.Ident:
		name = t.Name
	case *ast.SelectorExpr:
		name = t.Sel.Name
	case *ast.MapType:
		return true
	}
	return strings.HasSuffix(name, "Props") || name == "HTMLAttributes"
}

func hasOnlyProps(args []ast.Expr) bool {
	return len(args) == 1 && isProps(args[0])
}

func (f *formatter) isSplit(call *ast.CallExpr) bool {
	head, _ := f.countHead(call)
	args := call.Args[head:]
	if len(args) == 0 || hasOnlyProps(args) {
		return false
	}
	for i := head; i <= len(call.Args); i++ {
		if from, to := f.findGap(call, i); bytes.Contains(f.src[from:to], []byte("\n")) {
			return true
		}
	}
	return slices.ContainsFunc(args, f.isTall)
}

func (f *formatter) isTall(arg ast.Expr) bool {
	if f.findElement(arg) != nil {
		return true
	}
	return isProps(arg) && (f.file.Line(arg.Pos()) != f.file.Line(arg.End()) || f.isOpen(arg.(*ast.CompositeLit)))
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

func (f *formatter) findPropsGap(lit *ast.CompositeLit, i int) (from, to int) {
	start, end := lit.Lbrace+1, lit.Rbrace
	if i > 0 {
		start = lit.Elts[i-1].End()
	}
	if i < len(lit.Elts) {
		end = lit.Elts[i].Pos()
	}
	return f.file.Offset(start), f.file.Offset(end)
}
