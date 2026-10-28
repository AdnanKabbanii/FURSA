package workspace

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Per-project storage limit from PRICING.md (misuse limits).
const maxEvidencePerProject = 100

func textLen(s string, min, max int) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(s))
	return n >= min && n <= max
}

func optText(s *string, max int) bool {
	return s == nil || utf8.RuneCountInString(*s) <= max
}

// ---------- evidence ----------

type Evidence struct {
	ID            string    `json:"id"`
	SourceType    string    `json:"source_type"`
	ObservedOn    string    `json:"observed_on"`
	CountryCode   string    `json:"country_code"`
	BusinessLabel *string   `json:"business_label"`
	Summary       string    `json:"summary"`
	CreatedAt     time.Time `json:"created_at"`
}

type EvidenceInput struct {
	SourceType    string  `json:"source_type"`
	ObservedOn    string  `json:"observed_on"`
	CountryCode   string  `json:"country_code"`
	BusinessLabel *string `json:"business_label"`
	Summary       string  `json:"summary"`
	// The user confirms they have the right to store and process this text.
	RightsAck bool `json:"rights_ack"`
}

var sourceTypes = map[string]bool{"interview": true, "observation": true, "competitor": true, "other": true}

func (s *Service) ListEvidence(ctx context.Context, a *Access, projectID string) ([]Evidence, error) {
	if err := s.requireProject(ctx, s.Pool, a, projectID, false); err != nil {
		return nil, err
	}
	rows, err := s.Pool.Query(ctx, `select id, source_type, observed_on::text, country_code, business_label, summary, created_at
		from private_evidence where workspace_id = $1 and project_id = $2 order by observed_on desc, created_at desc`, a.WorkspaceID, projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Evidence, error) {
		var e Evidence
		err := r.Scan(&e.ID, &e.SourceType, &e.ObservedOn, &e.CountryCode, &e.BusinessLabel, &e.Summary, &e.CreatedAt)
		return e, err
	})
}

func (s *Service) AddEvidence(ctx context.Context, a *Access, projectID string, in EvidenceInput) (Evidence, error) {
	in.CountryCode = strings.ToUpper(strings.TrimSpace(in.CountryCode))
	switch {
	case !sourceTypes[in.SourceType]:
		return Evidence{}, invalid("source_type")
	case !validDate(in.ObservedOn, true):
		return Evidence{}, invalid("observed_on")
	case len(in.CountryCode) != 2:
		return Evidence{}, invalid("country_code")
	case !textLen(in.Summary, 1, 10000):
		return Evidence{}, invalid("summary")
	case !optText(in.BusinessLabel, 100):
		return Evidence{}, invalid("business_label")
	case !in.RightsAck:
		return Evidence{}, invalid("rights_ack")
	}
	var e Evidence
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := s.requireProject(ctx, tx, a, projectID, true); err != nil {
			return err
		}
		if err := lockWorkspace(ctx, tx, a.WorkspaceID); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, `select count(*) from private_evidence where workspace_id = $1 and project_id = $2`, a.WorkspaceID, projectID).Scan(&n); err != nil {
			return err
		}
		if n >= maxEvidencePerProject {
			return limitReached("EVIDENCE_LIMIT", maxEvidencePerProject, a.Plan.Code)
		}
		return tx.QueryRow(ctx, `insert into private_evidence
			(workspace_id, project_id, source_type, observed_on, country_code, business_label, summary, rights_ack, created_by)
			values ($1, $2, $3, $4, $5, $6, $7, true, $8)
			returning id, source_type, observed_on::text, country_code, business_label, summary, created_at`,
			a.WorkspaceID, projectID, in.SourceType, in.ObservedOn, in.CountryCode, in.BusinessLabel, strings.TrimSpace(in.Summary), a.UserID).
			Scan(&e.ID, &e.SourceType, &e.ObservedOn, &e.CountryCode, &e.BusinessLabel, &e.Summary, &e.CreatedAt)
	})
	return e, err
}

