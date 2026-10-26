package workspace

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/fursa/fursa/services/api/internal/ai"
	"github.com/fursa/fursa/services/api/internal/assess"
)

// Dashboard feeds the workspace command center: what flows in (markets,
// sources, the founder's evidence), what the AI engine is, and what comes out
// (starters, projects, assumptions, experiments, decisions, assessments).
// Every number is a count of real rows; nothing is estimated.
type Dashboard struct {
	Markets  []DashMarket `json:"markets"`
	Sources  []DashSource `json:"sources"`
	Evidence DashEvidence `json:"evidence"`
	AI       DashAI       `json:"ai"`
	Outputs  DashOutputs  `json:"outputs"`
	Weekly   []DashWeek   `json:"weekly"`
}

type DashMarket struct {
	CountryCode    string `json:"country_code"`
	LabelEN        string `json:"label_en"`
	LabelAR        string `json:"label_ar"`
	CoverageStatus string `json:"coverage_status"`
	Facts          int    `json:"facts"`
	Projects       int    `json:"projects"`
}

type DashSource struct {
	ID        string     `json:"id"`
	NameEN    string     `json:"name_en"`
	NameAR    string     `json:"name_ar"`
	Provider  string     `json:"provider"`
	License   *string    `json:"license"`
	Facts     int        `json:"facts"`
	LastRunAt *time.Time `json:"last_run_at"`
	AIAllowed bool       `json:"ai_allowed"`
	TermsURL  *string    `json:"terms_url"`
}

type DashEvidence struct {
	Total  int            `json:"total"`
	ByType map[string]int `json:"by_type"`
}

type DashModel struct {
	Key      string   `json:"key"`
	Provider string   `json:"provider"`
	Roles    []string `json:"roles"`
	Primary  bool     `json:"primary"`
	Runs     int      `json:"runs"`
}

type DashAI struct {
	Models    []DashModel `json:"models"`
	RunsTotal int         `json:"runs_total"`
}

type DashOutputs struct {
	IdeaBatches      int            `json:"idea_batches"`
	Starters         int            `json:"starters"`
	StartersAdopted  int            `json:"starters_adopted"`
	ProjectsActive   int            `json:"projects_active"`
	ProjectsArchived int            `json:"projects_archived"`
	Assumptions      map[string]int `json:"assumptions"`
	Experiments      map[string]int `json:"experiments"`
	Decisions        map[string]int `json:"decisions"`
	Assessments      map[string]int `json:"assessments"`
}

type DashWeek struct {
	WeekStart time.Time `json:"week_start"`
	Evidence  int       `json:"evidence"`
	Decisions int       `json:"decisions"`
	AIRuns    int       `json:"ai_runs"`
}

