package analyzer_test

import (
	"strings"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/core"
	"github.com/sqlc-dev/sqlc/internal/core/analyzer"
	coreschema "github.com/sqlc-dev/sqlc/internal/core/schema"
	"github.com/sqlc-dev/sqlc/internal/engine/postgresql"
	"github.com/sqlc-dev/sqlc/internal/engine/sqlite"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func parseStatements(t *testing.T, eng string, src string) []*ast.RawStmt {
	t.Helper()
	parse := func(src string) ([]ast.Statement, error) {
		switch eng {
		case "sqlite":
			return sqlite.NewParser().Parse(strings.NewReader(src))
		case "postgresql":
			return postgresql.NewParser().Parse(strings.NewReader(src))
		default:
			t.Fatalf("unknown engine %q", eng)
			return nil, nil
		}
	}
	stmts, err := parse(src)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]*ast.RawStmt, 0, len(stmts))
	for i := range stmts {
		out = append(out, stmts[i].Raw)
	}
	return out
}

func newTestCatalog(t *testing.T, eng string) *core.Catalog {
	t.Helper()
	var opt core.Option
	switch eng {
	case "sqlite":
		opt = sqlite.Dialect()
	case "postgresql":
		opt = postgresql.Dialect()
	default:
		t.Fatalf("unknown engine %q", eng)
	}
	cat, err := core.New(opt)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cat.Close() })
	for _, n := range parseStatements(t, eng, "CREATE TABLE persons (id integer PRIMARY KEY, name text NOT NULL);") {
		if err := coreschema.Apply(cat, n); err != nil {
			t.Fatal(err)
		}
	}
	return cat
}

func TestBoolOperandParams(t *testing.T) {
	dialects := []struct {
		name   string
		engine string
		param  string
		second string
	}{
		{name: "sqlite", engine: "sqlite", param: "?", second: "?"},
		{name: "postgresql", engine: "postgresql", param: "$1", second: "$2"},
	}
	queries := []struct {
		name string
		sql  string
		want []string
	}{
		{name: "NOT", sql: "SELECT id FROM persons WHERE NOT PARAM", want: []string{"boolean"}},
		{name: "OR", sql: "SELECT id FROM persons WHERE PARAM OR name = PARAM2", want: []string{"boolean", "text"}},
		{name: "AND", sql: "SELECT id FROM persons WHERE PARAM AND name = PARAM2", want: []string{"boolean", "text"}},
	}
	for _, d := range dialects {
		t.Run(d.name, func(t *testing.T) {
			cat := newTestCatalog(t, d.engine)
			for _, q := range queries {
				t.Run(q.name, func(t *testing.T) {
					sql := strings.ReplaceAll(q.sql, "PARAM2", d.second)
					sql = strings.ReplaceAll(sql, "PARAM", d.param)
					nodes := parseStatements(t, d.engine, sql)
					res, err := analyzer.Prepare(cat, nodes[0])
					if err != nil {
						t.Fatal(err)
					}
					if len(res.Parameters) != len(q.want) {
						t.Fatalf("got %d parameters, want %d", len(res.Parameters), len(q.want))
					}
					for i, want := range q.want {
						if got := res.Parameters[i].DataType; got != want {
							t.Errorf("parameter %d: got type %q, want %q", res.Parameters[i].Number, got, want)
						}
					}
				})
			}
		})
	}
}
