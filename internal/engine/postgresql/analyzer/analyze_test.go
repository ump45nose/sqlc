package analyzer

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sqlc-dev/sqlc/internal/config"
	"github.com/sqlc-dev/sqlc/internal/dbmanager"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

type countingClient struct {
	dbmanager.Client
	calls atomic.Int32
}

func (c *countingClient) CreateDatabase(ctx context.Context, req *dbmanager.CreateDatabaseRequest) (*dbmanager.CreateDatabaseResponse, error) {
	c.calls.Add(1)
	time.Sleep(20 * time.Millisecond)
	return &dbmanager.CreateDatabaseResponse{Uri: "postgres://user:pass@127.0.0.1:1/db"}, nil
}

func TestAnalyzerPoolInitializedOnce(t *testing.T) {
	client := &countingClient{}
	a := New(client, config.Database{Managed: true})
	t.Cleanup(func() { _ = a.Close(context.Background()) })

	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, _ = a.Analyze(context.Background(), &ast.RawStmt{}, "SELECT 1", nil, nil)
		}()
	}
	close(start)
	wg.Wait()

	if got := client.calls.Load(); got != 1 {
		t.Fatalf("CreateDatabase called %d times, want 1", got)
	}
}
