package workspace

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/fursa/fursa/services/api/internal/assess"
	"github.com/fursa/fursa/services/api/internal/auth"
)

// The two-week test loop: a running experiment with a checklist, a target
// ("K of N pay"), a scoreboard of the people contacted, conversation notes
// saved as private evidence, and a decision that closes the test and moves
// the tested assumption. Everything is scoped to the caller's workspace.

const (
	testDays              = 14
	maxContactsPerTest    = 100
	maxStepsPerTest       = 8
	contactStageContacted = "contacted"
)

var contactStages = map[string]bool{"contacted": true, "replied": true, "interested": true, "paid": true, "declined": true}

// targetRe reads "3 of 15 owners pay" and "3 من أصل 15" / "3 من 15".
var targetRe = regexp.MustCompile(`(\d+)\s*(?:of|out of|من أصل|من)\s*(\d+)`)

// ParseTarget returns K and N from a success threshold, or zeros when the
// threshold is not in that form (then the tracker shows the text only).
func ParseTarget(threshold string) (successes, contacts int) {
	m := targetRe.FindStringSubmatch(assess.NormalizeDigits(threshold))
	if m == nil {
		return 0, 0
	}
	k, _ := strconv.Atoi(m[1])
	n, _ := strconv.Atoi(m[2])
	if k < 1 || n < k || n > 1000 {
		return 0, 0
	}
	return k, n
}

func stepsFrom(texts []string) []TestStep {
	steps := []TestStep{}
	for _, t := range texts {
		t = strings.TrimSpace(t)
		if t == "" || utf8.RuneCountInString(t) > 300 {
			continue
		}
		steps = append(steps, TestStep{Text: t})
		if len(steps) == maxStepsPerTest {
			break
		}
	}
	return steps
}

func intPtr(n int) *int {
	if n == 0 {
		return nil
	}
	return &n
}

// ---------- views ----------

