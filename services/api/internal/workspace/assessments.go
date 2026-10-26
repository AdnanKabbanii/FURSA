package workspace

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/fursa/fursa/services/api/internal/assess"
	"github.com/fursa/fursa/services/api/internal/auth"
)

// Assessment scope from PRICING.md: up to 20 observations and 10,000
// characters of private notes per assessment.
const (
	maxEvidenceItems = 20
	maxEvidenceChars = 10000
)

type Job struct {
	ID           string     `json:"id"`
	ProjectID    string     `json:"project_id"`
	State        string     `json:"state"`
	CreatedAt    time.Time  `json:"created_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	Error        *string    `json:"error"`
	AssessmentID *string    `json:"assessment_id"`
}

// jobInput is the immutable snapshot the worker processes: later edits to
// the project do not change a queued job.
type jobInput struct {
	ProjectID string       `json:"project_id"`
	Input     assess.Input `json:"input"`
}

const jobCols = `j.id, j.project_id, j.state, j.created_at, j.finished_at, j.error, (select a.id from assessments a where a.job_id = j.id)`

func scanJob(r pgx.Row) (Job, error) {
	var j Job
	err := r.Scan(&j.ID, &j.ProjectID, &j.State, &j.CreatedAt, &j.FinishedAt, &j.Error, &j.AssessmentID)
	return j, err
}

// RequestAssessment reserves one unit of the period's quota and queues a job
// in a single transaction. Repeating the same idempotency key with the same
// input returns the original job; with different input it is a conflict.
func (s *Service) RequestAssessment(ctx context.Context, a *Access, projectID, idempotencyKey string) (Job, bool, error) {
	if a.Plan.AssessmentsPerPeriod == 0 {
		return Job{}, false, &Error{Status: http.StatusForbidden, Code: "PLAN_EXCLUDES_ASSESSMENTS", Details: map[string]any{"plan": a.Plan.Code}}
	}
	if !a.EmailVerified {
		return Job{}, false, &Error{Status: http.StatusForbidden, Code: "EMAIL_NOT_VERIFIED"}
	}
	if n := len(idempotencyKey); n < 8 || n > 100 {
		return Job{}, false, invalid("Idempotency-Key")
	}
	in, err := s.snapshot(ctx, a, projectID)
	if err != nil {
		return Job{}, false, err
	}
	raw, _ := json.Marshal(in)
	sum := sha256.Sum256(raw)
	hash := hex.EncodeToString(sum[:])

	var job Job
	created := false
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := lockWorkspace(ctx, tx, a.WorkspaceID); err != nil {
			return err
		}
		var existingHash string
		err := tx.QueryRow(ctx, `select input_hash from jobs where workspace_id = $1 and type = 'assessment' and idempotency_key = $2`,
			a.WorkspaceID, idempotencyKey).Scan(&existingHash)
		if err == nil {
			if existingHash != hash {
				return &Error{Status: http.StatusConflict, Code: "IDEMPOTENCY_CONFLICT"}
			}
			job, err = scanJob(tx.QueryRow(ctx, `select `+jobCols+` from jobs j where j.workspace_id = $1 and j.idempotency_key = $2`, a.WorkspaceID, idempotencyKey))
			return err
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		var active int
		if err := tx.QueryRow(ctx, `select count(*) from jobs where workspace_id = $1 and state in ('queued', 'running')`, a.WorkspaceID).Scan(&active); err != nil {
			return err
		}
		if active > 0 {
			return &Error{Status: http.StatusConflict, Code: "ASSESSMENT_IN_PROGRESS"}
		}

		periodID, _, err := reserveQuota(ctx, tx, a, "assessment", a.Plan.AssessmentsPerPeriod)
		if err != nil {
			return err
		}
		job, err = scanJob(tx.QueryRow(ctx, `insert into jobs (workspace_id, project_id, requester_id, type, idempotency_key, input_hash, input, quota_period_id)
			values ($1, $2, $3, 'assessment', $4, $5, $6, $7)
			returning id, project_id, state, created_at, finished_at, error, null::uuid`,
			a.WorkspaceID, projectID, a.UserID, idempotencyKey, hash, raw, periodID))
		if err != nil {
			return err
		}
		created = true
		return auth.Audit(ctx, tx, a.UserID, a.WorkspaceID, "assessment.request", job.ID, "")
	})
	return job, created, err
}

// snapshot builds the job input from the project and its newest evidence,
// bounded by the assessment scope.
func (s *Service) snapshot(ctx context.Context, a *Access, projectID string) (jobInput, error) {
	p, err := s.GetProject(ctx, a, projectID)
	if err != nil {
		return jobInput{}, err
	}
	if p.Status != "active" {
		return jobInput{}, &Error{Status: http.StatusConflict, Code: "PROJECT_ARCHIVED"}
	}
	evidence, err := s.ListEvidence(ctx, a, projectID)
	if err != nil {
		return jobInput{}, err
	}
	in := assess.Input{Idea: p.Idea + "\nBuyer: " + p.BuyerSegment, TargetCountry: p.CountryCode}
	chars := 0
	for _, e := range evidence {
		n := utf8.RuneCountInString(e.Summary)
		if len(in.Evidence) >= maxEvidenceItems || chars+n > maxEvidenceChars {
			break
		}
		chars += n
		key := e.ID
		if e.BusinessLabel != nil && *e.BusinessLabel != "" {
			key = *e.BusinessLabel
		}
		in.Evidence = append(in.Evidence, assess.Evidence{
			ID: "ev" + e.ID[:8], Country: e.CountryCode, ObservedOn: e.ObservedOn,
			BusinessKey: key, Type: e.SourceType, Text: e.Summary,
		})
	}
	return jobInput{ProjectID: projectID, Input: in}, nil
}

func (s *Service) GetJob(ctx context.Context, a *Access, id string) (Job, error) {
	j, err := scanJob(s.Pool.QueryRow(ctx, `select `+jobCols+` from jobs j where j.id = $1 and j.workspace_id = $2`, id, a.WorkspaceID))
	return j, notFound(err)
}

// CancelJob cancels a queued job immediately and releases its reservation. A
// running job is flagged; the worker releases it when it stops. A job that
// already finished is returned unchanged.
func (s *Service) CancelJob(ctx context.Context, a *Access, id string) (Job, error) {
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var state, periodID string
		err := tx.QueryRow(ctx, `select state, quota_period_id from jobs where id = $1 and workspace_id = $2 for update`, id, a.WorkspaceID).Scan(&state, &periodID)
		if err != nil {
			return notFound(err)
		}
		switch state {
		case "queued":
			if _, err := tx.Exec(ctx, `update jobs set state = 'cancelled', finished_at = now(), updated_at = now() where id = $1`, id); err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `update quota_periods set reserved_count = reserved_count - 1 where id = $1`, periodID)
			return err
		case "running":
			_, err := tx.Exec(ctx, `update jobs set cancel_requested = true, updated_at = now() where id = $1`, id)
			return err
		}
		return nil
	})
	if err != nil {
		return Job{}, err
	}
	return s.GetJob(ctx, a, id)
}

type AssessmentSummary struct {
	ID             string    `json:"id"`
	JobID          string    `json:"job_id"`
	Status         string    `json:"status"`
	EvidenceStatus *string   `json:"evidence_status"`
	ReviewStatus   string    `json:"review_status"`
	CreatedAt      time.Time `json:"created_at"`
}

func (s *Service) ListAssessments(ctx context.Context, a *Access, projectID string) ([]AssessmentSummary, error) {
	if err := s.requireProject(ctx, s.Pool, a, projectID, false); err != nil {
		return nil, err
	}
	rows, err := s.Pool.Query(ctx, `select id, job_id, status, evidence_status, review_status, created_at from assessments
		where workspace_id = $1 and project_id = $2 order by created_at desc`, a.WorkspaceID, projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (AssessmentSummary, error) {
		var x AssessmentSummary
		err := r.Scan(&x.ID, &x.JobID, &x.Status, &x.EvidenceStatus, &x.ReviewStatus, &x.CreatedAt)
		return x, err
	})
}

type AssessmentDetail struct {
	AssessmentSummary
	ProjectID string          `json:"project_id"`
	Result    json.RawMessage `json:"result"`
}

// GetAssessment reopens a saved result; reading never consumes quota.
func (s *Service) GetAssessment(ctx context.Context, a *Access, id string) (AssessmentDetail, error) {
	var x AssessmentDetail
	err := s.Pool.QueryRow(ctx, `select id, job_id, project_id, status, evidence_status, review_status, created_at, result
		from assessments where id = $1 and workspace_id = $2`, id, a.WorkspaceID).
		Scan(&x.ID, &x.JobID, &x.ProjectID, &x.Status, &x.EvidenceStatus, &x.ReviewStatus, &x.CreatedAt, &x.Result)
	return x, notFound(err)
}

// reserveQuota reserves one unit of an entitlement for the current period in
// the caller's transaction (which must hold the workspace lock). The table
// constraint reserved + committed <= limit backs this check.
func reserveQuota(ctx context.Context, tx pgx.Tx, a *Access, entitlement string, limit int) (string, time.Time, error) {
	periodID, _, end, err := reserveUnits(ctx, tx, a, entitlement, limit, 1, 1)
	return periodID, end, err
}

// reserveUnits reserves up to want units (at least least) of an entitlement,
// returning how many it got. Same locking rules as reserveQuota.
func reserveUnits(ctx context.Context, tx pgx.Tx, a *Access, entitlement string, limit, want, least int) (string, int, time.Time, error) {
	start, end := currentPeriod(a.PlanStartedAt, time.Now().UTC())
	if _, err := tx.Exec(ctx, `insert into quota_periods (workspace_id, entitlement, period_start, period_end, quota_limit, plan_code)
		values ($1, $2, $3, $4, $5, $6) on conflict (workspace_id, entitlement, period_start) do nothing`,
		a.WorkspaceID, entitlement, start, end, limit, a.Plan.Code); err != nil {
		return "", 0, end, err
	}
	var periodID string
	var lim, reserved, committed int
	if err := tx.QueryRow(ctx, `select id, quota_limit, reserved_count, committed_count from quota_periods
		where workspace_id = $1 and entitlement = $2 and period_start = $3 for update`, a.WorkspaceID, entitlement, start).
		Scan(&periodID, &lim, &reserved, &committed); err != nil {
		return "", 0, end, err
	}
	got := min(want, lim-reserved-committed)
	if got < least {
		code := "QUOTA_EXHAUSTED"
		switch entitlement {
		case "idea_batch":
			code = "IDEA_QUOTA_EXHAUSTED"
		case "dictation_seconds":
			code = "DICTATION_QUOTA_EXHAUSTED"
		}
		return "", 0, end, &Error{Status: http.StatusTooManyRequests, Code: code, Details: map[string]any{"reset_at": end, "limit": lim}}
	}
	_, err := tx.Exec(ctx, `update quota_periods set reserved_count = reserved_count + $2 where id = $1`, periodID, got)
	return periodID, got, end, err
}
