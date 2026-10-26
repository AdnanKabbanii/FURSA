package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// publicSourceFilter is the read-time rights check: a source must be approved,
// unexpired and allowed for the public audience at the moment of the request,
// regardless of when its data was ingested.
const publicSourceFilter = `sp.status = 'approved'
	and 'market_context' = any(sp.allowed_purposes)
	and 'public' = any(sp.allowed_audiences)
	and (sp.expires_at is null or sp.expires_at > now())`

type market struct {
	CountryCode    string `json:"country_code"`
	LabelEN        string `json:"label_en"`
	LabelAR        string `json:"label_ar"`
	CoverageStatus string `json:"coverage_status"`
	Currency       string `json:"currency_default"`
	IndicatorCount int    `json:"indicators_with_data"`
}

func (s *Server) coverage(w http.ResponseWriter, r *http.Request) {
	rows, err := s.Pool.Query(r.Context(), `
		select m.country_code, m.label_en, m.label_ar, m.coverage_status, m.currency_default,
		  (select count(distinct o.indicator_id) from indicator_observations o
		     join indicators i on i.id = o.indicator_id
		     join source_permissions sp on sp.id = i.source_id
		    where o.country_code = m.country_code and o.value is not null and `+publicSourceFilter+`)
		from markets m
		order by case m.coverage_status when 'pilot' then 0 when 'discovery' then 1 else 2 end, m.country_code`)
	if err != nil {
		internalError(w, r, err)
		return
	}
	markets, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (market, error) {
		var m market
		err := row.Scan(&m.CountryCode, &m.LabelEN, &m.LabelAR, &m.CoverageStatus, &m.Currency, &m.IndicatorCount)
		return m, err
	})
	if err != nil {
		internalError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, http.StatusOK, map[string]any{
		"markets": markets,
		// No curated opportunity reports exist yet; report the real count.
		"published_reports":     0,
		"methodology_version":   "0.1",
		"data_kind":             "market_context",
		"demand_evidence_count": 0,
	})
}

type point struct {
	Period       string  `json:"period"`
	Value        *string `json:"value"`
	IsProjection bool    `json:"is_projection"`
}

type indicatorSeries struct {
	ID          string    `json:"id"`
	LabelEN     string    `json:"label_en"`
	LabelAR     string    `json:"label_ar"`
	Unit        string    `json:"unit"`
	Category    string    `json:"category"`
	SignalClass string    `json:"signal_class"`
	CaveatEN    string    `json:"caveat_en"`
	CaveatAR    string    `json:"caveat_ar"`
	SourceID    string    `json:"source_id"`
	License     *string   `json:"license"`
	Upstream    *string   `json:"upstream"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	Latest      *point    `json:"latest"`
	Series      []point   `json:"series"`
}

type poiCount struct {
	Category   string    `json:"category"`
	Count      int       `json:"count"`
	SnapshotAt time.Time `json:"snapshot_at"`
}

type sourceRef struct {
	ID            string     `json:"id"`
	NameEN        string     `json:"name_en"`
	NameAR        string     `json:"name_ar"`
	Provider      string     `json:"provider"`
	License       *string    `json:"license"`
	TermsURL      *string    `json:"terms_url"`
	AttributionEN *string    `json:"attribution_en"`
	AttributionAR *string    `json:"attribution_ar"`
	ReviewedAt    *time.Time `json:"reviewed_at"`
}

func (s *Server) marketContext(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cc := strings.ToUpper(r.PathValue("country"))
	var m market
	err := s.Pool.QueryRow(ctx, `select country_code, label_en, label_ar, coverage_status, currency_default
		from markets where country_code = $1`, cc).Scan(&m.CountryCode, &m.LabelEN, &m.LabelAR, &m.CoverageStatus, &m.Currency)
	if err == pgx.ErrNoRows {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "errors.not_found")
		return
	}
	if err != nil {
		internalError(w, r, err)
		return
	}

	rows, err := s.Pool.Query(ctx, `
		select i.id, i.label_en, i.label_ar, i.unit, i.category, i.signal_class, i.caveat_en, i.caveat_ar, i.source_id, i.license, i.upstream,
		       o.period, o.value::text, o.is_projection, o.source_url, o.retrieved_at
		from indicators i
		join source_permissions sp on sp.id = i.source_id
		join indicator_observations o on o.indicator_id = i.id and o.country_code = $1
		where `+publicSourceFilter+`
		order by i.category, i.id, o.period`, cc)
	if err != nil {
		internalError(w, r, err)
		return
	}
	var series []*indicatorSeries
	byID := map[string]*indicatorSeries{}
	for rows.Next() {
		var is indicatorSeries
		var p point
		if err := rows.Scan(&is.ID, &is.LabelEN, &is.LabelAR, &is.Unit, &is.Category, &is.SignalClass, &is.CaveatEN, &is.CaveatAR,
			&is.SourceID, &is.License, &is.Upstream, &p.Period, &p.Value, &p.IsProjection, &is.SourceURL, &is.RetrievedAt); err != nil {
			rows.Close()
			internalError(w, r, err)
			return
		}
		cur, ok := byID[is.ID]
		if !ok {
			cur = &is
			byID[is.ID] = cur
			series = append(series, cur)
		}
		if is.RetrievedAt.After(cur.RetrievedAt) {
			cur.RetrievedAt = is.RetrievedAt
		}
		cur.Series = append(cur.Series, p)
		// Latest reported (non-null, non-projected) value; projections stay in the series.
		if p.Value != nil && !p.IsProjection {
			pp := p
			cur.Latest = &pp
		}
	}
	if err := rows.Err(); err != nil {
		internalError(w, r, err)
		return
	}

	poiRows, err := s.Pool.Query(ctx, `
		select p.category, p.count, p.snapshot_at
		from poi_counts p
		join source_permissions sp on sp.id = p.source_id
		where p.country_code = $1 and `+publicSourceFilter+`
		  and p.snapshot_at = (select max(snapshot_at) from poi_counts where country_code = $1)
		order by p.count desc`, cc)
	if err != nil {
		internalError(w, r, err)
		return
	}
	pois, err := pgx.CollectRows(poiRows, func(row pgx.CollectableRow) (poiCount, error) {
		var p poiCount
		err := row.Scan(&p.Category, &p.Count, &p.SnapshotAt)
		return p, err
	})
	if err != nil {
		internalError(w, r, err)
		return
	}

	srcRows, err := s.Pool.Query(ctx, `
		select sp.id, sp.name_en, sp.name_ar, sp.provider, sp.license, sp.terms_url, sp.attribution_en, sp.attribution_ar, sp.reviewed_at
		from source_permissions sp
		where `+publicSourceFilter+`
		  and (exists (select 1 from indicators i join indicator_observations o on o.indicator_id = i.id
		               where i.source_id = sp.id and o.country_code = $1)
		    or exists (select 1 from poi_counts p where p.source_id = sp.id and p.country_code = $1))
		order by sp.id`, cc)
	if err != nil {
		internalError(w, r, err)
		return
	}
	srcs, err := pgx.CollectRows(srcRows, pgx.RowToStructByPos[sourceRef])
	if err != nil {
		internalError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, http.StatusOK, map[string]any{
		"market":     m,
		"data_kind":  "market_context",
		"indicators": series,
		"mapped_poi": pois,
		"sources":    srcs,
	})
}
