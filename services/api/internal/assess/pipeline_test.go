package assess

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/fursa/fursa/services/api/internal/ai"
)

// fake replays scripted responses per schema name and records which model
// served each call.
type fake struct {
	script map[string][]step // schema name -> responses in call order
	calls  []string          // "schema@model"
}

type step struct {
	model string // only answer when this model is asked; others get a provider error
	body  any
	cost  float64
}

func (f *fake) Complete(_ context.Context, model string, req ai.Request) (ai.Response, error) {
	f.calls = append(f.calls, req.SchemaName+"@"+model)
	q := f.script[req.SchemaName]
	if len(q) == 0 {
		return ai.Response{}, errors.New("unscripted call " + req.SchemaName)
	}
	s := q[0]
	if s.model != "" && s.model != model {
		return ai.Response{CostUSD: 0.001}, errors.New("provider down")
	}
	f.script[req.SchemaName] = q[1:]
	b, _ := json.Marshal(s.body)
	return ai.Response{Text: string(b), CostUSD: s.cost}, nil
}

var lb = "LB"

func input() Input {
	return Input{
		Idea: "Order inbox for home food sellers", TargetCountry: "LB",
		Today: time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC),
		Evidence: []Evidence{
			{ID: "ev1", Country: "LB", ObservedOn: "2026-09-01", BusinessKey: "b1", Text: "Home baker loses two hours a day copying WhatsApp orders; forgot 3 orders."},
			{ID: "ev2", Country: "AE", ObservedOn: "2026-09-02", BusinessKey: "b2", Text: "Dubai caterer uses a spreadsheet and is satisfied."},
		},
	}
}

func draft(claims ...Claim) Draft {
	return Draft{
		EvidenceStatus: "insufficient", SummaryAR: "توجد مقابلة واحدة من لبنان فقط، وهي غير كافية.",
		Claims: claims, ContradictionsAR: []string{}, UnknownsAR: []string{"مدى انتشار المشكلة"},
		NextExperiment: Experiment{Method: "interviews", SuccessThresholdAR: "عتبة", RationaleAR: "سبب"},
		Metrics:        map[string]*float64{"market_size_usd": nil},
	}
}

var goodClaim = Claim{TextAR: "أفادت خبّازة منزلية بأنها نسيت 3 طلبات.", Class: "observation", EvidenceIDs: []string{"ev1"}, CountryBasis: &lb}

func check(supported ...bool) map[string]any {
	var cs []map[string]any
	for i, s := range supported {
		cs = append(cs, map[string]any{"index": i, "supported": s, "reason": "r"})
	}
	return map[string]any{"claims": cs, "summary_supported": true, "summary_issue": ""}
}

func translation(n int) English {
	return English{SummaryEN: "One Lebanese interview only.", ClaimsEN: make([]string, n), UnknownsEN: []string{"x"}}
}

func TestStagesUseRecommendedModels(t *testing.T) {
	f := &fake{script: map[string][]step{
		"assessment":    {{body: draft(goodClaim)}},
		"support_check": {{body: check(true)}},
		"translation":   {{body: translation(1)}},
	}}
	res := Run(context.Background(), f, input(), DefaultLimits)
	if res.Status != "completed" {
		t.Fatalf("status %s: %s", res.Status, res.FailureReason)
	}
	want := "assessment@gpt-6-luna support_check@gpt-6.1-sol translation@gpt-6-luna"
	if got := strings.Join(f.calls, " "); got != want {
		t.Fatalf("calls = %s, want %s", got, want)
	}
	if res.ReviewStatus != "ai_assisted_unreviewed" || res.PromptVersion == "" {
		t.Fatalf("missing review status or prompt version: %+v", res)
	}
}

