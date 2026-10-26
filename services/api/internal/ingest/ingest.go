// Package ingest runs source connectors and stores their output with an audit
// record. A connector runs only while its source permission is approved and
// lists market_context among its allowed purposes.
package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fursa/fursa/services/api/internal/sources"
)

type Outcome struct {
	SourceID string
	Status   string
	Rows     int
	Requests int
	Detail   string
}

// ErrNotPermitted means the source permission does not currently allow collection.
var ErrNotPermitted = errors.New("source not permitted for collection")

func Run(ctx context.Context, pool *pgxpool.Pool, client *sources.Client, only map[string]bool) ([]Outcome, error) {
	markets, err := loadMarkets(ctx, pool)
	if err != nil {
		return nil, err
	}
	var outcomes []Outcome
	for _, conn := range sources.All() {
		if len(only) > 0 && !only[conn.SourceID()] {
			continue
		}
		o := runOne(ctx, pool, client, conn, markets)
		slog.Info("ingest", "source", o.SourceID, "status", o.Status, "rows", o.Rows, "requests", o.Requests, "detail", o.Detail)
		outcomes = append(outcomes, o)
	}
	return outcomes, nil
}

func runOne(ctx context.Context, pool *pgxpool.Pool, client *sources.Client, conn sources.Connector, markets []sources.Market) Outcome {
	o := Outcome{SourceID: conn.SourceID()}
	var runID string
	if err := pool.QueryRow(ctx,
		`insert into ingest_runs (source_id, status) values ($1, 'running') returning id`, o.SourceID).Scan(&runID); err != nil {
		o.Status, o.Detail = "failed", err.Error()
		return o
	}
	finish := func() Outcome {
		if _, err := pool.Exec(ctx, `update ingest_runs set finished_at = now(), status = $2, requests = $3, rows_upserted = $4, detail = $5 where id = $1`,
			runID, o.Status, o.Requests, o.Rows, nullIfEmpty(o.Detail)); err != nil {
			slog.Error("record ingest run", "err", err)
		}
		return o
	}

	if err := checkPermission(ctx, pool, o.SourceID); err != nil {
		o.Status, o.Detail = "skipped", err.Error()
		return finish()
	}

	before := client.Requests()
	res, err := conn.Fetch(ctx, client, markets)
	o.Requests = client.Requests() - before
	if err != nil {
		o.Status, o.Detail = "failed", err.Error()
		return finish()
	}

	retrieved := time.Now().UTC()
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// Recheck inside the write transaction so a revocation during a slow
		// fetch prevents the write.
		if err := checkPermission(ctx, tx, o.SourceID); err != nil {
			return err
		}
		inds := res.Indicators
		if inds == nil {
			inds = conn.Indicators()
		}
		for _, ind := range inds {
			if _, err := tx.Exec(ctx, `insert into indicators
				(id, source_id, external_code, label_en, label_ar, unit, category, signal_class, caveat_en, caveat_ar, license, upstream)
				values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
				on conflict (id) do update set label_en = excluded.label_en, label_ar = excluded.label_ar,
				  unit = excluded.unit, category = excluded.category, signal_class = excluded.signal_class,
				  caveat_en = excluded.caveat_en, caveat_ar = excluded.caveat_ar,
				  license = excluded.license, upstream = excluded.upstream`,
				ind.ID, ind.SourceID, ind.ExternalCode, ind.LabelEN, ind.LabelAR, ind.Unit, ind.Category, ind.SignalClass,
				ind.CaveatEN, ind.CaveatAR, nullIfEmpty(ind.License), nullIfEmpty(ind.Upstream)); err != nil {
				return fmt.Errorf("upsert indicator %s: %w", ind.ID, err)
			}
		}
		batch := &pgx.Batch{}
		for _, ob := range res.Observations {
			batch.Queue(`insert into indicator_observations
				(indicator_id, country_code, period, value, is_projection, provider_status, source_url, provider_updated, retrieved_at, ingest_run_id)
				values ($1,$2,$3,$4::numeric,$5,$6,$7,$8,$9,$10)
				on conflict (indicator_id, country_code, period) do update set value = excluded.value,
				  is_projection = excluded.is_projection, provider_status = excluded.provider_status,
				  source_url = excluded.source_url, provider_updated = excluded.provider_updated,
				  retrieved_at = excluded.retrieved_at, ingest_run_id = excluded.ingest_run_id`,
				ob.IndicatorID, ob.CountryCode, ob.Period, ob.Value, ob.IsProjection, nullIfEmpty(ob.ProviderStatus),
				ob.SourceURL, ob.ProviderUpdated, retrieved, runID)
		}
		for _, p := range res.POICounts {
			batch.Queue(`insert into poi_counts (source_id, country_code, category, osm_filter, count, snapshot_at, retrieved_at, ingest_run_id)
				values ($1,$2,$3,$4,$5,$6,$7,$8)
				on conflict (country_code, category, snapshot_at) do update set count = excluded.count,
				  retrieved_at = excluded.retrieved_at, ingest_run_id = excluded.ingest_run_id`,
				o.SourceID, p.CountryCode, p.Category, p.OSMFilter, p.Count, p.SnapshotAt, retrieved, runID)
		}
		for _, a := range res.Attention {
			batch.Queue(`insert into language_attention (source_id, project, article, period, views, source_url, retrieved_at, ingest_run_id)
				values ($1,$2,$3,$4,$5,$6,$7,$8)
				on conflict (project, article, period) do update set views = excluded.views, source_url = excluded.source_url,
				  retrieved_at = excluded.retrieved_at, ingest_run_id = excluded.ingest_run_id`,
				o.SourceID, a.Project, a.Article, a.Period, a.Views, a.URL, retrieved, runID)
		}
		if len(res.Attention) > 0 {
			batch.Queue(`delete from language_attention where source_id = $1 and ingest_run_id <> $2`, o.SourceID, runID)
		}
		// A complete fetch replaces this source's observations, including series
		// omitted because their licence is no longer eligible. Restricting the
		// deletion to returned IDs would leave withdrawn series publicly visible.
		batch.Queue(`delete from indicator_observations o using indicators i
			where o.indicator_id = i.id and i.source_id = $1 and o.ingest_run_id <> $2`, o.SourceID, runID)
		return tx.SendBatch(ctx, batch).Close()
	})
	if err != nil {
		o.Status, o.Detail = "failed", err.Error()
		if errors.Is(err, ErrNotPermitted) {
			o.Status = "skipped"
		}
		return finish()
	}
	o.Status, o.Rows = "succeeded", len(res.Observations)+len(res.POICounts)+len(res.Attention)
	return finish()
}

type queryRower interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func checkPermission(ctx context.Context, q queryRower, sourceID string) error {
	var status string
	var allowed bool
	err := q.QueryRow(ctx, `select status, 'market_context' = any(allowed_purposes)
		and (expires_at is null or expires_at > now())
		from source_permissions where id = $1`, sourceID).Scan(&status, &allowed)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: no permission record", ErrNotPermitted)
	}
	if err != nil {
		return err
	}
	if status != "approved" || !allowed {
		return fmt.Errorf("%w: status=%s", ErrNotPermitted, status)
	}
	return nil
}

func loadMarkets(ctx context.Context, pool *pgxpool.Pool) ([]sources.Market, error) {
	rows, err := pool.Query(ctx, `select country_code, iso3, coalesce(fips, '') from markets order by country_code`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (sources.Market, error) {
		var m sources.Market
		err := r.Scan(&m.CountryCode, &m.ISO3, &m.FIPS)
		return m, err
	})
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