type TestContact struct {
	ID        string    `json:"id"`
	Label     string    `json:"label"`
	Channel   *string   `json:"channel"`
	Stage     string    `json:"stage"`
	Notes     int       `json:"notes"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TestNote struct {
	ID        string    `json:"id"`
	Summary   string    `json:"summary"`
	ContactID *string   `json:"contact_id"`
	CreatedAt time.Time `json:"created_at"`
}

type TestProject struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	BuyerSegment string `json:"buyer_segment"`
	CountryCode  string `json:"country_code"`
}

// TestView is everything the tracker screen needs in one read.
type TestView struct {
	Experiment Experiment     `json:"experiment"`
	Project    TestProject    `json:"project"`
	Assumption *string        `json:"assumption"`
	Contacts   []TestContact  `json:"contacts"`
	Notes      []TestNote     `json:"notes"`
	Stages     map[string]int `json:"stages"`
	Day        int            `json:"day"`
	Days       int            `json:"days"`
	Decision   *Decision      `json:"decision"`
}

// TestSummary is one active test on the Today screen.
type TestSummary struct {
	ExperimentID    string         `json:"experiment_id"`
	Project         TestProject    `json:"project"`
	Day             int            `json:"day"`
	Days            int            `json:"days"`
	EndsOn          *string        `json:"ends_on"`
	NextStep        *string        `json:"next_step"`
	StepsDone       int            `json:"steps_done"`
	StepsTotal      int            `json:"steps_total"`
	Stages          map[string]int `json:"stages"`
	Contacts        int            `json:"contacts"`
	TargetSuccesses *int           `json:"target_successes"`
	TargetContacts  *int           `json:"target_contacts"`
	Threshold       string         `json:"success_threshold"`
}

type WeekActivity struct {
	ContactsAdded int `json:"contacts_added"`
	NotesLogged   int `json:"notes_logged"`
	Decisions     int `json:"decisions"`
}

type Today struct {
	Tests []TestSummary `json:"tests"`
	Week  WeekActivity  `json:"week"`
}

func projectTitle(idea string) string {
	title, _, _ := strings.Cut(strings.TrimSpace(idea), "\n")
	if utf8.RuneCountInString(title) > 120 {
		title = string([]rune(title)[:120]) + "…"
	}
	return title
}

// testDay counts days since the start, from 1, capped at the window.
func testDay(startsOn, endsOn *string, now time.Time) (day, days int) {
	days = testDays
	if startsOn == nil {
		return 0, days
	}
	start, err := time.Parse("2006-01-02", *startsOn)
	if err != nil {
		return 0, days
	}
	if endsOn != nil {
		if end, err := time.Parse("2006-01-02", *endsOn); err == nil {
			days = int(end.Sub(start).Hours()/24) + 1
		}
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	day = int(today.Sub(start).Hours()/24) + 1
	if day < 1 {
		day = 1
	}
	return day, days
}

// loadTest locks nothing; it returns the experiment and its project's id after
// checking both belong to the workspace.
func (s *Service) loadTest(ctx context.Context, q pgx.Tx, a *Access, id string, forUpdate bool) (Experiment, string, error) {
	lock := ""
	if forUpdate {
		lock = " for update"
	}
	var projectID string
	row := q.QueryRow(ctx, `select project_id, `+experimentColumns+` from experiments where id = $1 and workspace_id = $2`+lock, id, a.WorkspaceID)
	var x Experiment
	err := row.Scan(&projectID, &x.ID, &x.Hypothesis, &x.Method, &x.SuccessThreshold, &x.StartsOn, &x.EndsOn, &x.Status, &x.ResultSummary, &x.Limitations,
		&x.CreatedAt, &x.UpdatedAt, &x.AssumptionID, &x.Steps, &x.TargetSuccesses, &x.TargetContacts, &x.FirstMessage)
	if err != nil {
		return x, "", notFound(err)
	}
	if x.Steps == nil {
		x.Steps = []TestStep{}
	}
	return x, projectID, nil
}

func (s *Service) GetTest(ctx context.Context, a *Access, id string) (TestView, error) {
	var v TestView
	err := pgx.BeginTxFunc(ctx, s.Pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		x, projectID, err := s.loadTest(ctx, tx, a, id, false)
		if err != nil {
			return err
		}
		v.Experiment = x
		var idea string
		if err := tx.QueryRow(ctx, `select id, idea, buyer_segment, country_code from projects where id = $1 and workspace_id = $2`, projectID, a.WorkspaceID).
			Scan(&v.Project.ID, &idea, &v.Project.BuyerSegment, &v.Project.CountryCode); err != nil {
			return err
		}
		v.Project.Title = projectTitle(idea)
		if x.AssumptionID != nil {
			var st string
			if err := tx.QueryRow(ctx, `select statement from assumptions where id = $1 and workspace_id = $2`, *x.AssumptionID, a.WorkspaceID).Scan(&st); err == nil {
				v.Assumption = &st
			}
		}
		rows, err := tx.Query(ctx, `select c.id, c.label, c.channel, c.stage, c.updated_at,
			(select count(*) from private_evidence e where e.workspace_id = c.workspace_id and e.contact_id = c.id)
			from test_contacts c where c.workspace_id = $1 and c.experiment_id = $2 order by c.created_at`, a.WorkspaceID, id)
		if err != nil {
			return err
		}
		if v.Contacts, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (TestContact, error) {
			var c TestContact
			err := r.Scan(&c.ID, &c.Label, &c.Channel, &c.Stage, &c.UpdatedAt, &c.Notes)
			return c, err
		}); err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `select id, summary, contact_id, created_at from private_evidence
			where workspace_id = $1 and experiment_id = $2 order by created_at desc limit 50`, a.WorkspaceID, id)
		if err != nil {
			return err
		}
		if v.Notes, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (TestNote, error) {
			var n TestNote
			err := r.Scan(&n.ID, &n.Summary, &n.ContactID, &n.CreatedAt)
			return n, err
		}); err != nil {
			return err
		}
		var d Decision
		err = tx.QueryRow(ctx, `select id, decision, rationale, next_review_on::text, decided_at from decisions
			where workspace_id = $1 and experiment_id = $2 order by decided_at desc limit 1`, a.WorkspaceID, id).
			Scan(&d.ID, &d.Decision, &d.Rationale, &d.NextReviewOn, &d.DecidedAt)
		if err == nil {
			v.Decision = &d
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		return nil
	})
	if err != nil {
		return v, err
	}
	if v.Contacts == nil {
		v.Contacts = []TestContact{}
	}
	if v.Notes == nil {
		v.Notes = []TestNote{}
	}
	v.Stages = map[string]int{}
	for _, c := range v.Contacts {
		v.Stages[c.Stage]++
	}
	v.Day, v.Days = testDay(v.Experiment.StartsOn, v.Experiment.EndsOn, time.Now().UTC())
	return v, nil
}

// ---------- starting a test ----------

type StartTestInput struct {
	Hypothesis       string   `json:"hypothesis"`
	Method           string   `json:"method"`
	SuccessThreshold string   `json:"success_threshold"`
	Steps            []string `json:"steps"`
	FirstMessage     *string  `json:"first_message"`
	AssumptionID     *string  `json:"assumption_id"`
}

// insertRunningTest creates a running experiment that starts today and ends
// in two weeks, and marks the assumption it tests as "testing".
func insertRunningTest(ctx context.Context, tx pgx.Tx, workspaceID, projectID string, in StartTestInput) (string, error) {
	k, n := ParseTarget(in.SuccessThreshold)
	steps := stepsFrom(in.Steps)
	var id string
	err := tx.QueryRow(ctx, `insert into experiments (workspace_id, project_id, hypothesis, method, success_threshold, status, starts_on, ends_on,
			assumption_id, steps, target_successes, target_contacts, first_message)
		values ($1, $2, $3, $4, $5, 'running', current_date, current_date + $6::int, $7, $8, $9, $10, $11) returning id`,
		workspaceID, projectID, strings.TrimSpace(in.Hypothesis), strings.TrimSpace(in.Method), strings.TrimSpace(in.SuccessThreshold),
		testDays-1, in.AssumptionID, steps, intPtr(k), intPtr(n), in.FirstMessage).Scan(&id)
	if err != nil {
		return "", err
	}
	if in.AssumptionID != nil {
		if _, err := tx.Exec(ctx, `update assumptions set status = 'testing', updated_at = now() where id = $1 and workspace_id = $2`, *in.AssumptionID, workspaceID); err != nil {
			return "", err
		}
	}
	return id, nil
}

// StartTest begins a new two-week test on an existing project, for example
// the next test after a "proceed" decision.
func (s *Service) StartTest(ctx context.Context, a *Access, projectID string, in StartTestInput) (Experiment, error) {
	ex := ExperimentInput{Hypothesis: in.Hypothesis, Method: in.Method, SuccessThreshold: in.SuccessThreshold}
	if err := ex.validate(); err != nil {
		return Experiment{}, err
	}
	if in.FirstMessage != nil && !optText(in.FirstMessage, 2000) {
		return Experiment{}, invalid("first_message")
	}
	var x Experiment
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := s.requireProject(ctx, tx, a, projectID, true); err != nil {
			return err
		}
		if in.AssumptionID != nil {
			var n int
			if err := tx.QueryRow(ctx, `select count(*) from assumptions where id = $1 and project_id = $2 and workspace_id = $3`, *in.AssumptionID, projectID, a.WorkspaceID).Scan(&n); err != nil {
				return notFound(err)
			}
			if n == 0 {
				return invalid("assumption_id")
			}
		}
		id, err := insertRunningTest(ctx, tx, a.WorkspaceID, projectID, in)
		if err != nil {
			return err
		}
		x, _, err = s.loadTest(ctx, tx, a, id, false)
		return err
	})
	return x, err
}

// ---------- tracker actions ----------

type ContactInput struct {
	Label   *string `json:"label"`
	Channel *string `json:"channel"`
	Stage   *string `json:"stage"`
}

func (s *Service) runningTest(ctx context.Context, tx pgx.Tx, a *Access, id string) (Experiment, string, error) {
	x, projectID, err := s.loadTest(ctx, tx, a, id, true)
	if err != nil {
		return x, "", err
	}
	if x.Status != "running" {
		return x, "", &Error{Status: 409, Code: "TEST_NOT_RUNNING"}
	}
	return x, projectID, s.requireProject(ctx, tx, a, projectID, true)
}

func (s *Service) AddContact(ctx context.Context, a *Access, testID string, in ContactInput) (TestContact, error) {
	if in.Label == nil || !textLen(*in.Label, 1, 80) {
		return TestContact{}, invalid("label")
	}
	if !optText(in.Channel, 60) {
		return TestContact{}, invalid("channel")
	}
	stage := contactStageContacted
	if in.Stage != nil {
		if !contactStages[*in.Stage] {
			return TestContact{}, invalid("stage")
		}
		stage = *in.Stage
	}
	var c TestContact
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, _, err := s.runningTest(ctx, tx, a, testID); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, `select count(*) from test_contacts where workspace_id = $1 and experiment_id = $2`, a.WorkspaceID, testID).Scan(&n); err != nil {
			return err
		}
		if n >= maxContactsPerTest {
			return limitReached("CONTACT_LIMIT", maxContactsPerTest, a.Plan.Code)
		}
		return tx.QueryRow(ctx, `insert into test_contacts (workspace_id, experiment_id, label, channel, stage) values ($1, $2, $3, $4, $5)
			returning id, label, channel, stage, updated_at`, a.WorkspaceID, testID, strings.TrimSpace(*in.Label), trimPtr(in.Channel), stage).
			Scan(&c.ID, &c.Label, &c.Channel, &c.Stage, &c.UpdatedAt)
	})
	return c, err
}

func (s *Service) UpdateContact(ctx context.Context, a *Access, testID, contactID string, in ContactInput) (TestContact, error) {
	if in.Label != nil && !textLen(*in.Label, 1, 80) {
		return TestContact{}, invalid("label")
	}
	if !optText(in.Channel, 60) {
		return TestContact{}, invalid("channel")
	}
	if in.Stage != nil && !contactStages[*in.Stage] {
		return TestContact{}, invalid("stage")
	}
	var c TestContact
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, _, err := s.runningTest(ctx, tx, a, testID); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `update test_contacts set label = coalesce($4, label), channel = coalesce($5, channel), stage = coalesce($6, stage), updated_at = now()
			where id = $1 and experiment_id = $2 and workspace_id = $3 returning id, label, channel, stage, updated_at`,
			contactID, testID, a.WorkspaceID, trimPtr(in.Label), trimPtr(in.Channel), in.Stage).
			Scan(&c.ID, &c.Label, &c.Channel, &c.Stage, &c.UpdatedAt)
		return notFound(err)
	})
	return c, err
}

func (s *Service) DeleteContact(ctx context.Context, a *Access, testID, contactID string) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, _, err := s.runningTest(ctx, tx, a, testID); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `delete from test_contacts where id = $1 and experiment_id = $2 and workspace_id = $3`, contactID, testID, a.WorkspaceID)
		if err != nil {
			return notFound(err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	})
}

func (s *Service) SetStep(ctx context.Context, a *Access, testID string, index int, done bool) (Experiment, error) {
	var x Experiment
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		cur, _, err := s.runningTest(ctx, tx, a, testID)
		if err != nil {
			return err
		}
		if index < 0 || index >= len(cur.Steps) {
			return invalid("index")
		}
		if _, err := tx.Exec(ctx, `update experiments set steps = jsonb_set(steps, $3::text[], to_jsonb($4::boolean)), updated_at = now()
			where id = $1 and workspace_id = $2`, testID, a.WorkspaceID, []string{strconv.Itoa(index), "done"}, done); err != nil {
			return err
		}
		x, _, err = s.loadTest(ctx, tx, a, testID, false)
		return err
	})
	return x, err
}

type TestNoteInput struct {
	Summary   string  `json:"summary"`
	ContactID *string `json:"contact_id"`
	// The founder confirms these are their own notes they may store.
	RightsAck bool `json:"rights_ack"`
}

// AddTestNote saves a conversation note as private evidence on the test's
// project, so assessments and decisions can use it.
func (s *Service) AddTestNote(ctx context.Context, a *Access, testID string, in TestNoteInput) (TestNote, error) {
	if !textLen(in.Summary, 1, 10000) {
		return TestNote{}, invalid("summary")
	}
	if !in.RightsAck {
		return TestNote{}, invalid("rights_ack")
	}
	var n TestNote
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		_, projectID, err := s.runningTest(ctx, tx, a, testID)
		if err != nil {
			return err
		}
		if in.ContactID != nil {
			var c int
			if err := tx.QueryRow(ctx, `select count(*) from test_contacts where id = $1 and experiment_id = $2 and workspace_id = $3`, *in.ContactID, testID, a.WorkspaceID).Scan(&c); err != nil {
				return notFound(err)
			}
			if c == 0 {
				return invalid("contact_id")
			}
		}
		if err := lockWorkspace(ctx, tx, a.WorkspaceID); err != nil {
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `select count(*) from private_evidence where workspace_id = $1 and project_id = $2`, a.WorkspaceID, projectID).Scan(&count); err != nil {
			return err
		}
		if count >= maxEvidencePerProject {
			return limitReached("EVIDENCE_LIMIT", maxEvidencePerProject, a.Plan.Code)
		}
		var label *string
		if in.ContactID != nil {
			var l string
			if err := tx.QueryRow(ctx, `select label from test_contacts where id = $1 and workspace_id = $2`, *in.ContactID, a.WorkspaceID).Scan(&l); err == nil {
				label = &l
			}
		}
		return tx.QueryRow(ctx, `insert into private_evidence
			(workspace_id, project_id, experiment_id, contact_id, source_type, observed_on, country_code, business_label, summary, rights_ack, created_by)
			select $1, $2, $3, $4, 'interview', current_date, p.country_code, $5, $6, true, $7 from projects p where p.id = $2 and p.workspace_id = $1
			returning id, summary, contact_id, created_at`,
			a.WorkspaceID, projectID, testID, in.ContactID, label, strings.TrimSpace(in.Summary), a.UserID).
			Scan(&n.ID, &n.Summary, &n.ContactID, &n.CreatedAt)
	})
	return n, err
}

// ---------- decision ----------

type DecideTestInput struct {
	Decision      string  `json:"decision"`
	Rationale     string  `json:"rationale"`
	ResultSummary *string `json:"result_summary"`
	NextReviewOn  *string `json:"next_review_on"`
}

type DecideResult struct {
	Decision Decision `json:"decision"`
	// NextAssumption is the highest-risk untested assumption on the project,
	// offered as the next test after "proceed".
	NextAssumption *Assumption `json:"next_assumption"`
}

// assumptionAfter maps a decision onto the tested assumption.
var assumptionAfter = map[string]string{"proceed": "supported", "stop": "contradicted", "revise": "unclear", "investigate": "unclear"}

// DecideTest closes a running test: it records the result (counted from the
// scoreboard when the founder writes none), completes the experiment, moves
// the tested assumption and records the decision, all in one transaction.
func (s *Service) DecideTest(ctx context.Context, a *Access, testID string, in DecideTestInput) (DecideResult, error) {
	var res DecideResult
	switch {
	case !decisionKinds[in.Decision]:
		return res, invalid("decision")
	case !textLen(in.Rationale, 3, 5000):
		return res, invalid("rationale")
	case !optText(in.ResultSummary, 5000):
		return res, invalid("result_summary")
	case in.NextReviewOn != nil && !validDate(*in.NextReviewOn, false):
		return res, invalid("next_review_on")
	}
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		x, projectID, err := s.runningTest(ctx, tx, a, testID)
		if err != nil {
			return err
		}
		summary := ""
		if in.ResultSummary != nil {
			summary = strings.TrimSpace(*in.ResultSummary)
		}
		if summary == "" {
			var total, paid, declined int
			if err := tx.QueryRow(ctx, `select count(*), count(*) filter (where stage = 'paid'), count(*) filter (where stage = 'declined')
				from test_contacts where workspace_id = $1 and experiment_id = $2`, a.WorkspaceID, testID).Scan(&total, &paid, &declined); err != nil {
				return err
			}
			summary = fmt.Sprintf("Contacted %d; paid or deposit %d; declined %d. Target: %s", total, paid, declined, x.SuccessThreshold)
		}
		if _, err := tx.Exec(ctx, `update experiments set status = 'completed', result_summary = $3, ends_on = least(coalesce(ends_on, current_date), current_date), updated_at = now()
			where id = $1 and workspace_id = $2`, testID, a.WorkspaceID, summary); err != nil {
			return err
		}
		if x.AssumptionID != nil {
			if _, err := tx.Exec(ctx, `update assumptions set status = $3, updated_at = now() where id = $1 and workspace_id = $2`,
				*x.AssumptionID, a.WorkspaceID, assumptionAfter[in.Decision]); err != nil {
				return err
			}
		}
		if err := tx.QueryRow(ctx, `insert into decisions (workspace_id, project_id, experiment_id, decision, rationale, next_review_on, decided_by)
			values ($1, $2, $3, $4, $5, $6, $7) returning id, decision, rationale, next_review_on::text, decided_at`,
			a.WorkspaceID, projectID, testID, in.Decision, strings.TrimSpace(in.Rationale), in.NextReviewOn, a.UserID).
			Scan(&res.Decision.ID, &res.Decision.Decision, &res.Decision.Rationale, &res.Decision.NextReviewOn, &res.Decision.DecidedAt); err != nil {
			return err
		}
		next, err := scanAssumption(tx.QueryRow(ctx, `select `+assumptionColumns+` from assumptions where workspace_id = $1 and project_id = $2 and status = 'untested'
			order by case risk when 'high' then 0 when 'medium' then 1 else 2 end, created_at limit 1`, a.WorkspaceID, projectID))
		if err == nil {
			res.NextAssumption = &next
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		return auth.Audit(ctx, tx, a.UserID, a.WorkspaceID, "test.decide", testID, "")
	})
	return res, err
}

// ---------- Today ----------

// Today lists the workspace's running tests with their progress, and this
// week's real actions (people contacted, notes logged, decisions made).
func (s *Service) Today(ctx context.Context, a *Access) (Today, error) {
	out := Today{Tests: []TestSummary{}}
	rows, err := s.Pool.Query(ctx, `select e.id, p.id, p.idea, p.buyer_segment, p.country_code, e.starts_on::text, e.ends_on::text, e.steps,
			e.target_successes, e.target_contacts, e.success_threshold
		from experiments e join projects p on p.id = e.project_id and p.workspace_id = e.workspace_id
		where e.workspace_id = $1 and e.status = 'running' and p.status = 'active'
		order by e.ends_on nulls last, e.created_at limit 10`, a.WorkspaceID)
	if err != nil {
		return out, err
	}
	now := time.Now().UTC()
	for rows.Next() {
		var t TestSummary
		var idea string
		var startsOn *string
		var steps []TestStep
		if err := rows.Scan(&t.ExperimentID, &t.Project.ID, &idea, &t.Project.BuyerSegment, &t.Project.CountryCode, &startsOn, &t.EndsOn, &steps,
			&t.TargetSuccesses, &t.TargetContacts, &t.Threshold); err != nil {
			rows.Close()
			return out, err
		}
		t.Project.Title = projectTitle(idea)
		t.Day, t.Days = testDay(startsOn, t.EndsOn, now)
		t.StepsTotal = len(steps)
		for i := range steps {
			if steps[i].Done {
				t.StepsDone++
			} else if t.NextStep == nil {
				t.NextStep = &steps[i].Text
			}
		}
		t.Stages = map[string]int{}
		out.Tests = append(out.Tests, t)
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	for i := range out.Tests {
		rows, err := s.Pool.Query(ctx, `select stage, count(*) from test_contacts where workspace_id = $1 and experiment_id = $2 group by 1`, a.WorkspaceID, out.Tests[i].ExperimentID)
		if err != nil {
			return out, err
		}
		for rows.Next() {
			var st string
			var n int
			if err := rows.Scan(&st, &n); err != nil {
				rows.Close()
				return out, err
			}
			out.Tests[i].Stages[st] = n
			out.Tests[i].Contacts += n
		}
		if err := rows.Err(); err != nil {
			return out, err
		}
	}
	err = s.Pool.QueryRow(ctx, `select
		(select count(*) from test_contacts where workspace_id = $1 and created_at >= date_trunc('week', now())),
		(select count(*) from private_evidence where workspace_id = $1 and experiment_id is not null and created_at >= date_trunc('week', now())),
		(select count(*) from decisions where workspace_id = $1 and decided_at >= date_trunc('week', now()))`, a.WorkspaceID).
		Scan(&out.Week.ContactsAdded, &out.Week.NotesLogged, &out.Week.Decisions)
	return out, err
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	return &t
}
