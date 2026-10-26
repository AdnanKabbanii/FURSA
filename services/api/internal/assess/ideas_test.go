package assess

import (
	"context"
	"strings"
	"testing"
	"time"
)

func ideaInput() IdeaInput {
	hours := 15
	return IdeaInput{
		Profile: Profile{CountryCode: "LB", Skills: []string{"sales"}, WeeklyHours: &hours},
		Facts: []ContextFact{
			{ID: "f1", LabelEN: "Individuals using the internet (%)", Value: "80.6", Unit: "percent", Period: "2024", SourceName: "World Development Indicators"},
			{ID: "f2", LabelEN: "Pharmacies mapped", Value: "1030", Unit: "count", Period: "2026-10-25", SourceName: "OpenStreetMap"},
		},
		Today: time.Date(2026, 10, 26, 0, 0, 0, 0, time.UTC),
	}
}

func starter(title string, facts ...string) Starter {
	return Starter{
		TitleAR: "خدمة لتنظيم الطلبات", TitleEN: title, BuyerAR: "الصيدليات المستقلة", BuyerEN: "Independent pharmacies",
		ProblemAR: "قد تواجه الصيدليات صعوبة في تتبع النواقص.", ProblemEN: "Pharmacies may struggle to track stock-outs.",
		FitAR: "يناسب مهارات البيع لديك.", FitEN: "Fits your sales skills.", ContextFactIDs: facts,
		UnknownsAR: []string{"الاستعداد للدفع غير معروف"}, UnknownsEN: []string{"Willingness to pay is unknown"},
		RiskiestAssumptionAR: "الصيدليات تفقد مبيعات بسبب النواقص", RiskiestAssumptionEN: "Pharmacies lose sales to stock-outs",
		FirstTestAR: "مقابلة 10 صيدليات", FirstTestEN: "Interview 10 pharmacies",
		SuccessThresholdAR: "6 من 10 يذكرون خسارة", SuccessThresholdEN: "6 of 10 report a loss",
		StepsAR: []string{"زيارة 10 صيدليات", "عرض نموذج بسيط", "طلب عربون"}, StepsEN: []string{"Visit 10 pharmacies", "Show a simple sample", "Ask for a deposit"},
		ChannelsAR: []string{"الصيدليات القريبة"}, ChannelsEN: []string{"Nearby pharmacies"},
		FirstMessageAR: "مرحباً، كيف تتابعون النواقص اليوم؟", FirstMessageEN: "Hello, how do you track stock-outs today?",
		AlternativesAR: []string{"دفتر ورقي"}, AlternativesEN: []string{"A paper notebook"},
	}
}

func starterCheck(supported ...bool) map[string]any {
	var out []map[string]any
	for i, s := range supported {
		out = append(out, map[string]any{"index": i, "supported": s, "reason": "r"})
	}
	return map[string]any{"starters": out}
}

func TestIdeasUseRecommendedModelsAndKeepGoodStarters(t *testing.T) {
	f := &fake{script: map[string][]step{
		"idea_starters": {{body: map[string]any{"starters": []Starter{starter("A"), starter("B"), starter("C")}}}},
		"starter_check": {{body: starterCheck(true, true, true)}},
	}}
	res := GenerateIdeas(context.Background(), f, ideaInput(), DefaultLimits)
	if res.Status != "completed" || len(res.Starters) != 3 || res.Repaired || res.Label != "hypothesis_not_validated" {
		t.Fatalf("got %s, %d starters, repaired=%v, label=%s: %s", res.Status, len(res.Starters), res.Repaired, res.Label, res.FailureReason)
	}
	if got := strings.Join(f.calls, " "); got != "idea_starters@gpt-6.1-sol starter_check@claude-sonnet-5-5" {
		t.Fatalf("calls = %s", got)
	}
}

func TestIdeasRepairInventedFactThenDropPersistentOverclaim(t *testing.T) {
	invented := starter("A", "f99")
	overclaim := starter("B")
	overclaim.ProblemEN = "There is strong proven demand worth 50 million dollars."
	f := &fake{script: map[string][]step{
		"idea_starters": {
			{body: map[string]any{"starters": []Starter{invented, overclaim, starter("C")}}},
			{body: map[string]any{"starters": []Starter{starter("A"), overclaim, starter("C")}}},
		},
		// The checker keeps rejecting the overclaiming starter.
		"starter_check": {{body: starterCheck(true, false, true)}, {body: starterCheck(true, false, true)}},
	}}
	res := GenerateIdeas(context.Background(), f, ideaInput(), DefaultLimits)
	if res.Status != "completed" || !res.Repaired {
		t.Fatalf("status %s repaired=%v: %s", res.Status, res.Repaired, res.FailureReason)
	}
	if len(res.Starters) != 2 || len(res.Removed) != 1 || res.Removed[0].Starter.TitleEN != "B" {
		t.Fatalf("kept %d, removed %+v", len(res.Starters), res.Removed)
	}
}

