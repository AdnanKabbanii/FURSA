package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fursa/fursa/services/api/internal/testdb"
)

var pool *pgxpool.Pool

func TestMain(m *testing.M) {
	p, stop, err := testdb.Start(54341)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	pool = p
	code := m.Run()
	stop()
	os.Exit(code)
}

func getContext(t *testing.T, country string) (int, MarketContextResponse) {
	t.Helper()
	srv := httptest.NewServer((&Server{Pool: pool}).Handler())
	defer srv.Close()
	res, err := http.Get(srv.URL + "/api/v1/markets/" + country + "/context")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body MarketContextResponse
	if res.StatusCode == http.StatusOK {
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
	}
	return res.StatusCode, body
}

type MarketContextResponse struct {
	Indicators []indicatorSeries `json:"indicators"`
	Sources    []sourceRef       `json:"sources"`
}

// A source withdrawn after ingestion must stop being served on the next
// request, without re-ingesting or clearing caches.
func TestRevokedSourceDisappearsAtReadTime(t *testing.T) {
	testdb.Exec(t, pool, `insert into ingest_runs (id, source_id, status) values ('00000000-0000-0000-0000-000000000001', 'worldbank_wdi', 'succeeded')`)
	testdb.Exec(t, pool, `insert into indicators (id, source_id, external_code, label_en, label_ar, unit, category, signal_class, caveat_en, caveat_ar)
		values ('worldbank_wdi:TEST', 'worldbank_wdi', 'TEST', 'Test', 'اختبار', 'percent', 'economy', 'context', 'c', 'c')`)
	testdb.Exec(t, pool, `insert into indicator_observations (indicator_id, country_code, period, value, source_url, retrieved_at, ingest_run_id)
		values ('worldbank_wdi:TEST', 'LB', '2023', 12.5, 'https://example.org', now(), '00000000-0000-0000-0000-000000000001'),
		       ('worldbank_wdi:TEST', 'LB', '2024', null, 'https://example.org', now(), '00000000-0000-0000-0000-000000000001')`)
	t.Cleanup(func() {
		testdb.Exec(t, pool, `update source_permissions set status = 'approved' where id = 'worldbank_wdi'`)
	})

	status, body := getContext(t, "lb")
	if status != http.StatusOK || len(body.Indicators) != 1 || len(body.Sources) != 1 {
		t.Fatalf("approved source: status %d, %d indicators, %d sources", status, len(body.Indicators), len(body.Sources))
	}
	got := body.Indicators[0]
	// 2024 is reported without a value: it stays null and is not the latest value.
	if got.Latest == nil || got.Latest.Period != "2023" || len(got.Series) != 2 || got.Series[1].Value != nil {
		t.Fatalf("unknown value not preserved: latest=%+v series=%+v", got.Latest, got.Series)
	}

	testdb.Exec(t, pool, `update source_permissions set status = 'revoked' where id = 'worldbank_wdi'`)
	status, body = getContext(t, "LB")
	if status != http.StatusOK || len(body.Indicators) != 0 || len(body.Sources) != 0 {
		t.Fatalf("revoked source still served: %d indicators, %d sources", len(body.Indicators), len(body.Sources))
	}
}

func TestUnknownMarketIs404(t *testing.T) {
	if status, _ := getContext(t, "ZZ"); status != http.StatusNotFound {
		t.Fatalf("got %d, want 404", status)
	}
}

func TestPublicContextRequiresContextPurpose(t *testing.T) {
	testdb.Exec(t, pool, `insert into source_permissions
		(id, provider, name_en, name_ar, canonical_url, access_method, allowed_purposes, allowed_audiences, status)
		values ('test_no_context', 'test', 'Test', 'اختبار', 'https://example.org', 'manual', '{}', '{public}', 'approved')`)
	testdb.Exec(t, pool, `insert into ingest_runs (id, source_id, status)
		values ('00000000-0000-0000-0000-000000000031', 'test_no_context', 'succeeded')`)
	testdb.Exec(t, pool, `insert into indicators
		(id, source_id, external_code, label_en, label_ar, unit, category, signal_class, caveat_en, caveat_ar)
		values ('test_no_context:TEST', 'test_no_context', 'TEST', 'Test', 'اختبار', 'percent', 'economy', 'context', 'c', 'c')`)
	testdb.Exec(t, pool, `insert into indicator_observations
		(indicator_id, country_code, period, value, source_url, retrieved_at, ingest_run_id)
		values ('test_no_context:TEST', 'LB', '2024', 1, 'https://example.org', now(), '00000000-0000-0000-0000-000000000031')`)
	status, body := getContext(t, "LB")
	if status != http.StatusOK {
		t.Fatalf("got %d, want 200", status)
	}
	for _, indicator := range body.Indicators {
		if indicator.SourceID == "test_no_context" {
			t.Fatal("source without context purpose was displayed")
		}
	}
	for _, source := range body.Sources {
		if source.ID == "test_no_context" {
			t.Fatal("source without context purpose was attributed as in use")
		}
	}
}
