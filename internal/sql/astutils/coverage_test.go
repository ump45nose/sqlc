package astutils

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	sqlast "github.com/sqlc-dev/sqlc/internal/sql/ast"
)

// nodeTypes returns the names of every type in internal/sql/ast whose
// pointer can be walked: a type with a Pos method over a struct.
func nodeTypes(t *testing.T) []string {
	t.Helper()
	dir := filepath.Join("..", "ast")
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", dir, err)
	}
	structs := map[string]bool{}
	defined := map[string]string{}
	pos := map[string]bool{}
	for _, p := range pkgs {
		for _, f := range p.Files {
			for _, d := range f.Decls {
				switch d := d.(type) {
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						ts, ok := spec.(*ast.TypeSpec)
						if !ok {
							continue
						}
						switch tt := ts.Type.(type) {
						case *ast.StructType:
							structs[ts.Name.Name] = true
						case *ast.Ident:
							defined[ts.Name.Name] = tt.Name
						}
					}
				case *ast.FuncDecl:
					if d.Name.Name != "Pos" || d.Recv == nil || len(d.Recv.List) == 0 {
						continue
					}
					fn := d.Recv.List[0].Type
					if star, ok := fn.(*ast.StarExpr); ok {
						fn = star.X
					}
					if id, ok := fn.(*ast.Ident); ok {
						pos[id.Name] = true
					}
				}
			}
		}
	}
	var expand func(string) bool
	expand = func(name string) bool {
		if structs[name] {
			return true
		}
		base, ok := defined[name]
		return ok && expand(base)
	}
	var names []string
	for name := range pos {
		if expand(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// switchCases returns the ast node type names a file's switch statements
// handle.
func switchCases(t *testing.T, path string) map[string]bool {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	cases := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		cc, ok := n.(*ast.CaseClause)
		if !ok {
			return true
		}
		for _, e := range cc.List {
			if star, ok := e.(*ast.StarExpr); ok {
				e = star.X
			}
			sel, ok := e.(*ast.SelectorExpr)
			if !ok {
				continue
			}
			if x, ok := sel.X.(*ast.Ident); ok && x.Name == "ast" {
				cases[sel.Sel.Name] = true
			}
		}
		return true
	})
	return cases
}

// TestEveryNodeTypeHasACase guards the panics Walk and Apply have on a node
// type they don't know: every ast node type must have a case in both.
func TestEveryNodeTypeHasACase(t *testing.T) {
	names := nodeTypes(t)
	if len(names) == 0 {
		t.Fatal("found no ast node types")
	}
	for _, file := range []string{"walk.go", "rewrite.go"} {
		cases := switchCases(t, file)
		for _, name := range names {
			if !cases[name] {
				t.Errorf("%s has no case for *ast.%s", file, name)
			}
		}
	}
}

type countVisitor struct {
	count int
}

func (v *countVisitor) Visit(node sqlast.Node) Visitor {
	if node == nil {
		return nil
	}
	v.count++
	return v
}

func TestWalkAndApplyNodeTypes(t *testing.T) {
	typeName := &sqlast.TypeName{Name: "mood"}
	nodes := []struct {
		name  string
		node  sqlast.Node
		child sqlast.Node
	}{
		{
			name:  "AlterTypeSetSchemaStmt",
			node:  &sqlast.AlterTypeSetSchemaStmt{Type: typeName},
			child: typeName,
		},
		{
			name:  "NullIfExpr",
			node:  &sqlast.NullIfExpr{Args: &sqlast.List{Items: []sqlast.Node{typeName}}},
			child: typeName,
		},
		{
			name:  "DistinctExpr",
			node:  &sqlast.DistinctExpr{Args: &sqlast.List{Items: []sqlast.Node{typeName}}},
			child: typeName,
		},
		{name: "BlockId", node: &sqlast.BlockId{}},
		{name: "ParamListInfo", node: &sqlast.ParamListInfo{}},
	}
	for _, tt := range nodes {
		t.Run(tt.name, func(t *testing.T) {
			var v countVisitor
			Walk(&v, tt.node)
			if tt.child == nil {
				if v.count != 1 {
					t.Fatalf("Walk visited %d nodes, want 1", v.count)
				}
				return
			}
			if v.count < 2 {
				t.Fatalf("Walk visited %d nodes, want the child too", v.count)
			}

			var seen bool
			Apply(tt.node, func(c *Cursor) bool {
				if c.Node() == tt.child {
					seen = true
				}
				return true
			}, nil)
			if !seen {
				t.Fatal("Apply did not visit the child node")
			}
		})
	}
}