func TestFallsBackWhenPrimaryProviderFails(t *testing.T) {
	f := &fake{script: map[string][]step{
		"assessment":    {{model: "claude-sonnet-5-5", body: draft(goodClaim)}},
		"support_check": {{body: check(true)}},
		"translation":   {{body: translation(1)}},
	}}
	res := Run(context.Background(), f, input(), DefaultLimits)
	if res.Status != "completed" {
		t.Fatalf("status %s: %s", res.Status, res.FailureReason)
	}
	if res.Ledger[0].Model != "gpt-6-luna" || res.Ledger[0].Outcome != "provider_error" || res.Ledger[1].Model != "claude-sonnet-5-5" {
		t.Fatalf("failed attempt not recorded before fallback: %+v", res.Ledger[:2])
	}
}

func TestRepairsOnceThenRemovesStillUnsupportedClaims(t *testing.T) {
	invented := Claim{TextAR: "ادعاء", Class: "observation", EvidenceIDs: []string{"ev99"}, CountryBasis: &lb}
	foreign := Claim{TextAR: "مموّنو الحفلات راضون.", Class: "observation", EvidenceIDs: []string{"ev2"}, CountryBasis: &lb}
	f := &fake{script: map[string][]step{
		// First draft cites an invented id; the repair drops it but keeps a
		// claim that uses Dubai evidence for Lebanon, which must be removed.
		"assessment":    {{body: draft(goodClaim, invented)}, {body: draft(goodClaim, foreign)}},
		"support_check": {{body: check(true, false)}, {body: check(true, true)}},
		"translation":   {{body: translation(1)}},
	}}
	res := Run(context.Background(), f, input(), DefaultLimits)
	if res.Status != "completed" || !res.Repaired {
		t.Fatalf("status %s repaired=%v: %s", res.Status, res.Repaired, res.FailureReason)
	}
	if len(res.Draft.Claims) != 1 || len(res.Removed) != 1 || !strings.HasPrefix(res.Removed[0].Reason, "cross_country_support") {
		t.Fatalf("kept %d, removed %+v", len(res.Draft.Claims), res.Removed)
	}
	if n := strings.Count(strings.Join(f.calls, " "), "assessment@"); n != 2 {
		t.Fatalf("synthesis ran %d times, want 2 (one repair)", n)
	}
}

func TestUnsupportedSummaryNumberFailsWithoutTranslating(t *testing.T) {
	d := draft(goodClaim)
	d.SummaryAR = "حجم السوق 200 مليون دولار."
	f := &fake{script: map[string][]step{
		"assessment":    {{body: d}, {body: d}},
		"support_check": {{body: check(true)}, {body: check(true)}},
	}}
	res := Run(context.Background(), f, input(), DefaultLimits)
	if res.Status != "failed" || res.Draft != nil || !strings.Contains(res.FailureReason, "unsupported_number") {
		t.Fatalf("got status %s reason %q", res.Status, res.FailureReason)
	}
	if strings.Contains(strings.Join(f.calls, " "), "translation@") {
		t.Fatal("translated a failed result")
	}
}

func TestStopsAtCostCeiling(t *testing.T) {
	f := &fake{script: map[string][]step{
		"assessment":    {{body: draft(goodClaim), cost: 0.80}},
		"support_check": {{body: check(true), cost: 0.30}},
		"translation":   {{body: translation(1)}},
	}}
	res := Run(context.Background(), f, input(), DefaultLimits)
	if res.Status != "failed" || !strings.Contains(res.FailureReason, ErrBudgetExceeded.Error()) {
		t.Fatalf("got status %s reason %q cost %.2f", res.Status, res.FailureReason, res.CostUSD)
	}
}

func TestValidateForcesUnknownMetricsAndFlagsInventedNumbers(t *testing.T) {
	size := 5e7
	d := draft(Claim{TextAR: "قال 40 بالمئة من الأهالي ذلك.", Class: "inference", EvidenceIDs: []string{"ev1"}, CountryBasis: &lb})
	d.Metrics["market_size_usd"] = &size
	rules := map[string]bool{}
	for _, v := range Validate(input(), d) {
		rules[v.Rule] = true
	}
	if !rules["metric_not_unknown"] || !rules["unsupported_number"] {
		t.Fatalf("violations = %v", rules)
	}
}
