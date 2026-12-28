package duckdb

import (
	"context"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/goldeneye/dialect"
	"github.com/sqlc-dev/sqlc/internal/goldeneye/endtoend"
)

// TestDialect verifies the committed DuckDB dialect against what the DuckDB
// CLI reports. It skips unless a CLI is found.
func TestDialect(t *testing.T) {
	binary, err := Locate()
	if err != nil {
		t.Skip(err)
	}
	ctx := context.Background()
	version, err := Version(ctx, binary)
	if err != nil {
		t.Fatal(err)
	}
	files, err := Generate(ctx, binary)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := dialect.Dir(Engine)
	if err != nil {
		t.Fatal(err)
	}
	report, err := dialect.Check(dir, files)
	if err != nil {
		t.Fatal(err)
	}
	if report != "" {
		t.Errorf("%s does not match what %s reports:\n%s", dir, version, report)
	}
}

// DuckDB nests block comments, so a parameter in the outer part of a
// nested comment is part of the comment, not the query. The DuckDB
// checks need a downloaded CLI that CI does not have, so the parameter
// rewrite is pinned directly here.
func TestNestedBlockCommentParameters(t *testing.T) {
	const comment = "/* outer /* inner */ ? $1 sqlc.arg(x) */"
	sql, params := bind("SELECT " + comment + " ?")
	if sql != "SELECT "+comment+" $1" || len(params) != 1 {
		t.Fatalf("bind returned %q with parameters %v", sql, params)
	}
	if tokens := tokenize(sql); len(tokens) != 2 || tokens[0].text != "SELECT" || tokens[1].kind != 'p' || tokens[1].text != "1" {
		t.Fatalf("unexpected tokens: %v", tokens)
	}
	got := new(analyzer).substitute(sql, params, nil, false)
	if got != "SELECT "+comment+" NULL" {
		t.Fatalf("substitute returned %q", got)
	}
}

// TestAnalyzeCases verifies every DuckDB analyze case under
// internal/endtoend/testdata against what the CLI reports. It skips
// unless a CLI is found.
func TestAnalyzeCases(t *testing.T) {
	binary, err := Locate()
	if err != nil {
		t.Skip(err)
	}
	cases, err := endtoend.Cases(Engine)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no duckdb analyze cases found")
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			diff, err := Check(context.Background(), binary, c)
			if err != nil {
				t.Fatal(err)
			}
			if diff != "" {
				t.Errorf("%s does not match what DuckDB reports (-committed +duckdb):\n%s", c.Output, diff)
			}
		})
	}
}
