package workspace

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/fursa/fursa/services/api/internal/ai"
	"github.com/fursa/fursa/services/api/internal/assess"
	"github.com/fursa/fursa/services/api/internal/auth"
	"github.com/fursa/fursa/services/api/internal/sources"
)

// ---------- founder profile ----------

var (
	budgetBands = map[string]bool{"under_1k": true, "1k_5k": true, "5k_20k": true, "over_20k": true}
	goals       = map[string]bool{"side_income": true, "full_time": true, "exploring": true}
	skillSet    = map[string]bool{"sales": true, "software": true, "design": true, "marketing": true, "operations": true,
		"finance": true, "food": true, "education": true, "logistics": true, "languages": true, "crafts": true, "customer_service": true}
)

func (s *Service) GetProfile(ctx context.Context, userID string) (*assess.Profile, error) {
	var p assess.Profile
	err := s.Pool.QueryRow(ctx, `select country_code, budget_band, skills, weekly_hours, goal, interests from founder_profiles where user_id = $1`, userID).
		Scan(&p.CountryCode, &p.BudgetBand, &p.Skills, &p.WeeklyHours, &p.Goal, &p.Interests)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

func (s *Service) SaveProfile(ctx context.Context, userID string, p assess.Profile) (*assess.Profile, error) {
	p.CountryCode = strings.ToUpper(strings.TrimSpace(p.CountryCode))
	if !allowedCountries[p.CountryCode] {
		return nil, invalid("country_code")
	}
	if p.BudgetBand != nil && !budgetBands[*p.BudgetBand] {
		return nil, invalid("budget_band")
	}
	if p.Goal != nil && !goals[*p.Goal] {
		return nil, invalid("goal")
	}
	if p.WeeklyHours != nil && (*p.WeeklyHours < 1 || *p.WeeklyHours > 80) {
		return nil, invalid("weekly_hours")
	}
	if p.Interests != nil && utf8.RuneCountInString(*p.Interests) > 200 {
		return nil, invalid("interests")
	}
	if p.Skills == nil {
		p.Skills = []string{}
	}
	for _, sk := range p.Skills {
		if !skillSet[sk] {
			return nil, invalid("skills")
		}
	}
	_, err := s.Pool.Exec(ctx, `insert into founder_profiles (user_id, country_code, budget_band, skills, weekly_hours, goal, interests)
		values ($1, $2, $3, $4, $5, $6, $7)
		on conflict (user_id) do update set country_code = excluded.country_code, budget_band = excluded.budget_band, skills = excluded.skills,
		  weekly_hours = excluded.weekly_hours, goal = excluded.goal, interests = excluded.interests, updated_at = now()`,
		userID, p.CountryCode, p.BudgetBand, p.Skills, p.WeeklyHours, p.Goal, p.Interests)
	return &p, err
}

// ---------- market facts for the model ----------

var poiLabels = map[string][2]string{
	"cafe": {"Cafés mapped", "المقاهي المسجلة"}, "restaurant": {"Restaurants mapped", "المطاعم المسجلة"},
	"bakery": {"Bakeries mapped", "المخابز المسجلة"}, "pharmacy": {"Pharmacies mapped", "الصيدليات المسجلة"},
	"dentist": {"Dentists mapped", "عيادات الأسنان المسجلة"}, "beauty_salon": {"Beauty and hair salons mapped", "صالونات التجميل المسجلة"},
	"fitness_centre": {"Gyms mapped", "النوادي الرياضية المسجلة"}, "supermarket": {"Supermarkets and convenience stores mapped", "المتاجر الكبرى والبقالات المسجلة"},
	"clothes_shop": {"Clothing shops mapped", "محلات الملابس المسجلة"}, "mobile_phone_shop": {"Mobile phone shops mapped", "محلات الهواتف المسجلة"},
	"car_repair": {"Car repair shops mapped", "ورش تصليح السيارات المسجلة"}, "coworking": {"Coworking spaces mapped", "مساحات العمل المشتركة المسجلة"},
	"clinic": {"Clinics mapped", "العيادات المسجلة"}, "hotel": {"Hotels and guest houses mapped", "الفنادق ودور الضيافة المسجلة"},
	"bank": {"Banks mapped", "المصارف المسجلة"}, "laundry": {"Laundry and dry cleaning shops mapped", "المغاسل ومحلات التنظيف الجاف المسجلة"},
	"car_wash": {"Car washes mapped", "مغاسل السيارات المسجلة"}, "language_school": {"Language and prep schools mapped", "معاهد اللغات والتقوية المسجلة"},
	"kindergarten": {"Kindergartens mapped", "رياض الأطفال المسجلة"}, "events_venue": {"Event venues and conference centres mapped", "قاعات المناسبات ومراكز المؤتمرات المسجلة"},
	"printing_shop": {"Printing and stationery shops mapped", "المطابع ومكتبات القرطاسية المسجلة"}, "electronics_shop": {"Electronics and computer shops mapped", "محلات الإلكترونيات والحواسيب المسجلة"},
	"electronics_repair": {"Electronics repair workshops mapped", "ورش تصليح الإلكترونيات المسجلة"}, "florist_gift": {"Florists and gift shops mapped", "محلات الزهور والهدايا المسجلة"},
	"furniture_shop": {"Furniture and decor shops mapped", "محلات الأثاث والديكور المسجلة"}, "optician": {"Opticians mapped", "محلات البصريات المسجلة"},
	"veterinary": {"Veterinary clinics mapped", "العيادات البيطرية المسجلة"}, "pet_shop": {"Pet shops mapped", "محلات الحيوانات الأليفة المسجلة"},
	"tailor": {"Tailors mapped", "الخياطون المسجلون"}, "estate_agent": {"Estate agents mapped", "مكاتب العقارات المسجلة"},
	"travel_agency": {"Travel agencies mapped", "وكالات السفر المسجلة"}, "photographer": {"Photographers mapped", "المصورون المسجلون"},
	"business_with_website": {"Shops that list a website, mapped", "المحلات المسجلة التي تذكر موقعاً إلكترونياً"},
}

// MarketFacts exposes marketFacts for diagnostics (cmd/aieval ideas).
func (s *Service) MarketFacts(ctx context.Context, country string) ([]assess.ContextFact, error) {
	return s.marketFacts(ctx, country)
}

// indicatorMaxAge maps indicator ids to how old their figures may be for
// idea generation, as declared by the connectors.
var indicatorMaxAge = func() map[string]int {
	m := map[string]int{}
	for _, c := range sources.All() {
		for _, ind := range c.Indicators() {
			m[ind.ID] = ind.MaxAgeYears
		}
	}
	return m
}()

// marketFacts returns the latest reported figures for a country from sources
// whose permission currently allows market-context use AND AI processing.
func (s *Service) marketFacts(ctx context.Context, country string) ([]assess.ContextFact, error) {
	const allowed = `sp.status = 'approved' and sp.ai_processing_allowed and 'market_context' = any(sp.allowed_purposes)
		and (sp.expires_at is null or sp.expires_at > now())`
	rows, err := s.Pool.Query(ctx, `
		select distinct on (i.id) i.id, i.label_en, i.label_ar, o.value::text, i.unit, o.period, sp.id, sp.name_en
		from indicators i
		join source_permissions sp on sp.id = i.source_id
		join indicator_observations o on o.indicator_id = i.id and o.country_code = $1
		where `+allowed+` and o.value is not null and not o.is_projection
		order by i.id, o.period desc`, country)
	if err != nil {
		return nil, err
	}
	var facts []assess.ContextFact
	for rows.Next() {
		var f assess.ContextFact
		var indicatorID string
		if err := rows.Scan(&indicatorID, &f.LabelEN, &f.LabelAR, &f.Value, &f.Unit, &f.Period, &f.SourceID, &f.SourceName); err != nil {
			rows.Close()
			return nil, err
		}
		f.Value = trimNumber(f.Value)
		f.MaxAgeYears = indicatorMaxAge[indicatorID]
		facts = append(facts, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = s.Pool.Query(ctx, `
		select p.category, p.count::text, to_char(p.snapshot_at, 'YYYY-MM-DD'), sp.id, sp.name_en
		from poi_counts p join source_permissions sp on sp.id = p.source_id
		where p.country_code = $1 and `+allowed+`
		  and p.snapshot_at = (select max(snapshot_at) from poi_counts where country_code = $1)
		order by p.count desc`, country)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var cat string
		var f assess.ContextFact
		if err := rows.Scan(&cat, &f.Value, &f.Period, &f.SourceID, &f.SourceName); err != nil {
			rows.Close()
			return nil, err
		}
		l, ok := poiLabels[cat]
		if !ok {
			continue
		}
		f.LabelEN, f.LabelAR, f.Unit = l[0]+" (lower bound, volunteer-mapped)", l[1]+" (حد أدنى، يسجلها متطوعون)", "count"
		facts = append(facts, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range facts {
		facts[i].ID = fmt.Sprintf("f%d", i+1)
	}
	return facts, nil
}

// trimNumber shortens long decimals so the model quotes figures consistently.
func trimNumber(v string) string {
	if i := strings.IndexByte(v, '.'); i >= 0 && len(v)-i > 2 {
		return strings.TrimRight(strings.TrimRight(v[:i+2], "0"), ".")
	}
	return v
}

// ---------- generation ----------

type IdeaBatch struct {
	ID        string          `json:"id"`
	Status    string          `json:"status"`
	Profile   json.RawMessage `json:"profile"`
	Result    json.RawMessage `json:"result"`
	Progress  json.RawMessage `json:"progress"`
	CreatedAt time.Time       `json:"created_at"`
}

// IdeaProgress is what the waiting screen shows while a batch runs. It holds
// only public material: approved sources, their figures and draft titles.
type IdeaProgress struct {
	Stage       string               `json:"stage"`
	Country     string               `json:"country"`
	Sources     []ProgressSource     `json:"sources"`
	FactCount   int                  `json:"fact_count"`
	SampleFacts []assess.ContextFact `json:"sample_facts"`
	Drafts      []assess.IdeaDraft   `json:"drafts"`
	Models      []ProgressModel      `json:"models"`
}

// ProgressModel names a model working on the batch and its role.
type ProgressModel struct {
	Role     string `json:"role"` // writer or checker
	Key      string `json:"key"`
	Provider string `json:"provider"`
}

func progressModels(writer, checker string) []ProgressModel {
	var out []ProgressModel
	for _, m := range []ProgressModel{{Role: "writer", Key: writer}, {Role: "checker", Key: checker}} {
		if m.Key == "" {
			continue
		}
		m.Provider = string(ai.Models[m.Key].Provider)
		out = append(out, m)
	}
	return out
}

type ProgressSource struct {
	ID     string `json:"id"`
	NameEN string `json:"name_en"`
	NameAR string `json:"name_ar"`
	Facts  int    `json:"facts"`
}

const ideaStaleAfter = 10 * time.Minute

// ideaSlots bounds how many idea pipelines one API process runs at once.
var ideaSlots = make(chan struct{}, 16)

const batchColumns = `id, status, profile, coalesce(result, 'null'::jsonb), coalesce(progress, 'null'::jsonb), created_at`

func scanBatch(row pgx.Row) (IdeaBatch, error) {
	var b IdeaBatch
	err := row.Scan(&b.ID, &b.Status, &b.Profile, &b.Result, &b.Progress, &b.CreatedAt)
	return b, err
}

// GenerateIdeas reserves one idea batch and starts the pipeline in the
// background, returning the running batch at once; callers follow it with
// GetIdeaBatch. A batch row in state "running" is the reservation record, so
// a crash mid-run is released by SweepStaleIdeaBatches. Retrying with the
// same key, or asking again while a batch runs, returns that batch.
func (s *Service) GenerateIdeas(ctx context.Context, a *Access, ai assess.Completer, idempotencyKey string) (IdeaBatch, error) {
	if a.Plan.IdeaBatchesPerPeriod == 0 {
		return IdeaBatch{}, &Error{Status: http.StatusForbidden, Code: "PLAN_EXCLUDES_IDEAS"}
	}
	if !a.EmailVerified {
		return IdeaBatch{}, &Error{Status: http.StatusForbidden, Code: "EMAIL_NOT_VERIFIED"}
	}
	if n := len(idempotencyKey); n < 8 || n > 100 {
		return IdeaBatch{}, invalid("Idempotency-Key")
	}
	profile, err := s.GetProfile(ctx, a.UserID)
	if err != nil {
		return IdeaBatch{}, err
	}
	if profile == nil {
		return IdeaBatch{}, &Error{Status: http.StatusConflict, Code: "PROFILE_REQUIRED"}
	}
	profileJSON, _ := json.Marshal(profile)
	facts, err := s.marketFacts(ctx, profile.CountryCode)
	if err != nil {
		return IdeaBatch{}, err
	}
	today := time.Now().UTC()
	facts = assess.UsableFacts(facts, today)
	previous, err := s.previousTitles(ctx, a.WorkspaceID)
	if err != nil {
		return IdeaBatch{}, err
	}
	lessons, err := s.testLessons(ctx, a.WorkspaceID)
	if err != nil {
		return IdeaBatch{}, err
	}
	progress, err := s.initialProgress(ctx, profile.CountryCode, facts)
	if err != nil {
		return IdeaBatch{}, err
	}
	progressJSON, _ := json.Marshal(progress)

	select {
	case ideaSlots <- struct{}{}:
	default:
		return IdeaBatch{}, &Error{Status: http.StatusServiceUnavailable, Code: "IDEAS_BUSY"}
	}
	started := false
	defer func() {
		if !started {
			<-ideaSlots
		}
	}()

	var batch IdeaBatch
	var periodID string
	existing := false
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := lockWorkspace(ctx, tx, a.WorkspaceID); err != nil {
			return err
		}
		b, err := scanBatch(tx.QueryRow(ctx, `select `+batchColumns+` from idea_batches
			where workspace_id = $1 and (idempotency_key = $2 or status = 'running')
			order by (idempotency_key = $2) desc limit 1`, a.WorkspaceID, idempotencyKey))
		if err == nil {
			batch, existing = b, true
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if periodID, _, err = reserveQuota(ctx, tx, a, "idea_batch", a.Plan.IdeaBatchesPerPeriod); err != nil {
			return err
		}
		if batch, err = scanBatch(tx.QueryRow(ctx, `insert into idea_batches (workspace_id, user_id, idempotency_key, status, profile, prompt_version, quota_period_id, progress)
			values ($1, $2, $3, 'running', $4, $5, $6, $7) returning `+batchColumns,
			a.WorkspaceID, a.UserID, idempotencyKey, profileJSON, assess.IdeasPromptVersion, periodID, progressJSON)); err != nil {
			return err
		}
		return auth.Audit(ctx, tx, a.UserID, a.WorkspaceID, "ideas.request", batch.ID, "")
	})
	if err != nil || existing {
		return batch, err
	}

	// The run belongs to the batch, not the request: it outlives a closed tab.
	started = true
	run := context.WithoutCancel(ctx)
	go func() {
		defer func() { <-ideaSlots }()
		s.runIdeas(run, a, ai, batch.ID, periodID, assess.IdeaInput{Profile: *profile, Facts: facts, Previous: previous, Lessons: lessons, Today: today}, progress)
	}()
	return batch, nil
}

func (s *Service) runIdeas(ctx context.Context, a *Access, ai assess.Completer, batchID, periodID string, in assess.IdeaInput, progress IdeaProgress) {
	defer func() {
		if p := recover(); p != nil {
			slog.Error("idea pipeline panic", "batch", batchID, "panic", p)
			if _, err := s.settleIdeaBatch(ctx, a, batchID, periodID, &assess.IdeaResult{Status: "failed", FailureReason: "panic"}); err != nil && !isIdeasFailed(err) {
				slog.Error("settle idea batch", "batch", batchID, "err", err)
			}
		}
	}()
	report := func(st assess.IdeaStep) {
		progress.Stage, progress.Drafts, progress.Models = st.Stage, st.Drafts, progressModels(st.Writer, st.Checker)
		if progress.Drafts == nil {
			progress.Drafts = []assess.IdeaDraft{}
		}
		body, _ := json.Marshal(progress)
		if _, err := s.Pool.Exec(ctx, `update idea_batches set progress = $2 where id = $1 and status = 'running'`, batchID, body); err != nil {
			slog.Warn("save idea progress", "batch", batchID, "err", err)
		}
	}
	res := assess.GenerateIdeasReporting(ctx, ai, in, assess.DefaultLimits, report)
	if err := assess.SaveLedger(ctx, s.Pool, batchID, a.WorkspaceID, "idea_batch", res.PromptVersion, false, res.Ledger); err != nil {
		slog.Error("save idea ledger", "batch", batchID, "err", err)
	}
	if _, err := s.settleIdeaBatch(ctx, a, batchID, periodID, res); err != nil && !isIdeasFailed(err) {
		slog.Error("settle idea batch", "batch", batchID, "err", err)
	}
}

func isIdeasFailed(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == "IDEAS_FAILED"
}

// initialProgress lists the approved sources behind the facts the model will
// read, with a few sample figures for the waiting screen.
func (s *Service) initialProgress(ctx context.Context, country string, facts []assess.ContextFact) (IdeaProgress, error) {
	p := IdeaProgress{Stage: "reading", Country: country, FactCount: len(facts), Sources: []ProgressSource{}, SampleFacts: []assess.ContextFact{}, Drafts: []assess.IdeaDraft{},
		Models: progressModels(primaryModel(assess.StageIdeas), primaryModel(assess.StageIdeasCheck))}
	counts := map[string]int{}
	var order []string
	for _, f := range facts {
		if counts[f.SourceID] == 0 {
			order = append(order, f.SourceID)
		}
		counts[f.SourceID]++
	}
	rows, err := s.Pool.Query(ctx, `select id, name_en, name_ar from source_permissions where id = any($1)`, order)
	if err != nil {
		return p, err
	}
	names := map[string][2]string{}
	for rows.Next() {
		var id, en, ar string
		if err := rows.Scan(&id, &en, &ar); err != nil {
			rows.Close()
			return p, err
		}
		names[id] = [2]string{en, ar}
	}
	if err := rows.Err(); err != nil {
		return p, err
	}
	for _, id := range order {
		n := names[id]
		p.Sources = append(p.Sources, ProgressSource{ID: id, NameEN: n[0], NameAR: n[1], Facts: counts[id]})
	}
	// Spread the samples across sources so every source has figures to show.
	per := map[string]int{}
	for _, f := range facts {
		if len(p.SampleFacts) >= 12 {
			break
		}
		if per[f.SourceID] < 4 {
			per[f.SourceID]++
			p.SampleFacts = append(p.SampleFacts, f)
		}
	}
	return p, nil
}

func primaryModel(st assess.Stage) string {
	if cfg, ok := assess.Stages[st]; ok && len(cfg.Models) > 0 {
		return cfg.Models[0]
	}
	return ""
}

// testLessons lists the founder's recent decisions with their reasons and the
// idea they were about, newest first; the rationale is the founder's own words.
func (s *Service) testLessons(ctx context.Context, workspaceID string) ([]string, error) {
	rows, err := s.Pool.Query(ctx, `select d.decision, d.rationale, p.idea from decisions d
		join projects p on p.id = d.project_id and p.workspace_id = d.workspace_id
		where d.workspace_id = $1 order by d.decided_at desc limit 5`, workspaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (string, error) {
		var decision, rationale, idea string
		if err := r.Scan(&decision, &rationale, &idea); err != nil {
			return "", err
		}
		rationale = strings.TrimSpace(rationale)
		if n := []rune(rationale); len(n) > 400 {
			rationale = string(n[:400]) + "…"
		}
		return fmt.Sprintf("%s (decided: %s): %s", projectTitle(idea), decision, rationale), nil
	})
}

// previousTitles lists the English titles of this workspace's recent
// starters, so a new batch does not repeat them.
func (s *Service) previousTitles(ctx context.Context, workspaceID string) ([]string, error) {
	rows, err := s.Pool.Query(ctx, `select st->>'title_en' from (
		select result from idea_batches where workspace_id = $1 and status = 'completed' order by created_at desc limit 5
	) b, jsonb_array_elements(b.result->'starters') st`, workspaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// GetIdeaBatch returns one batch of the caller's workspace, including its
// live progress while running.
func (s *Service) GetIdeaBatch(ctx context.Context, a *Access, id string) (IdeaBatch, error) {
	b, err := scanBatch(s.Pool.QueryRow(ctx, `select `+batchColumns+` from idea_batches where id = $1 and workspace_id = $2`, id, a.WorkspaceID))
	if err != nil {
		return b, notFound(err)
	}
	return b, nil
}

func (s *Service) settleIdeaBatch(ctx context.Context, a *Access, batchID, periodID string, res *assess.IdeaResult) (IdeaBatch, error) {
	status := "failed"
	if res.Status == "completed" {
		status = "completed"
	} else {
		slog.Warn("idea batch failed", "batch", batchID, "reason", res.FailureReason)
	}
	// Removal reasons are short rule codes or checker sentences, not user content.
	for _, r := range res.Removed {
		slog.Info("idea starter removed", "batch", batchID, "reason", r.Reason)
	}
	// Customers see starters and cited facts; internal reasons stay in logs.
	public := map[string]any{"label": res.Label, "starters": res.Starters, "facts": res.Facts, "removed_count": len(res.Removed),
		"reviews": res.Reviews, "engine": map[string]any{"writer": res.Writer, "checker": res.Checker, "prompt_version": res.PromptVersion}}
	body, _ := json.Marshal(public)
	var b IdeaBatch
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update idea_batches set status = $2, result = $3, cost_usd = $4 where id = $1 and status = 'running'`,
			batchID, status, body, res.CostUSD)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil // already settled by the stale sweep
		}
		settle := `update quota_periods set reserved_count = reserved_count - 1 where id = $1`
		if status == "completed" {
			settle = `update quota_periods set reserved_count = reserved_count - 1, committed_count = committed_count + 1 where id = $1`
		}
		_, err = tx.Exec(ctx, settle, periodID)
		return err
	})
	if err != nil {
		return b, err
	}
	b, err = scanBatch(s.Pool.QueryRow(ctx, `select `+batchColumns+` from idea_batches where id = $1 and workspace_id = $2`, batchID, a.WorkspaceID))
	if err == nil && b.Status == "failed" {
		return b, &Error{Status: http.StatusBadGateway, Code: "IDEAS_FAILED"}
	}
	return b, err
}

// SweepStaleIdeaBatches fails batches stuck in "running" (process crashed)
// and releases their reservation.
func (s *Service) SweepStaleIdeaBatches(ctx context.Context) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `update idea_batches set status = 'failed'
			where status = 'running' and created_at < now() - make_interval(secs => $1) returning quota_period_id`, ideaStaleAfter.Seconds())
		if err != nil {
			return err
		}
		periods, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		for _, p := range periods {
			if _, err := tx.Exec(ctx, `update quota_periods set reserved_count = reserved_count - 1 where id = $1`, p); err != nil {
				return err
			}
		}
		return nil
	})
}

// ListIdeaBatches returns recent completed batches and, first, any batch
// still running, so a reloaded page can resume following it.
func (s *Service) ListIdeaBatches(ctx context.Context, a *Access) ([]IdeaBatch, error) {
	rows, err := s.Pool.Query(ctx, `select `+batchColumns+` from idea_batches
		where workspace_id = $1 and status in ('running', 'completed') order by status = 'running' desc, created_at desc limit 11`, a.WorkspaceID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (IdeaBatch, error) { return scanBatch(r) })
}

// AdoptStarter turns one starter into a private project. Its riskiest
// assumption and unknowns become untested assumptions and its first test a
// planned experiment; nothing is marked validated.
// AdoptedProject is the new project plus the two-week test it starts.
type AdoptedProject struct {
	Project
	ExperimentID *string `json:"experiment_id"`
}

func (s *Service) AdoptStarter(ctx context.Context, a *Access, batchID string, index int, locale string) (AdoptedProject, error) {
	var raw, profRaw []byte
	err := s.Pool.QueryRow(ctx, `select result, profile from idea_batches where id = $1 and workspace_id = $2 and status = 'completed'`, batchID, a.WorkspaceID).Scan(&raw, &profRaw)
	if err != nil {
		return AdoptedProject{}, notFound(err)
	}
	var result struct {
		Starters []assess.Starter `json:"starters"`
	}
	var prof assess.Profile
	if json.Unmarshal(raw, &result) != nil || json.Unmarshal(profRaw, &prof) != nil || index < 0 || index >= len(result.Starters) {
		return AdoptedProject{}, ErrNotFound
	}
	st := result.Starters[index]
	pick := func(arText, enText string) string {
		if locale == "en" {
			return strings.TrimSpace(enText)
		}
		return strings.TrimSpace(arText)
	}
	idea := pick(st.TitleAR, st.TitleEN) + "\n\n" + pick(st.ProblemAR, st.ProblemEN)
	if utf8.RuneCountInString(idea) < 50 {
		idea += "\n\n" + pick(st.FitAR, st.FitEN)
	}
	if utf8.RuneCountInString(idea) > 2000 {
		idea = string([]rune(idea)[:2000])
	}
	buyer := pick(st.BuyerAR, st.BuyerEN)
	if utf8.RuneCountInString(buyer) > 300 {
		buyer = string([]rune(buyer)[:300])
	}
	in := ProjectInput{Idea: idea, BuyerSegment: buyer, CountryCode: prof.CountryCode}
	if err := in.validate(); err != nil {
		return AdoptedProject{}, err
	}

	var p Project
	var experimentID *string
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := s.checkProjectCap(ctx, tx, a); err != nil {
			return err
		}
		var err error
		p, err = scanProject(tx.QueryRow(ctx, `insert into projects (workspace_id, idea, buyer_segment, country_code, created_by, origin_idea_batch_id, origin_idea_index)
			values ($1, $2, $3, $4, $5, $6, $7) returning `+projectCols, a.WorkspaceID, in.Idea, in.BuyerSegment, in.CountryCode, a.UserID, batchID, index))
		if err != nil {
			return err
		}
		assumptions := []struct{ text, risk string }{{pick(st.RiskiestAssumptionAR, st.RiskiestAssumptionEN), "high"}}
		unknowns := st.UnknownsAR
		if locale == "en" {
			unknowns = st.UnknownsEN
		}
		for i, u := range unknowns {
			if i >= 4 {
				break
			}
			assumptions = append(assumptions, struct{ text, risk string }{u, "medium"})
		}
		var riskiest *string
		for i, as := range assumptions {
			if t := strings.TrimSpace(as.text); utf8.RuneCountInString(t) >= 3 && utf8.RuneCountInString(t) <= 1000 {
				var id string
				if err := tx.QueryRow(ctx, `insert into assumptions (workspace_id, project_id, statement, risk) values ($1, $2, $3, $4) returning id`, a.WorkspaceID, p.ID, t, as.risk).Scan(&id); err != nil {
					return err
				}
				if i == 0 {
					riskiest = &id
				}
			}
		}
		// The starter's first test starts now as a two-week test of the
		// riskiest assumption, with its steps, target and first message.
		hyp, method, threshold := pick(st.RiskiestAssumptionAR, st.RiskiestAssumptionEN), pick(st.FirstTestAR, st.FirstTestEN), pick(st.SuccessThresholdAR, st.SuccessThresholdEN)
		if textLen(hyp, 3, 1000) && textLen(method, 2, 500) && textLen(threshold, 2, 500) {
			steps := st.StepsAR
			if locale == "en" {
				steps = st.StepsEN
			}
			var msg *string
			if m := pick(st.FirstMessageAR, st.FirstMessageEN); m != "" && utf8.RuneCountInString(m) <= 2000 {
				msg = &m
			}
			id, err := insertRunningTest(ctx, tx, a.WorkspaceID, p.ID, StartTestInput{Hypothesis: hyp, Method: method, SuccessThreshold: threshold,
				Steps: steps, FirstMessage: msg, AssumptionID: riskiest})
			if err != nil {
				return err
			}
			experimentID = &id
		}
		return auth.Audit(ctx, tx, a.UserID, a.WorkspaceID, "ideas.adopt", p.ID, "")
	})
	return AdoptedProject{Project: p, ExperimentID: experimentID}, err
}
