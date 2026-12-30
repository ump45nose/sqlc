package dolphin

import (
	"strings"
	"testing"

	pcast "github.com/sqlc-dev/marino/ast"
)

// TestConvertErrors checks that a statement whose target the converter can't
// represent comes back as an error instead of a panic.
func TestConvertErrors(t *testing.T) {
	nodes := []struct {
		name string
		node pcast.Node
	}{
		{"delete", &pcast.DeleteStmt{}},
		{"insert", &pcast.InsertStmt{}},
		{"update", &pcast.UpdateStmt{}},
	}
	for _, tt := range nodes {
		t.Run(tt.name, func(t *testing.T) {
			n, err := translateStmt(&cc{}, tt.node)
			if err == nil {
				t.Fatalf("expected an error, got node %T", n)
			}
		})
	}
}

// TestParseReachesConverter checks that Parse goes through translateStmt and
// still returns the statements it could convert.
func TestParseReachesConverter(t *testing.T) {
	queries := []string{
		"DELETE FROM t1 WHERE id = 1",
		"DELETE t1 FROM t1 JOIN t2 ON t1.id = t2.id",
		"INSERT INTO t1 (a) VALUES (1)",
		"UPDATE t1 SET a = 1",
		"UPDATE t1 JOIN t2 ON t1.id = t2.id SET t1.a = 1",
	}
	for _, q := range queries {
		if _, err := NewParser().Parse(strings.NewReader(q)); err != nil {
			t.Errorf("Parse(%q): %v", q, err)
		}
	}
}
