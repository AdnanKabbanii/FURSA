package assess

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/fursa/fursa/services/api/internal/ai"
)

type Stage string

const (
	StageExtract    Stage = "extract"
	StageSynthesize Stage = "synthesize"
	StageCheck      Stage = "check"
	StageTranslate  Stage = "translate"
)

// StageConfig lists models in order: the first is used, the next only when a
// provider call fails or returns unusable output. Choices follow the
// 2026-10-25 evaluation (docs/engineering/AI_MODEL_SELECTION.md).
type StageConfig struct {
	Models    []string
	Effort    string
	MaxTokens int64
}

var Stages = map[Stage]StageConfig{
	StageExtract:    {Models: []string{"gpt-6-luna", "claude-haiku-5-5"}, Effort: "low", MaxTokens: 4000},
	StageSynthesize: {Models: []string{"gpt-6-luna", "claude-sonnet-5-5"}, Effort: "medium", MaxTokens: 16000},
	StageCheck:      {Models: []string{"gpt-6.1-sol", "claude-sonnet-5-5"}, Effort: "medium", MaxTokens: 8000},
	StageTranslate:  {Models: []string{"gpt-6-luna", "claude-haiku-5-5"}, Effort: "low", MaxTokens: 8000},
}

// Limits bound one assessment. Defaults match AI_PIPELINE.md: $1 hard cost
// ceiling, 5-minute deadline, at most one repair.
type Limits struct {
	MaxCostUSD float64
	Deadline   time.Duration
	MaxRepairs int
}

var DefaultLimits = Limits{MaxCostUSD: 1.00, Deadline: 5 * time.Minute, MaxRepairs: 1}

// Completer is the provider adapter; *ai.Client satisfies it.
type Completer interface {
	Complete(ctx context.Context, modelKey string, req ai.Request) (ai.Response, error)
}

type LedgerEntry struct {
	Stage     Stage    `json:"stage"`
	Model     string   `json:"model"`
	Outcome   string   `json:"outcome"` // ok | provider_error | invalid_output
	Usage     ai.Usage `json:"usage"`
	CostUSD   float64  `json:"cost_usd"`
	LatencyMS int64    `json:"latency_ms"`
	RateCard  string   `json:"rate_card"`
	Detail    string   `json:"detail,omitempty"`
}

type Result struct {
	Status         string         `json:"status"` // completed | failed
	FailureReason  string         `json:"failure_reason,omitempty"`
	ReviewStatus   string         `json:"review_status"`
	EvidenceStatus string         `json:"evidence_status,omitempty"`
	Draft          *Draft         `json:"assessment_ar,omitempty"`
	English        *English       `json:"assessment_en,omitempty"`
	Removed        []RemovedClaim `json:"removed_claims,omitempty"`
	Repaired       bool           `json:"repaired"`
	PromptVersion  string         `json:"prompt_version"`
	Ledger         []LedgerEntry  `json:"ledger"`
	CostUSD        float64        `json:"cost_usd"`
	DurationMS     int64          `json:"duration_ms"`
}

var ErrBudgetExceeded = errors.New("assessment cost ceiling reached")

type runner struct {
	c      Completer
	limits Limits
	res    *Result
	// lastText is the raw text of the last successful reply, kept so a
	// caller can record a reply that parsed but had the wrong shape.
	lastText string
}

