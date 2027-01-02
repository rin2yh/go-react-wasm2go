package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"slices"
	"strings"
)

var hookName = regexp.MustCompile(`^[uU]se[A-Z]`)

func isHook(fun ast.Expr, react string) bool {
	name := findMethod(fun, react)
	if id, ok := trimTypes(fun).(*ast.Ident); ok {
		name = id.Name
	}
	return hookName.MatchString(name)
}

func findMethod(fun ast.Expr, react string) string {
	sel, ok := trimTypes(fun).(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	if x, ok := sel.X.(*ast.Ident); !ok || !isCtx(x, react) {
		return ""
	}
	return sel.Sel.Name
}

func isCtx(id *ast.Ident, react string) bool {
	if id.Obj == nil {
		return false
	}
	field, ok := id.Obj.Decl.(*ast.Field)
	return ok && isCtxType(field.Type, react)
}

func isCtxType(t ast.Expr, react string) bool {
	p, ok := t.(*ast.StarExpr)
	return ok && findName(p.X, react) == "Ctx"
}

func checkHook(call *ast.CallExpr, stack []ast.Node, react string) string {
	var child ast.Node = call
	loop, branch := false, false
	for i, n := range slices.Backward(stack) {
		var body *ast.BlockStmt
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
			if !isComponent(n, stack[:i], react) {
				return "is called inside a callback. Call Hooks at the top level of a component or a Hook"
			}
			body = n.Body
		case *ast.FuncDecl:
			if !allowsHooks(n) {
				return "is called in " + n.Name.Name + ", which is neither a component returning Node nor a Hook named use..."
			}
			body = n.Body
		}
		switch {
		case body == nil:
			child = n
		case loop:
			return "is called in a loop. Hooks must be called in the same order on every render"
		case branch || hasReturn(body, call):
			return "is called conditionally. Call Hooks before any if or return"
		default:
			return ""
		}
	}
	return "is called outside a function. Call Hooks in a component or a Hook"
}

func allowsHooks(f *ast.FuncDecl) bool {
	return isRendering(f.Type) || hookName.MatchString(f.Name.Name)
}

func isRendering(f *ast.FuncType) bool {
	if f.Results == nil || len(f.Results.List) != 1 {
		return false
	}
	p, ok := f.Results.List[0].Type.(*ast.StarExpr)
	if !ok {
		return isNodeType(f.Results.List[0].Type)
	}
	switch t := p.X.(type) {
	case *ast.Ident:
		return t.Name == "Element"
	case *ast.SelectorExpr:
		return t.Sel.Name == "Element"
	}
	return false
}

func isComponent(f *ast.FuncLit, stack []ast.Node, react string) bool {
	if hookName.MatchString(findVariable(f, stack)) {
		return true
	}
	if len(stack) > 0 {
		if call, ok := stack[len(stack)-1].(*ast.CallExpr); ok && len(call.Args) > 0 && call.Args[0] == f && findName(call.Fun, react) == "Component" {
			return true
		}
	}
	if !isRendering(f.Type) {
		return false
	}
	for i, n := range slices.Backward(stack) {
		switch n := n.(type) {
		case *ast.FuncLit:
			if isComponent(n, stack[:i], react) {
				return false
			}
		case *ast.FuncDecl:
			return !allowsHooks(n)
		}
	}
	return true
}

func findVariable(value ast.Expr, stack []ast.Node) string {
	if len(stack) == 0 {
		return ""
	}
	names, values := readAssignment(stack[len(stack)-1])
	if i := slices.Index(values, value); i >= 0 && i < len(names) {
		if id, ok := names[i].(*ast.Ident); ok {
			return id.Name
		}
	}
	return ""
}

func readAssignment(n any) (names, values []ast.Expr) {
	switch n := n.(type) {
	case *ast.AssignStmt:
		return n.Lhs, n.Rhs
	case *ast.ValueSpec:
		for _, id := range n.Names {
			names = append(names, id)
		}
		return names, n.Values
	}
	return nil, nil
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

func checkDeps(call *ast.CallExpr, stack []ast.Node, react string) (found []mistake) {
	name := findMethod(call.Fun, react)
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
		for _, u := range collectUses(e, react) {
			known = append(known, u.path)
		}
	}
	owner := findOwner(stack)
	for _, u := range collectUses(f.Body, react) {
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

func collectUses(root ast.Node, react string) (uses []usage) {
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
			for _, e := range n.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					if _, field := kv.Key.(*ast.Ident); !field || isMap(n.Type, react) {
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

func isMap(t ast.Expr, react string) bool {
	for range 10 {
		if _, ok := t.(*ast.MapType); ok || findName(t, react) == "Props" {
			return true
		}
		id, ok := t.(*ast.Ident)
		if !ok || id.Obj == nil {
			return false
		}
		spec, ok := id.Obj.Decl.(*ast.TypeSpec)
		if !ok {
			return false
		}
		t = spec.Type
	}
	return false
}

func isStable(id *ast.Ident, react string) bool {
	if isCtx(id, react) {
		return true
	}
	names, values := readAssignment(id.Obj.Decl)
	if len(values) != 1 {
		return false
	}
	call, ok := values[0].(*ast.CallExpr)
	if !ok {
		return false
	}
	at := slices.IndexFunc(names, func(e ast.Expr) bool {
		l, ok := e.(*ast.Ident)
		return ok && l.Obj == id.Obj
	})
	switch findMethod(call.Fun, react) {
	case "UseState", "UseReducer", "UseTransition":
		return at == 1
	case "UseRef", "UseNodeRef":
		return at == 0
	}
	return false
}

func checkComponent(call *ast.CallExpr, react string) []mistake {
	if len(call.Args) == 0 {
		return nil
	}
	lit, literal := call.Args[0].(*ast.FuncLit)
	switch name := findName(call.Fun, react); name {
	case "Component":
		if literal && !isRenderer(lit.Type, react) {
			return []mistake{{lit.Pos(), "Component takes func(*react.Ctx) react.Node, or one that also takes props"}}
		}
	case "CreateElement", "Memo", "SetDisplayName":
		if literal {
			return []mistake{{lit.Pos(), name + " is given a function that is not a component. Create it with react.Component"}}
		}
		if id, ok := call.Args[0].(*ast.Ident); ok && id.Obj != nil && id.Obj.Kind == ast.Fun {
			return []mistake{{id.Pos(), id.Name + " is not a component. Create it with react.Component"}}
		}
	}
	return nil
}

func isRenderer(f *ast.FuncType, react string) bool {
	if f.Results == nil || len(f.Results.List) != 1 || len(f.Results.List[0].Names) > 1 || !isNodeType(f.Results.List[0].Type) {
		return false
	}
	n := 0
	for _, p := range f.Params.List {
		n += max(len(p.Names), 1)
	}
	if n < 1 || n > 2 {
		return false
	}
	return isCtxType(f.Params.List[0].Type, react) && len(f.Params.List[0].Names) <= 1
}

func isNodeType(t ast.Expr) bool {
	switch t := t.(type) {
	case *ast.Ident:
		return t.Name == "Node" || t.Name == "any"
	case *ast.SelectorExpr:
		return t.Sel.Name == "Node"
	case *ast.InterfaceType:
		return len(t.Methods.List) == 0
	}
	return false
}
