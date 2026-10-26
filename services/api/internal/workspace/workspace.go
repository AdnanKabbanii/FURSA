// Package workspace holds private workspace data: projects, evidence,
// assumptions, experiments, decisions, members, plans and quota.
//
// Every function takes an *Access resolved from the caller's session and
// membership. Queries always filter by that workspace id; a valid id from
// another workspace behaves exactly like a missing one (404).
package workspace

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fursa/fursa/services/api/internal/auth"
)

// Error carries an HTTP status and a stable code for the API error envelope.
type Error struct {
	Status  int
	Code    string
	Details map[string]any
}

func (e *Error) Error() string { return e.Code }

var (
	ErrNotFound  = &Error{Status: http.StatusNotFound, Code: "NOT_FOUND"}
	ErrForbidden = &Error{Status: http.StatusForbidden, Code: "FORBIDDEN"}
	ErrConflict  = &Error{Status: http.StatusConflict, Code: "CONFLICT"}
)

func invalid(field string) *Error {
	return &Error{Status: http.StatusUnprocessableEntity, Code: "INVALID_INPUT", Details: map[string]any{"field": field}}
}

func limitReached(code string, limit int, plan string) *Error {
	return &Error{Status: http.StatusForbidden, Code: code, Details: map[string]any{"limit": limit, "plan": plan}}
}

type Service struct {
	Pool   *pgxpool.Pool
	Mailer auth.Mailer
	AppURL string
}

type Plan struct {
	Code                 string `json:"code"`
	NameEN               string `json:"name_en"`
	NameAR               string `json:"name_ar"`
	PriceUSDCents        int    `json:"price_usd_cents"`
	ActiveProjects       int    `json:"active_projects"`
	AssessmentsPerPeriod int    `json:"assessments_per_period"`
	Seats                int    `json:"seats"`
	FullLibrary          bool   `json:"full_library"`
	IdeaBatchesPerPeriod int    `json:"idea_batches_per_period"`
	// DictationSecondsPerPeriod is the workspace's monthly dictation allowance.
	DictationSecondsPerPeriod int `json:"dictation_seconds_per_period"`
}

const planCols = `p.code, p.name_en, p.name_ar, p.price_usd_cents, p.active_projects, p.assessments_per_period, p.seats, p.full_library, p.idea_batches_per_period, p.dictation_seconds_per_period`

func scanPlan(row pgx.Row, extra ...any) (Plan, error) {
	var p Plan
	dest := append([]any{&p.Code, &p.NameEN, &p.NameAR, &p.PriceUSDCents, &p.ActiveProjects, &p.AssessmentsPerPeriod, &p.Seats, &p.FullLibrary, &p.IdeaBatchesPerPeriod, &p.DictationSecondsPerPeriod}, extra...)
	return p, row.Scan(dest...)
}

func (s *Service) Plans(ctx context.Context) ([]Plan, error) {
	rows, err := s.Pool.Query(ctx, `select `+planCols+` from plans p order by p.sort_order`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Plan, error) { return scanPlan(r) })
}

// Access is the caller's verified relationship to one workspace.
type Access struct {
	UserID        string
	EmailVerified bool
	WorkspaceID   string
	Role          string
	Plan          Plan
	PlanStartedAt time.Time
}

func (a *Access) IsOwner() bool { return a.Role == "owner" }