// call runs one stage, falling back to the next configured model when a
// provider fails or the output is not valid JSON for out. Every attempt,
// including failed ones, is recorded in the ledger with its cost.
func (r *runner) call(ctx context.Context, stage Stage, system, user, schemaName string, schema map[string]any, out any) error {
	cfg := Stages[stage]
	var lastErr error
	for _, model := range cfg.Models {
		if r.res.CostUSD >= r.limits.MaxCostUSD {
			return ErrBudgetExceeded
		}
		resp, err := r.c.Complete(ctx, model, ai.Request{
			System: system, User: user, SchemaName: schemaName, Schema: schema,
			Effort: cfg.Effort, MaxTokens: cfg.MaxTokens,
		})
		entry := LedgerEntry{Stage: stage, Model: model, Outcome: "ok", Usage: resp.Usage, CostUSD: resp.CostUSD,
			LatencyMS: resp.Latency.Milliseconds(), RateCard: ai.Models[model].RateCardRef}
		if err == nil {
			r.lastText = resp.Text
			if perr := json.Unmarshal([]byte(resp.Text), out); perr != nil {
				err = perr
				entry.Outcome = "invalid_output"
			}
		} else {
			entry.Outcome = "provider_error"
		}
		if err != nil {
			entry.Detail = err.Error()
		}
		r.res.Ledger = append(r.res.Ledger, entry)
		r.res.CostUSD += resp.CostUSD
		if err == nil {
			return nil
		}
		lastErr = err
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return fmt.Errorf("%s: all models failed: %w", stage, lastErr)
}

// Run produces one assessment. A failed result is returned with a nil error
// and Status "failed" when the pipeline itself ran but could not produce a
// valid result; the caller releases quota for failed results.
func Run(ctx context.Context, c Completer, in Input, limits Limits) *Result {
	start := time.Now()
	if in.Today.IsZero() {
		in.Today = time.Now().UTC()
	}
	res := &Result{ReviewStatus: "ai_assisted_unreviewed", PromptVersion: PromptVersion}
	ctx, cancel := context.WithTimeout(ctx, limits.Deadline)
	defer cancel()
	r := &runner{c: c, limits: limits, res: res}
	fail := func(reason string) *Result {
		res.Status, res.FailureReason, res.Draft, res.English = "failed", reason, nil, nil
		res.DurationMS = time.Since(start).Milliseconds()
		return res
	}

	system := SynthSystem(in.Today)
	var draft Draft
	if err := r.call(ctx, StageSynthesize, system, SynthUser(in), "assessment", SynthSchema, &draft); err != nil {
		return fail(err.Error())
	}

	var chk checkResult
	issues, err := r.review(ctx, in, draft, &chk)
	if err != nil {
		return fail(err.Error())
	}
	for attempt := 0; len(issues) > 0 && attempt < limits.MaxRepairs; attempt++ {
		prev, _ := json.Marshal(draft)
		var repaired Draft
		if err := r.call(ctx, StageSynthesize, system, repairUser(in, string(prev), issues), "assessment", SynthSchema, &repaired); err != nil {
			return fail(err.Error())
		}
		draft, res.Repaired = repaired, true
		if issues, err = r.review(ctx, in, draft, &chk); err != nil {
			return fail(err.Error())
		}
	}

	// Remove claims that still fail a rule or the support check. Problems not
	// tied to one claim cannot be removed, so the result fails instead of
	// being shown with unsupported content.
	bad := map[int]string{}
	for _, v := range Validate(in, draft) {
		switch {
		case v.Rule == "metric_not_unknown":
			draft.Metrics = map[string]*float64{"monthly_search_volume": nil, "market_size_usd": nil, "willingness_to_pay_usd_month": nil}
		case v.Claim >= 0:
			bad[v.Claim] = v.Rule + " " + v.Detail
		default:
			return fail("unresolved after repair: " + v.Rule + " " + v.Detail)
		}
	}
	for _, cc := range chk.Claims {
		if !cc.Supported && cc.Index >= 0 && cc.Index < len(draft.Claims) {
			if _, ok := bad[cc.Index]; !ok {
				bad[cc.Index] = "unsupported: " + cc.Reason
			}
		}
	}
	if !chk.SummarySupported {
		return fail("summary not supported by evidence after repair: " + chk.SummaryIssue)
	}
	kept := draft.Claims[:0:0]
	for i, c := range draft.Claims {
		if reason, ok := bad[i]; ok {
			res.Removed = append(res.Removed, RemovedClaim{Claim: c, Reason: reason})
			continue
		}
		kept = append(kept, c)
	}
	draft.Claims = kept

	var en English
	if err := r.call(ctx, StageTranslate, TranslateSystem, translateUser(draft), "translation", TranslateSchema, &en); err != nil {
		return fail(err.Error())
	}
	if len(en.ClaimsEN) != len(draft.Claims) {
		return fail(fmt.Sprintf("translation returned %d claims for %d", len(en.ClaimsEN), len(draft.Claims)))
	}

	res.Status, res.EvidenceStatus, res.Draft, res.English = "completed", draft.EvidenceStatus, &draft, &en
	res.DurationMS = time.Since(start).Milliseconds()
	return res
}

// review runs the deterministic rules and the model support check, and
// returns the problems to feed into a repair.
func (r *runner) review(ctx context.Context, in Input, d Draft, chk *checkResult) ([]string, error) {
	var issues []string
	for _, v := range Validate(in, d) {
		where := "summary"
		if v.Claim >= 0 {
			where = fmt.Sprintf("claim %d", v.Claim)
		}
		issues = append(issues, fmt.Sprintf("%s: %s %s", where, v.Rule, v.Detail))
	}
	b, _ := json.Marshal(d)
	*chk = checkResult{}
	if err := r.call(ctx, StageCheck, CheckSystem, checkUser(in, string(b)), "support_check", CheckSchema, chk); err != nil {
		return nil, err
	}
	for _, cc := range chk.Claims {
		if !cc.Supported {
			issues = append(issues, fmt.Sprintf("claim %d: not supported by its evidence: %s", cc.Index, cc.Reason))
		}
	}
	if !chk.SummarySupported {
		issues = append(issues, "summary: "+chk.SummaryIssue)
	}
	return issues, nil
}

// Extract classifies one raw observation note.
func Extract(ctx context.Context, c Completer, text string) (map[string]any, []LedgerEntry, error) {
	res := &Result{}
	r := &runner{c: c, limits: Limits{MaxCostUSD: 0.05}, res: res}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	var out map[string]any
	err := r.call(ctx, StageExtract, ExtractSystem, ExtractUser(text), "extraction", ExtractSchema, &out)
	return out, res.Ledger, err
}