func (s *Service) DeleteEvidence(ctx context.Context, a *Access, projectID, id string) error {
	tag, err := s.Pool.Exec(ctx, `delete from private_evidence where id = $1 and project_id = $2 and workspace_id = $3`, id, projectID, a.WorkspaceID)
	if err != nil {
		return notFound(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ---------- assumptions ----------

type Assumption struct {
	ID        string    `json:"id"`
	Statement string    `json:"statement"`
	Risk      string    `json:"risk"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type AssumptionInput struct {
	Statement string `json:"statement"`
	Risk      string `json:"risk"`
	Status    string `json:"status"`
}

var (
	risks             = map[string]bool{"high": true, "medium": true, "low": true}
	assumptionStatus  = map[string]bool{"untested": true, "testing": true, "supported": true, "contradicted": true, "unclear": true}
	assumptionColumns = `id, statement, risk, status, created_at, updated_at`
)

func (in *AssumptionInput) validate() error {
	if in.Risk == "" {
		in.Risk = "medium"
	}
	if in.Status == "" {
		in.Status = "untested"
	}
	switch {
	case !textLen(in.Statement, 3, 1000):
		return invalid("statement")
	case !risks[in.Risk]:
		return invalid("risk")
	case !assumptionStatus[in.Status]:
		return invalid("status")
	}
	return nil
}

func scanAssumption(r pgx.Row) (Assumption, error) {
	var x Assumption
	err := r.Scan(&x.ID, &x.Statement, &x.Risk, &x.Status, &x.CreatedAt, &x.UpdatedAt)
	return x, err
}

func (s *Service) ListAssumptions(ctx context.Context, a *Access, projectID string) ([]Assumption, error) {
	if err := s.requireProject(ctx, s.Pool, a, projectID, false); err != nil {
		return nil, err
	}
	rows, err := s.Pool.Query(ctx, `select `+assumptionColumns+` from assumptions where workspace_id = $1 and project_id = $2
		order by case risk when 'high' then 0 when 'medium' then 1 else 2 end, created_at`, a.WorkspaceID, projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Assumption, error) { return scanAssumption(r) })
}

func (s *Service) AddAssumption(ctx context.Context, a *Access, projectID string, in AssumptionInput) (Assumption, error) {
	if err := in.validate(); err != nil {
		return Assumption{}, err
	}
	if err := s.requireProject(ctx, s.Pool, a, projectID, true); err != nil {
		return Assumption{}, err
	}
	return scanAssumption(s.Pool.QueryRow(ctx, `insert into assumptions (workspace_id, project_id, statement, risk, status)
		values ($1, $2, $3, $4, $5) returning `+assumptionColumns, a.WorkspaceID, projectID, strings.TrimSpace(in.Statement), in.Risk, in.Status))
}

func (s *Service) UpdateAssumption(ctx context.Context, a *Access, projectID, id string, in AssumptionInput) (Assumption, error) {
	if err := in.validate(); err != nil {
		return Assumption{}, err
	}
	x, err := scanAssumption(s.Pool.QueryRow(ctx, `update assumptions set statement = $4, risk = $5, status = $6, updated_at = now()
		where id = $1 and project_id = $2 and workspace_id = $3 returning `+assumptionColumns,
		id, projectID, a.WorkspaceID, strings.TrimSpace(in.Statement), in.Risk, in.Status))
	return x, notFound(err)
}

// ---------- experiments ----------

type Experiment struct {
	ID               string    `json:"id"`
	Hypothesis       string    `json:"hypothesis"`
	Method           string    `json:"method"`
	SuccessThreshold string    `json:"success_threshold"`
	StartsOn         *string   `json:"starts_on"`
	EndsOn           *string   `json:"ends_on"`
	Status           string    `json:"status"`
	ResultSummary    *string   `json:"result_summary"`
	Limitations      *string   `json:"limitations"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	// Test loop (0009): what it tests, the plan as a checklist and the target.
	AssumptionID    *string    `json:"assumption_id"`
	Steps           []TestStep `json:"steps"`
	TargetSuccesses *int       `json:"target_successes"`
	TargetContacts  *int       `json:"target_contacts"`
	FirstMessage    *string    `json:"first_message"`
}

type TestStep struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type ExperimentInput struct {
	Hypothesis       string  `json:"hypothesis"`
	Method           string  `json:"method"`
	SuccessThreshold string  `json:"success_threshold"`
	StartsOn         *string `json:"starts_on"`
	EndsOn           *string `json:"ends_on"`
	Status           string  `json:"status"`
	ResultSummary    *string `json:"result_summary"`
	Limitations      *string `json:"limitations"`
}

var experimentStatus = map[string]bool{"planned": true, "running": true, "completed": true, "cancelled": true}

const experimentColumns = `id, hypothesis, method, success_threshold, starts_on::text, ends_on::text, status, result_summary, limitations, created_at, updated_at,
	assumption_id, steps, target_successes, target_contacts, first_message`

func (in *ExperimentInput) validate() error {
	if in.Status == "" {
		in.Status = "planned"
	}
	switch {
	case !textLen(in.Hypothesis, 3, 1000):
		return invalid("hypothesis")
	case !textLen(in.Method, 2, 500):
		return invalid("method")
	// The threshold is set before results exist, so it cannot be fitted to them.
	case !textLen(in.SuccessThreshold, 2, 500):
		return invalid("success_threshold")
	case !experimentStatus[in.Status]:
		return invalid("status")
	case in.StartsOn != nil && !validDate(*in.StartsOn, false):
		return invalid("starts_on")
	case in.EndsOn != nil && !validDate(*in.EndsOn, false):
		return invalid("ends_on")
	case in.StartsOn != nil && in.EndsOn != nil && *in.EndsOn < *in.StartsOn:
		return invalid("ends_on")
	case !optText(in.ResultSummary, 5000):
		return invalid("result_summary")
	case !optText(in.Limitations, 2000):
		return invalid("limitations")
	case in.Status == "completed" && (in.ResultSummary == nil || strings.TrimSpace(*in.ResultSummary) == ""):
		return invalid("result_summary")
	}
	return nil
}

func scanExperiment(r pgx.Row) (Experiment, error) {
	var x Experiment
	err := r.Scan(&x.ID, &x.Hypothesis, &x.Method, &x.SuccessThreshold, &x.StartsOn, &x.EndsOn, &x.Status, &x.ResultSummary, &x.Limitations, &x.CreatedAt, &x.UpdatedAt,
		&x.AssumptionID, &x.Steps, &x.TargetSuccesses, &x.TargetContacts, &x.FirstMessage)
	if x.Steps == nil {
		x.Steps = []TestStep{}
	}
	return x, err
}

func (s *Service) ListExperiments(ctx context.Context, a *Access, projectID string) ([]Experiment, error) {
	if err := s.requireProject(ctx, s.Pool, a, projectID, false); err != nil {
		return nil, err
	}
	rows, err := s.Pool.Query(ctx, `select `+experimentColumns+` from experiments where workspace_id = $1 and project_id = $2 order by created_at desc`, a.WorkspaceID, projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Experiment, error) { return scanExperiment(r) })
}

func (s *Service) AddExperiment(ctx context.Context, a *Access, projectID string, in ExperimentInput) (Experiment, error) {
	if err := in.validate(); err != nil {
		return Experiment{}, err
	}
	if err := s.requireProject(ctx, s.Pool, a, projectID, true); err != nil {
		return Experiment{}, err
	}
	return scanExperiment(s.Pool.QueryRow(ctx, `insert into experiments
		(workspace_id, project_id, hypothesis, method, success_threshold, starts_on, ends_on, status, result_summary, limitations)
		values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) returning `+experimentColumns,
		a.WorkspaceID, projectID, strings.TrimSpace(in.Hypothesis), strings.TrimSpace(in.Method), strings.TrimSpace(in.SuccessThreshold),
		in.StartsOn, in.EndsOn, in.Status, in.ResultSummary, in.Limitations))
}

// UpdateExperiment keeps the success threshold fixed once results are
// recorded, so a test cannot be re-scored after the fact.
func (s *Service) UpdateExperiment(ctx context.Context, a *Access, projectID, id string, in ExperimentInput) (Experiment, error) {
	if err := in.validate(); err != nil {
		return Experiment{}, err
	}
	var x Experiment
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		cur, err := scanExperiment(tx.QueryRow(ctx, `select `+experimentColumns+` from experiments
			where id = $1 and project_id = $2 and workspace_id = $3 for update`, id, projectID, a.WorkspaceID))
		if err != nil {
			return notFound(err)
		}
		if cur.ResultSummary != nil && in.SuccessThreshold != cur.SuccessThreshold {
			return &Error{Status: 409, Code: "THRESHOLD_LOCKED"}
		}
		x, err = scanExperiment(tx.QueryRow(ctx, `update experiments set hypothesis = $4, method = $5, success_threshold = $6,
			starts_on = $7, ends_on = $8, status = $9, result_summary = $10, limitations = $11, updated_at = now()
			where id = $1 and project_id = $2 and workspace_id = $3 returning `+experimentColumns,
			id, projectID, a.WorkspaceID, strings.TrimSpace(in.Hypothesis), strings.TrimSpace(in.Method), strings.TrimSpace(in.SuccessThreshold),
			in.StartsOn, in.EndsOn, in.Status, in.ResultSummary, in.Limitations))
		return err
	})
	return x, err
}