// Resolve checks that the session's active workspace is one the user is a
// member of right now. If the session has no workspace (or lost access), it
// falls back to the user's own workspace and records that on the session.
func (s *Service) Resolve(ctx context.Context, authSvc *auth.Service, p *auth.Principal) (*Access, error) {
	load := func(workspaceID string) (*Access, error) {
		a := &Access{UserID: p.UserID, EmailVerified: p.EmailVerified, WorkspaceID: workspaceID}
		plan, err := scanPlan(s.Pool.QueryRow(ctx, `select `+planCols+`, m.role, w.plan_started_at
			from memberships m join workspaces w on w.id = m.workspace_id join plans p on p.code = w.plan_code
			where m.workspace_id = $1 and m.user_id = $2`, workspaceID, p.UserID), &a.Role, &a.PlanStartedAt)
		if err != nil {
			return nil, err
		}
		a.Plan = plan
		return a, nil
	}
	if p.WorkspaceID != "" {
		a, err := load(p.WorkspaceID)
		if err == nil {
			return a, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	var fallback string
	err := s.Pool.QueryRow(ctx, `select workspace_id from memberships where user_id = $1
		order by (role = 'owner') desc, created_at limit 1`, p.UserID).Scan(&fallback)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := authSvc.SetActiveWorkspace(ctx, p, fallback); err != nil {
		return nil, err
	}
	return load(fallback)
}

type WorkspaceSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
	Plan string `json:"plan"`
}

type Usage struct {
	ActiveProjects    int        `json:"active_projects"`
	ActiveProjectsMax int        `json:"active_projects_limit"`
	AssessmentsLimit  int        `json:"assessments_limit"`
	AssessmentsUsed   int        `json:"assessments_committed"`
	AssessmentsHeld   int        `json:"assessments_reserved"`
	PeriodStart       *time.Time `json:"period_start"`
	PeriodEnd         *time.Time `json:"period_end"`
	Seats             int        `json:"seats_used"`
	SeatsMax          int        `json:"seats_limit"`
	IdeasLimit        int        `json:"idea_batches_limit"`
	IdeasUsed         int        `json:"idea_batches_used"`
	IdeasPeriodEnd    *time.Time `json:"idea_period_end"`
	DictationLimit    int        `json:"dictation_seconds_limit"`
	DictationUsed     int        `json:"dictation_seconds_used"`
}

func (s *Service) Memberships(ctx context.Context, userID string) ([]WorkspaceSummary, error) {
	rows, err := s.Pool.Query(ctx, `select w.id, w.name, m.role, w.plan_code from memberships m
		join workspaces w on w.id = m.workspace_id where m.user_id = $1 order by (m.role = 'owner') desc, w.created_at`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (WorkspaceSummary, error) {
		var w WorkspaceSummary
		err := r.Scan(&w.ID, &w.Name, &w.Role, &w.Plan)
		return w, err
	})
}

func (s *Service) Usage(ctx context.Context, a *Access) (Usage, error) {
	u := Usage{ActiveProjectsMax: a.Plan.ActiveProjects, AssessmentsLimit: a.Plan.AssessmentsPerPeriod, SeatsMax: a.Plan.Seats, IdeasLimit: a.Plan.IdeaBatchesPerPeriod,
		DictationLimit: a.Plan.DictationSecondsPerPeriod}
	err := s.Pool.QueryRow(ctx, `select
		(select count(*) from projects where workspace_id = $1 and status = 'active'),
		(select count(*) from memberships where workspace_id = $1)`, a.WorkspaceID).Scan(&u.ActiveProjects, &u.Seats)
	if err != nil {
		return u, err
	}
	if a.Plan.IdeaBatchesPerPeriod > 0 {
		start, end := currentPeriod(a.PlanStartedAt, time.Now().UTC())
		u.IdeasPeriodEnd = &end
		err = s.Pool.QueryRow(ctx, `select reserved_count + committed_count from quota_periods
			where workspace_id = $1 and entitlement = 'idea_batch' and period_start = $2`, a.WorkspaceID, start).Scan(&u.IdeasUsed)
		if errors.Is(err, pgx.ErrNoRows) {
			err = nil
		}
		if err != nil {
			return u, err
		}
	}
	if a.Plan.DictationSecondsPerPeriod > 0 {
		start, _ := currentPeriod(a.PlanStartedAt, time.Now().UTC())
		err = s.Pool.QueryRow(ctx, `select reserved_count + committed_count from quota_periods
			where workspace_id = $1 and entitlement = 'dictation_seconds' and period_start = $2`, a.WorkspaceID, start).Scan(&u.DictationUsed)
		if errors.Is(err, pgx.ErrNoRows) {
			err = nil
		}
		if err != nil {
			return u, err
		}
	}
	if a.Plan.AssessmentsPerPeriod > 0 {
		start, end := currentPeriod(a.PlanStartedAt, time.Now().UTC())
		u.PeriodStart, u.PeriodEnd = &start, &end
		err = s.Pool.QueryRow(ctx, `select reserved_count, committed_count from quota_periods
			where workspace_id = $1 and entitlement = 'assessment' and period_start = $2`, a.WorkspaceID, start).
			Scan(&u.AssessmentsHeld, &u.AssessmentsUsed)
		if errors.Is(err, pgx.ErrNoRows) {
			err = nil
		}
	}
	return u, err
}

// currentPeriod returns the monthly window containing now, anchored on the
// plan start (the billing-period boundary once payments exist), not the
// calendar month.
func currentPeriod(anchor, now time.Time) (time.Time, time.Time) {
	anchor = anchor.UTC()
	months := (now.Year()-anchor.Year())*12 + int(now.Month()-anchor.Month())
	start := anchor.AddDate(0, months, 0)
	if start.After(now) {
		months--
		start = anchor.AddDate(0, months, 0)
	}
	return start, anchor.AddDate(0, months+1, 0)
}

// SetPlan assigns a plan by operator action (no payment provider yet). The
// quota period restarts from now.
func (s *Service) SetPlan(ctx context.Context, email, planCode string) (string, error) {
	var workspaceID, ownerID string
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `update workspaces w set plan_code = $2, plan_started_at = now()
			from users u where u.id = w.owner_user_id and u.email = $1 returning w.id, w.owner_user_id`, email, planCode).Scan(&workspaceID, &ownerID)
		if err != nil {
			return err
		}
		return auth.Audit(ctx, tx, ownerID, workspaceID, "plan.set_by_operator", planCode, "")
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errors.New("no workspace owned by that email")
	}
	return workspaceID, err
}

// lockWorkspace serialises cap checks (active projects, seats) for one
// workspace inside a transaction.
func lockWorkspace(ctx context.Context, tx pgx.Tx, workspaceID string) error {
	_, err := tx.Exec(ctx, `select 1 from workspaces where id = $1 for update`, workspaceID)
	return err
}
