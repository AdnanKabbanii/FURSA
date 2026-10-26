package ingest

import (
	"context"
	"testing"

	"github.com/fursa/fursa/services/api/internal/sources"
)

// An empty, successful result is intentional when every series has been
// withdrawn or fails its current per-series licence check.
type emptyRefresh struct{}

func (emptyRefresh) SourceID() string                { return "worldbank_wdi" }
func (emptyRefresh) Indicators() []sources.Indicator { return nil }
func (emptyRefresh) Fetch(context.Context, *sources.Client, []sources.Market) (sources.Result, error) {
	return sources.Result{Indicators: []sources.Indicator{}}, nil
}

func TestCompleteRefreshRemovesOmittedSeries(t *testing.T) {
	ctx := context.Background()
	testdbSQL := `insert into ingest_runs (id, source_id, status)
		values ('00000000-0000-0000-0000-000000000021', 'worldbank_wdi', 'succeeded');
		insert into indicators (id, source_id, external_code, label_en, label_ar, unit, category, signal_class, caveat_en, caveat_ar)
		values ('worldbank_wdi:WITHDRAWN', 'worldbank_wdi', 'WITHDRAWN', 'Withdrawn', 'مسحوب', 'percent', 'economy', 'context', 'c', 'c');
		insert into indicator_observations (indicator_id, country_code, period, value, source_url, retrieved_at, ingest_run_id)
		values ('worldbank_wdi:WITHDRAWN', 'LB', '2024', 12.5, 'https://example.org', now(), '00000000-0000-0000-0000-000000000021')`
	if _, err := pool.Exec(ctx, testdbSQL); err != nil {
		t.Fatal(err)
	}
	outcome := runOne(ctx, pool, sources.NewClient("fursa-test"), emptyRefresh{}, nil)
	if outcome.Status != "succeeded" {
		t.Fatalf("refresh = %+v", outcome)
	}
	var remaining int
	if err := pool.QueryRow(ctx, `select count(*) from indicator_observations where indicator_id = 'worldbank_wdi:WITHDRAWN'`).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("withdrawn series still has %d observations", remaining)
	}
}
