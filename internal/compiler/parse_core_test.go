package compiler

import (
	"strings"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/config"
	"github.com/sqlc-dev/sqlc/internal/opts"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
	"github.com/sqlc-dev/sqlc/internal/sql/preprocess"
)

func ptr(s string) *string { return &s }

// TestParseQueryCoreRecoversPanic checks that a panic inside the core
// analyzer is reported as an error naming the query rather than crashing.
func TestParseQueryCoreRecoversPanic(t *testing.T) {
	conf := config.SQL{Engine: config.EnginePostgreSQL}
	c, err := NewCompiler(conf, config.CombinedSettings{}, opts.Parser{})
	if err != nil {
		t.Fatalf("NewCompiler: %v", err)
	}
	src := "-- name: GetAuthor :many\nSELECT a FROM t;\n"
	raw := &ast.RawStmt{
		Stmt: &ast.SelectStmt{
			TargetList: &ast.List{Items: []ast.Node{&ast.ResTarget{Name: ptr("a")}}},
			FromClause: &ast.List{Items: []ast.Node{&ast.RangeVar{Relname: ptr("t")}}},
		},
		StmtLen: len(src),
	}
	pp := preprocess.File(conf.Engine, src)
	pre := pp.Statement(0)
	// c.coreCatalog is nil here, so the analyzer panics on it.
	query, err := c.parseQueryCore(raw, src, pre)
	if err == nil {
		t.Fatalf("expected an error, got query %+v", query)
	}
	if !strings.Contains(err.Error(), "GetAuthor") {
		t.Errorf("error %q does not name the query", err)
	}
}
