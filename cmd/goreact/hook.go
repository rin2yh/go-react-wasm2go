package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strings"
)

var hookName = regexp.MustCompile(`^[uU]se[A-Z]`)

func isHook(fun ast.Expr, name string) bool {
	if id, ok := fun.(*ast.Ident); ok && name == "" {
		name = id.Name
	}
	return hookName.MatchString(name)
}

func checkHook(call *ast.CallExpr, stack []ast.Node) []mistake {
	name := types.ExprString(call.Fun)
	report := func(format string) []mistake { return []mistake{{call.Pos(), fmt.Sprintf(format, name)}} }
	var child ast.Node = call
	loop, branch := false, false
	for _, n := range slices.Backward(stack) {
		switch n := n.(type) {
		case *ast.ForStmt:
			loop = loop || child != n.Init
		case *ast.RangeStmt:
			loop = loop || child == n.Body
		case *ast.IfStmt:
			branch = branch || child == n.Body || child == n.Else
		case *ast.CaseClause, *ast.CommClause:
			branch = true
		case *ast.BinaryExpr:
			branch = branch || (n.Op == token.LAND || n.Op == token.LOR) && child == n.Y
		case *ast.FuncLit:
			if !isRendering(n.Type) {
				return report("%s is called inside a callback. Call Hooks at the top level of a component or a Hook")
			}
			return checkOrder(report, loop, branch || hasReturn(n.Body, call))
		case *ast.FuncDecl:
			if !isRendering(n.Type) && !hookName.MatchString(n.Name.Name) {
				return report("%s is called in " + n.Name.Name + ", which is neither a component returning Node nor a Hook named use...")
			}
			return checkOrder(report, loop, branch || hasReturn(n.Body, call))
		}
		child = n
	}
	return report("%s is called outside a function. Call Hooks in a component or a Hook")
}

func checkOrder(report func(string) []mistake, loop, branch bool) []mistake {
	if loop {
		return report("%s is called in a loop. Hooks must be called in the same order on every render")
	}
	if branch {
		return report("%s is called conditionally. Call Hooks before any if or return")
	}
	return nil
}

func isRendering(f *ast.FuncType) bool {
	if f.Results == nil || len(f.Results.List) != 1 {
		return false
	}
	name := types.ExprString(f.Results.List[0].Type)
	name = name[strings.LastIndexAny(name, ".*")+1:]
	return name == "Node" || name == "Element"
}

func hasReturn(body *ast.BlockStmt, before ast.Node) (found bool) {
	ast.Inspect(body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		if r, ok := n.(*ast.ReturnStmt); ok && r.End() < before.Pos() {
			found = true
		}
		return !found
	})
	return found
}

func checkDeps(call *ast.CallExpr, name string, stack []ast.Node, react string) (found []mistake) {
	if !slices.Contains([]string{"UseEffect", "UseLayoutEffect", "UseMemo", "UseCallback"}, name) || len(call.Args) != 2 {
		return nil
	}
	f, ok := call.Args[0].(*ast.FuncLit)
	deps, listed := call.Args[1].(*ast.CompositeLit)
	if !ok || !listed {
		return nil
	}
	var known []string
	for _, e := range deps.Elts {
		for _, u := range collectUses(e) {
			known = append(known, u.path)
		}
	}
	owner := findOwner(stack)
	for _, u := range collectUses(f.Body) {
		at := u.root.Obj.Pos()
		if owner == nil || at < owner.Pos() || at > owner.End() || at >= f.Pos() && at < f.End() || isStable(u.root, react) {
			continue
		}
		if slices.ContainsFunc(known, func(k string) bool { return u.path == k || strings.HasPrefix(u.path, k+".") }) {
			continue
		}
		path := u.path
		if i := strings.LastIndex(path, "."); u.called && i >= 0 {
			path = path[:i]
		}
		known = append(known, path)
		found = append(found, mistake{deps.Pos(), fmt.Sprintf("%s has a missing dependency: %s", name, path)})
	}
	return found
}

func findOwner(stack []ast.Node) ast.Node {
	for _, n := range slices.Backward(stack) {
		switch n.(type) {
		case *ast.FuncLit, *ast.FuncDecl:
			return n
		}
	}
	return nil
}

type usage struct {
	root   *ast.Ident
	path   string
	called bool
}

func collectUses(root ast.Node) (uses []usage) {
	add := func(e ast.Expr, called bool) bool {
		path := ""
		for {
			switch x := e.(type) {
			case *ast.SelectorExpr:
				path = "." + x.Sel.Name + path
				e = x.X
				continue
			case *ast.Ident:
				if x.Obj != nil && x.Obj.Kind == ast.Var {
					uses = append(uses, usage{x, x.Name + path, called})
				}
				return true
			}
			return false
		}
	}
	var visit func(n ast.Node) bool
	visit = func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok && add(sel, true) {
				for _, a := range n.Args {
					ast.Inspect(a, visit)
				}
				return false
			}
		case *ast.CompositeLit:
			_, isMap := n.Type.(*ast.MapType)
			for _, e := range n.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					if _, field := kv.Key.(*ast.Ident); !field || isMap {
						ast.Inspect(kv.Key, visit)
					}
					e = kv.Value
				}
				ast.Inspect(e, visit)
			}
			return false
		case *ast.SelectorExpr:
			return !add(n, false)
		case *ast.Ident:
			add(n, false)
		}
		return true
	}
	ast.Inspect(root, visit)
	return uses
}

func isStable(id *ast.Ident, react string) bool {
	assign, ok := id.Obj.Decl.(*ast.AssignStmt)
	if !ok || len(assign.Rhs) != 1 {
		return false
	}
	call, ok := assign.Rhs[0].(*ast.CallExpr)
	if !ok {
		return false
	}
	at := slices.IndexFunc(assign.Lhs, func(e ast.Expr) bool {
		l, ok := e.(*ast.Ident)
		return ok && l.Obj == id.Obj
	})
	switch findName(call.Fun, react) {
	case "UseState", "UseReducer":
		return at == 1
	case "UseRef", "UseNodeRef":
		return at == 0
	}
	return false
}