func TestIdeasFailWhenNothingPasses(t *testing.T) {
	bad := starter("A")
	bad.TitleAR = "English only title" // not Arabic
	f := &fake{script: map[string][]step{
		"idea_starters": {{body: map[string]any{"starters": []Starter{bad, bad, bad}}}, {body: map[string]any{"starters": []Starter{bad, bad, bad}}}},
		"starter_check": {{body: starterCheck(true, true, true)}, {body: starterCheck(true, true, true)}},
	}}
	if res := GenerateIdeas(context.Background(), f, ideaInput(), DefaultLimits); res.Status != "failed" || len(res.Starters) != 0 {
		t.Fatalf("got %s with %d starters", res.Status, len(res.Starters))
	}
}

func TestValidateStarterRejectsNumbersOutsideFactsAndProfile(t *testing.T) {
	s := starter("A", "f2")
	s.FitEN = "With 15 hours a week you could reach the 1030 mapped pharmacies." // both allowed
	if p := ValidateStarter(ideaInput(), s); len(p) != 0 {
		t.Fatalf("allowed numbers flagged: %v", p)
	}
	s.ProblemEN = "A market of 40000 pharmacies." // invented
	if p := ValidateStarter(ideaInput(), s); len(p) == 0 {
		t.Fatal("invented number accepted")
	}
}

// Citing a figure is optional, but a cited figure is quoted in fit, the
// problem holds no figures, and success is a paid bar of at least two buyers
// out of those contacted.
func TestValidateStarterFiguresAndPaidThreshold(t *testing.T) {
	in := ideaInput()
	quoted := starter("A", "f1")
	quoted.FitEN = "With 80.6 percent online in 2024, sell through Facebook groups."
	for name, s := range map[string]Starter{"no citation": starter("A"), "quoted citation": quoted} {
		if p := ValidateStarter(in, s); len(p) != 0 {
			t.Errorf("%s flagged: %v", name, p)
		}
	}
	unquoted := starter("A", "f1")
	inProblem := quoted
	inProblem.ProblemEN = "Internet use was 80.6 percent in 2024; could owners need help?"
	for name, s := range map[string]Starter{"citation not quoted in fit": unquoted, "figure in problem": inProblem} {
		if p := ValidateStarter(in, s); len(p) == 0 {
			t.Errorf("%s accepted", name)
		}
	}
	for _, th := range []string{"A learner books and pays for a session", "1 of 10 learners pays", "12 of 10 owners pay"} {
		s := starter("A")
		s.SuccessThresholdEN = th
		if p := ValidateStarter(in, s); len(p) == 0 {
			t.Errorf("threshold %q accepted", th)
		}
	}
	s := starter("A")
	s.SuccessThresholdEN = "3 out of 15 owners pay a deposit"
	if p := ValidateStarter(in, s); len(p) != 0 {
		t.Errorf("good threshold flagged: %v", p)
	}
}

// A reply that parses but holds empty starters is recorded as invalid and
// asked for again, instead of reaching the founder as a blank card.
func TestIdeasRetryEmptyStarters(t *testing.T) {
	f := &fake{script: map[string][]step{
		"idea_starters": {
			{body: map[string]any{"starters": []Starter{{}}}},
			{body: map[string]any{"starters": []Starter{starter("A"), starter("B"), starter("C")}}},
		},
		"starter_check": {{body: starterCheck(true, true, true)}},
	}}
	res := GenerateIdeas(context.Background(), f, ideaInput(), DefaultLimits)
	if res.Status != "completed" || len(res.Starters) != 3 {
		t.Fatalf("got %s with %d starters: %s", res.Status, len(res.Starters), res.FailureReason)
	}
	if res.Ledger[0].Outcome != "invalid_output" || !strings.Contains(res.Ledger[0].Detail, "empty or incomplete") {
		t.Fatalf("empty reply not recorded: %+v", res.Ledger[0])
	}
}

// The model sees today's date, the founder in words and earlier suggestions to
// avoid. Figures older than their indicator allows and mapped counts too small
// to mean anything never reach it.
func TestIdeasInputForModel(t *testing.T) {
	budget, goal := "1k_5k", "side_income"
	in := ideaInput()
	in.Profile.BudgetBand, in.Profile.Goal = &budget, &goal
	in.Previous = []string{"Digital menus for cafés"}
	in.Facts = append(in.Facts,
		ContextFact{ID: "f3", LabelEN: "Unemployment rate (%)", Value: "11.3", Unit: "percent", Period: "2023", SourceName: "ILOSTAT"},
		ContextFact{ID: "f4", LabelEN: "Population", Value: "5800000", Unit: "people", Period: "2023", SourceName: "World Development Indicators", MaxAgeYears: 3},
		ContextFact{ID: "f5", LabelEN: "Coworking spaces mapped", Value: "0", Unit: "count", Period: "2026-10-26", SourceName: "OpenStreetMap"})
	in.Facts = UsableFacts(in.Facts, in.Today)
	text := ideasUser(in)
	for _, want := range []string{"Today's date: 26 October 2026", "Target country: Lebanon", "$1,000 to $5,000", "side income",
		"- Digital menus for cafés", "80.6 percent (2024)", "5800000 people (2023)", "Pharmacies mapped"} {
		if !strings.Contains(text, want) {
			t.Errorf("input lacks %q", want)
		}
	}
	// A volatile 2023 rate is past the 2-year default; the slow-moving 2023
	// population is within its 3 years.
	if strings.Contains(text, "11.3 percent") || strings.Contains(text, "Coworking") {
		t.Errorf("input kept a stale figure or a tiny mapped count:\n%s", text)
	}
}