// ---------- decisions ----------

type Decision struct {
	ID           string    `json:"id"`
	Decision     string    `json:"decision"`
	Rationale    string    `json:"rationale"`
	NextReviewOn *string   `json:"next_review_on"`
	DecidedAt    time.Time `json:"decided_at"`
}

type DecisionInput struct {
	Decision     string  `json:"decision"`
	Rationale    string  `json:"rationale"`
	NextReviewOn *string `json:"next_review_on"`
}

var decisionKinds = map[string]bool{"proceed": true, "revise": true, "stop": true, "investigate": true}

func (s *Service) ListDecisions(ctx context.Context, a *Access, projectID string) ([]Decision, error) {
	if err := s.requireProject(ctx, s.Pool, a, projectID, false); err != nil {
		return nil, err
	}
	rows, err := s.Pool.Query(ctx, `select id, decision, rationale, next_review_on::text, decided_at from decisions
		where workspace_id = $1 and project_id = $2 order by decided_at desc`, a.WorkspaceID, projectID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Decision, error) {
		var d Decision
		err := r.Scan(&d.ID, &d.Decision, &d.Rationale, &d.NextReviewOn, &d.DecidedAt)
		return d, err
	})
}

// AddDecision appends; earlier decisions and their rationale stay as written.
// Stopping is a valid, successful outcome.
func (s *Service) AddDecision(ctx context.Context, a *Access, projectID string, in DecisionInput) (Decision, error) {
	switch {
	case !decisionKinds[in.Decision]:
		return Decision{}, invalid("decision")
	case !textLen(in.Rationale, 3, 5000):
		return Decision{}, invalid("rationale")
	case in.NextReviewOn != nil && !validDate(*in.NextReviewOn, false):
		return Decision{}, invalid("next_review_on")
	}
	if err := s.requireProject(ctx, s.Pool, a, projectID, false); err != nil {
		return Decision{}, err
	}
	var d Decision
	err := s.Pool.QueryRow(ctx, `insert into decisions (workspace_id, project_id, decision, rationale, next_review_on, decided_by)
		values ($1, $2, $3, $4, $5, $6) returning id, decision, rationale, next_review_on::text, decided_at`,
		a.WorkspaceID, projectID, in.Decision, strings.TrimSpace(in.Rationale), in.NextReviewOn, a.UserID).
		Scan(&d.ID, &d.Decision, &d.Rationale, &d.NextReviewOn, &d.DecidedAt)
	return d, err
}

// validDate accepts YYYY-MM-DD; notFuture rejects dates after today (an
// observation cannot be dated in the future).
func validDate(s string, notFuture bool) bool {
	t, err := time.Parse("2006-01-02", s)
	if err != nil || t.Year() < 1990 {
		return false
	}
	return !notFuture || !t.After(time.Now().UTC())
}