func (s *Service) Dashboard(ctx context.Context, a *Access) (Dashboard, error) {
	d := Dashboard{
		Evidence: DashEvidence{ByType: map[string]int{}},
		Outputs: DashOutputs{
			Assumptions: map[string]int{}, Experiments: map[string]int{},
			Decisions: map[string]int{}, Assessments: map[string]int{},
		},
	}
	const usable = `sp.status = 'approved' and 'market_context' = any(sp.allowed_purposes)
		and 'public' = any(sp.allowed_audiences) and (sp.expires_at is null or sp.expires_at > now())`

	// Markets: shared, permission-filtered facts plus this workspace's projects.
	rows, err := s.Pool.Query(ctx, `
		select m.country_code, m.label_en, m.label_ar, m.coverage_status,
		  (select count(*) from indicator_observations o join indicators i on i.id = o.indicator_id
		     join source_permissions sp on sp.id = i.source_id
		    where o.country_code = m.country_code and o.value is not null and `+usable+`)
		  + (select count(*) from poi_counts p join source_permissions sp on sp.id = p.source_id
		    where p.country_code = m.country_code and `+usable+`
		      and p.snapshot_at = (select max(snapshot_at) from poi_counts where country_code = m.country_code)),
		  (select count(*) from projects where workspace_id = $1 and country_code = m.country_code)
		from markets m
		order by case m.coverage_status when 'pilot' then 0 when 'discovery' then 1 else 2 end, m.country_code`, a.WorkspaceID)
	if err != nil {
		return d, err
	}
	if d.Markets, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (DashMarket, error) {
		var m DashMarket
		err := r.Scan(&m.CountryCode, &m.LabelEN, &m.LabelAR, &m.CoverageStatus, &m.Facts, &m.Projects)
		return m, err
	}); err != nil {
		return d, err
	}

	// Sources currently usable for market context.
	rows, err = s.Pool.Query(ctx, `
		select sp.id, sp.name_en, sp.name_ar, sp.provider, sp.license, sp.terms_url, sp.ai_processing_allowed,
		  (select count(*) from indicator_observations o join indicators i on i.id = o.indicator_id where i.source_id = sp.id and o.value is not null)
		  + (select count(*) from poi_counts p where p.source_id = sp.id)
		  + (select count(*) from language_attention a where a.source_id = sp.id),
		  (select max(finished_at) from ingest_runs where source_id = sp.id and status = 'succeeded')
		from source_permissions sp where `+usable+`
		order by 8 desc, sp.id`)
	if err != nil {
		return d, err
	}
	if d.Sources, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (DashSource, error) {
		var x DashSource
		err := r.Scan(&x.ID, &x.NameEN, &x.NameAR, &x.Provider, &x.License, &x.TermsURL, &x.AIAllowed, &x.Facts, &x.LastRunAt)
		return x, err
	}); err != nil {
		return d, err
	}

	// Workspace-scoped counts. Every query filters by this workspace id.
	counts := []struct {
		sql  string
		into map[string]int
	}{
		{`select source_type, count(*) from private_evidence where workspace_id = $1 group by 1`, d.Evidence.ByType},
		{`select status, count(*) from assumptions where workspace_id = $1 group by 1`, d.Outputs.Assumptions},
		{`select status, count(*) from experiments where workspace_id = $1 group by 1`, d.Outputs.Experiments},
		{`select decision, count(*) from decisions where workspace_id = $1 group by 1`, d.Outputs.Decisions},
		{`select coalesce(evidence_status, status), count(*) from assessments where workspace_id = $1 group by 1`, d.Outputs.Assessments},
	}
	for _, c := range counts {
		rows, err := s.Pool.Query(ctx, c.sql, a.WorkspaceID)
		if err != nil {
			return d, err
		}
		for rows.Next() {
			var k string
			var n int
			if err := rows.Scan(&k, &n); err != nil {
				rows.Close()
				return d, err
			}
			c.into[k] = n
		}
		if err := rows.Err(); err != nil {
			return d, err
		}
	}
	for _, n := range d.Evidence.ByType {
		d.Evidence.Total += n
	}
	if err := s.Pool.QueryRow(ctx, `select
		(select count(*) from idea_batches where workspace_id = $1 and status = 'completed'),
		(select coalesce(sum(jsonb_array_length(result->'starters')), 0) from idea_batches where workspace_id = $1 and status = 'completed'),
		(select count(*) from projects where workspace_id = $1 and origin_idea_batch_id is not null),
		(select count(*) from projects where workspace_id = $1 and status = 'active'),
		(select count(*) from projects where workspace_id = $1 and status = 'archived')`, a.WorkspaceID).
		Scan(&d.Outputs.IdeaBatches, &d.Outputs.Starters, &d.Outputs.StartersAdopted, &d.Outputs.ProjectsActive, &d.Outputs.ProjectsArchived); err != nil {
		return d, err
	}

	// AI engine: the configured models per stage, with this workspace's
	// successful runs from the usage ledger.
	runs := map[string]int{}
	rows, err = s.Pool.Query(ctx, `select model, count(*) from usage_ledger where workspace_id = $1 and outcome = 'ok' group by 1`, a.WorkspaceID)
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var m string
		var n int
		if err := rows.Scan(&m, &n); err != nil {
			rows.Close()
			return d, err
		}
		runs[m] = n
		d.AI.RunsTotal += n
	}
	if err := rows.Err(); err != nil {
		return d, err
	}
	d.AI.Models = engineModels(runs)

	// Activity over the last 8 weeks for sparklines.
	rows, err = s.Pool.Query(ctx, `
		with weeks as (select generate_series(date_trunc('week', now()) - interval '7 weeks', date_trunc('week', now()), interval '1 week') as w)
		select w,
		  (select count(*) from private_evidence where workspace_id = $1 and created_at >= w and created_at < w + interval '1 week'),
		  (select count(*) from decisions where workspace_id = $1 and decided_at >= w and decided_at < w + interval '1 week'),
		  (select count(*) from usage_ledger where workspace_id = $1 and outcome = 'ok' and created_at >= w and created_at < w + interval '1 week')
		from weeks order by w`, a.WorkspaceID)
	if err != nil {
		return d, err
	}
	d.Weekly, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (DashWeek, error) {
		var x DashWeek
		err := r.Scan(&x.WeekStart, &x.Evidence, &x.Decisions, &x.AIRuns)
		return x, err
	})
	return d, err
}

// engineModels lists the models the pipeline is configured to use, with the
// stages each serves; the first model of a stage is primary, others fallback.
func engineModels(runs map[string]int) []DashModel {
	order := []assess.Stage{assess.StageIdeas, assess.StageIdeasCheck, assess.StageSynthesize, assess.StageCheck, assess.StageTranslate, assess.StageExtract}
	byKey := map[string]*DashModel{}
	var list []*DashModel
	for _, st := range order {
		cfg, ok := assess.Stages[st]
		if !ok {
			continue
		}
		for i, key := range cfg.Models {
			m, seen := byKey[key]
			if !seen {
				m = &DashModel{Key: key, Runs: runs[key], Provider: string(ai.Models[key].Provider)}
				byKey[key] = m
				list = append(list, m)
			}
			role := string(st)
			if i > 0 {
				role += "_fallback"
			} else {
				m.Primary = true
			}
			m.Roles = append(m.Roles, role)
		}
	}
	out := make([]DashModel, len(list))
	for i, m := range list {
		out[i] = *m
	}
	return out
}
