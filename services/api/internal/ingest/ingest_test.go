package ingest

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fursa/fursa/services/api/internal/sources"
	"github.com/fursa/fursa/services/api/internal/testdb"
)

var pool *pgxpool.Pool

func TestMain(m *testing.M) {
	p, stop, err := testdb.Start(54342)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	pool = p
	code := m.Run()
	stop()
	os.Exit(code)
}

// A source on hold must be skipped before any network request is made, and
// the skip must be recorded in the audit trail.
func TestHeldSourceIsNeverFetched(t *testing.T) {
	client := sources.NewClient("fursa-test")
	outcomes, err := Run(context.Background(), pool, client, map[string]bool{"imf_weo": true})
	if err != nil {
		t.Fatal(err)
	}
	if len(outcomes) != 1 || outcomes[0].Status != "skipped" {
		t.Fatalf("outcomes = %+v, want one skipped", outcomes)
	}
	if client.Requests() != 0 {
		t.Fatalf("made %d requests to a held source", client.Requests())
	}
	var audited int
	if err := pool.QueryRow(context.Background(),
		`select count(*) from ingest_runs where source_id = 'imf_weo' and status = 'skipped'`).Scan(&audited); err != nil {
		t.Fatal(err)
	}
	if audited != 1 {
		t.Fatalf("skip not audited: %d rows", audited)
	}
}

func TestExpiredApprovalIsNotPermitted(t *testing.T) {
	ctx := context.Background()
	testdb.Exec(t, pool, `update source_permissions set expires_at = now() - interval '1 day' where id = 'ilostat'`)
	t.Cleanup(func() {
		testdb.Exec(t, pool, `update source_permissions set expires_at = '2027-01-25' where id = 'ilostat'`)
	})
	if err := checkPermission(ctx, pool, "ilostat"); err == nil {
		t.Fatal("expired approval was accepted")
	}
}
