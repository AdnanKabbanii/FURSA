package httpapi

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// sourceStatus is the public transparency view of the source registry. It
// lists every source including held and rejected ones, but no internal notes.
type sourceStatus struct {
	ID            string     `json:"id"`
	Provider      string     `json:"provider"`
	NameEN        string     `json:"name_en"`
	NameAR        string     `json:"name_ar"`
	License       *string    `json:"license"`
	TermsURL      *string    `json:"terms_url"`
	Status        string     `json:"status"`
	Audiences     []string   `json:"allowed_audiences"`
	AIProcessing  bool       `json:"ai_processing_allowed"`
	AttributionEN *string    `json:"attribution_en"`
	AttributionAR *string    `json:"attribution_ar"`
	ReviewedAt    *time.Time `json:"reviewed_at"`
	LastRunAt     *time.Time `json:"last_run_at"`
	LastRunStatus *string    `json:"last_run_status"`
}

func (s *Server) listSources(w http.ResponseWriter, r *http.Request) {
	rows, err := s.Pool.Query(r.Context(), `
		select sp.id, sp.provider, sp.name_en, sp.name_ar, sp.license, sp.terms_url, sp.status,
		       sp.allowed_audiences, sp.ai_processing_allowed, sp.attribution_en, sp.attribution_ar, sp.reviewed_at,
		       lr.finished_at, lr.status
		from source_permissions sp
		left join lateral (
		  select finished_at, status from ingest_runs where source_id = sp.id order by started_at desc limit 1
		) lr on true
		order by case sp.status when 'approved' then 0 when 'restricted' then 1 when 'reviewing' then 2 else 3 end, sp.id`)
	if err != nil {
		internalError(w, r, err)
		return
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[sourceStatus])
	if err != nil {
		internalError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, http.StatusOK, map[string]any{"sources": list})
}
