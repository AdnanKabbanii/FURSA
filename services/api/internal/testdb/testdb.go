// Package testdb provides a migrated Postgres for integration tests.
//
// Set FURSA_TEST_DATABASE_URL to use an existing empty database; otherwise an
// embedded Postgres is started in a temporary directory. The library caches the
// downloaded archive, so only extraction repeats between runs.
package testdb

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fursa/fursa/services/api/internal/db"
)

// Start returns a pool on a freshly migrated database. Call it from TestMain
// and run the returned stop function after m.Run.
func Start(port uint32) (*pgxpool.Pool, func(), error) {
	ctx := context.Background()
	url := os.Getenv("FURSA_TEST_DATABASE_URL")
	stop := func() {}
	if url == "" {
		dir, err := os.MkdirTemp("", "fursa-testdb-*")
		if err != nil {
			return nil, nil, err
		}
		cfg := embeddedpostgres.DefaultConfig().Version(embeddedpostgres.V17).Port(port).Database("fursa_test").
			DataPath(filepath.Join(dir, "data")).RuntimePath(filepath.Join(dir, "runtime")).Logger(nil)
		pg := embeddedpostgres.NewDatabase(cfg)
		if err := pg.Start(); err != nil {
			os.RemoveAll(dir)
			return nil, nil, fmt.Errorf("start embedded postgres: %w", err)
		}
		stop = func() { pg.Stop(); os.RemoveAll(dir) }
		url = fmt.Sprintf("postgres://postgres:postgres@localhost:%d/fursa_test?sslmode=disable", port)
	}
	pool, err := db.Open(ctx, url)
	if err != nil {
		stop()
		return nil, nil, err
	}
	if _, err := db.Migrate(ctx, pool); err != nil {
		pool.Close()
		stop()
		return nil, nil, err
	}
	return pool, func() { pool.Close(); stop() }, nil
}

// Exec runs sql and fails the test on error.
func Exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}
