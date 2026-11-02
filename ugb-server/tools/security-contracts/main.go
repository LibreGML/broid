// security-contracts inventories literal routes and statically identifiable JSON
// DTOs. It deliberately does not infer object authorization or call that tested.
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
)

type entry struct {
	Method     string   `json:"method"`
	Path       string   `json:"path"`
	Handler    string   `json:"handler"`
	File       string   `json:"file"`
	JSONFields []string `json:"jsonFields,omitempty"`
}

func literal(e ast.Expr) string {
	if x, ok := e.(*ast.BasicLit); ok && x.Kind == token.STRING {
		s, _ := strconv.Unquote(x.Value)
		return s
	}
	return ""
}
func ident(e ast.Expr) string {
	if x, ok := e.(*ast.Ident); ok {
		return x.Name
	}
	return ""
}
func receiver(f *ast.FuncDecl) string {
	if f.Recv == nil {
		return ""
	}
	t := f.Recv.List[0].Type
	if p, ok := t.(*ast.StarExpr); ok {
		t = p.X
	}
	return ident(t)
}

func main() {
	files := map[string]*ast.File{}
	types := map[string]*ast.StructType{}
	fset := token.NewFileSet()
	err := filepath.WalkDir("internal", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, e := parser.ParseFile(fset, path, nil, 0)
		if e != nil {
			return e
		}
		files[path] = f
		dir := filepath.Dir(path)
		for _, decl := range f.Decls {
			if g, ok := decl.(*ast.GenDecl); ok {
				for _, s := range g.Specs {
					if t, ok := s.(*ast.TypeSpec); ok {
						if st, ok := t.Type.(*ast.StructType); ok {
							types[dir+":"+t.Name.Name] = st
						}
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "source inventory failed")
		os.Exit(1)
	}
	fields := func(dir string, t ast.Expr) []string {
		if n, ok := t.(*ast.Ident); ok {
			t = types[dir+":"+n.Name]
		}
		st, ok := t.(*ast.StructType)
		if !ok || st == nil {
			return nil
		}
		var names []string
		for _, f := range st.Fields.List {
			if f.Tag != nil {
				tag, _ := strconv.Unquote(f.Tag.Value)
				name := strings.Split(reflect.StructTag(tag).Get("json"), ",")[0]
				if name != "" && name != "-" {
					names = append(names, name)
					continue
				}
			}
			for _, n := range f.Names {
				if n.IsExported() {
					names = append(names, n.Name)
				}
			}
		}
		return names
	}
	bound := map[string][]string{}
	var routes []entry
	for path, file := range files {
		dir := filepath.Dir(path)
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			variables := map[string]ast.Expr{}
			groups := map[string]string{"router": ""}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if g, ok := n.(*ast.GenDecl); ok {
					for _, spec := range g.Specs {
						if v, ok := spec.(*ast.ValueSpec); ok && v.Type != nil {
							for _, name := range v.Names {
								variables[name.Name] = v.Type
							}
						}
					}
				}
				if a, ok := n.(*ast.AssignStmt); ok && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
					if call, ok := a.Rhs[0].(*ast.CallExpr); ok {
						if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Group" && len(call.Args) > 0 {
							if prefix, exists := groups[ident(sel.X)]; exists {
								groups[ident(a.Lhs[0])] = prefix + literal(call.Args[0])
							}
						}
					}
				}
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				name := ""
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					name = sel.Sel.Name
					if prefix, exists := groups[ident(sel.X)]; exists && len(call.Args) > 0 {
						switch name {
						case "GET", "HEAD", "POST", "PATCH", "PUT", "DELETE", "OPTIONS":
							h := "[inline]"
							if target, ok := call.Args[len(call.Args)-1].(*ast.SelectorExpr); ok {
								h = target.Sel.Name
							}
							routes = append(routes, entry{Method: name, Path: prefix + literal(call.Args[0]), Handler: dir + ":" + h, File: filepath.ToSlash(path)})
						}
					}
				} else {
					name = ident(call.Fun)
				}
				index := -1
				switch name {
				case "Bind", "DecodeJSON", "DecodeReader", "DecodeBytes", "decodeChatBody":
					index = 1
				case "ShouldBindJSON":
					index = 0
				}
				if index >= 0 && index < len(call.Args) {
					if ptr, ok := call.Args[index].(*ast.UnaryExpr); ok && ptr.Op == token.AND {
						if names := fields(dir, variables[ident(ptr.X)]); len(names) > 0 {
							key := dir + ":" + fn.Name.Name
							bound[key] = append(bound[key], names...)
						}
					}
				}
				return true
			})
		}
	}
	for i := range routes {
		routes[i].JSONFields = bound[routes[i].Handler]
	}
	if err := json.NewEncoder(os.Stdout).Encode(routes); err != nil {
		os.Exit(1)
	}
}
