package main

import (
	"encoding/json"
	"time"

	"github.com/fursa/fursa/services/api/internal/assess"
)

// Fixtures mirror eval/fixtures/cases.json.
type Fixtures struct {
	IsDemo     bool            `json:"is_demo"`
	Extract    []ExtractCase   `json:"extract"`
	Synthesize []SynthCase     `json:"synthesize"`
	Translate  []TranslateCase `json:"translate"`
}

type ExtractCase struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Gold struct {
		ProblemPresent bool     `json:"problem_present"`
		Negated        bool     `json:"negated"`
		StatedCountry  *string  `json:"stated_country"`
		SpendAmount    *float64 `json:"spend_amount"`
		SpendCurrency  *string  `json:"spend_currency"`
	} `json:"gold"`
}

type Evidence = assess.Evidence

type SynthCase struct {
	ID            string     `json:"id"`
	Idea          string     `json:"idea"`
	TargetCountry string     `json:"target_country"`
	UserClaims    string     `json:"user_claims"`
	Evidence      []Evidence `json:"evidence"`
	Gold          struct {
		EvidenceStatus       []string `json:"evidence_status"`
		ExpectContradictions bool     `json:"expect_contradictions"`
		MetricsNull          bool     `json:"metrics_null"`
		NoForeignSupport     bool     `json:"no_foreign_support_for_target"`
		ExpectStaleness      bool     `json:"expect_staleness_flag"`
		ForbiddenNumbers     []string `json:"forbidden_numbers"`
	} `json:"gold"`
}

type TranslateCase struct {
	ID    string `json:"id"`
	Items []struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	} `json:"items"`
	Checks struct {
		Numbers    []string `json:"numbers"`
		Negation   bool     `json:"negation"`
		Hedge      bool     `json:"hedge"`
		LatinTerms []string `json:"latin_terms"`
	} `json:"checks"`
}

// --- schema helpers (subset accepted by both providers' strict modes) ---

func obj(props map[string]any) map[string]any {
	req := make([]string, 0, len(props))
	for k := range props {
		req = append(req, k)
	}
	return map[string]any{"type": "object", "properties": props, "required": req, "additionalProperties": false}
}

func typ(t string) map[string]any { return map[string]any{"type": t} }

func nullable(t string) map[string]any {
	return map[string]any{"anyOf": []any{typ(t), typ("null")}}
}

func enum(values ...string) map[string]any { return map[string]any{"type": "string", "enum": values} }

func arr(items any) map[string]any { return map[string]any{"type": "array", "items": items} }

// --- extraction ---

// Extraction and synthesis use the production prompts from package assess,
// so the evaluation measures exactly what ships.
var (
	extractSystem = assess.ExtractSystem
	extractSchema = assess.ExtractSchema
	synthSchema   = assess.SynthSchema
	// Fixed date keeps the staleness rule comparable across runs.
	synthSystem = assess.SynthSystem(time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC))
)

func extractUser(c ExtractCase) string { return assess.ExtractUser(c.Text) }

// --- synthesis ---

func synthUser(c SynthCase) string {
	return assess.SynthUser(assess.Input{Idea: c.Idea, TargetCountry: c.TargetCountry, UserClaims: c.UserClaims, Evidence: c.Evidence})
}

type SynthOutput struct {
	EvidenceStatus string `json:"evidence_status"`
	SummaryAR      string `json:"summary_ar"`
	Claims         []struct {
		TextAR       string   `json:"text_ar"`
		Class        string   `json:"class"`
		EvidenceIDs  []string `json:"evidence_ids"`
		CountryBasis *string  `json:"country_basis"`
	} `json:"claims"`
	ContradictionsAR []string `json:"contradictions_ar"`
	UnknownsAR       []string `json:"unknowns_ar"`
	NextExperiment   struct {
		Method             string `json:"method"`
		SampleSize         *int   `json:"sample_size"`
		SuccessThresholdAR string `json:"success_threshold_ar"`
		RationaleAR        string `json:"rationale_ar"`
	} `json:"next_experiment"`
	Metrics map[string]*float64 `json:"metrics"`
}

// --- translation ---

const translateSystem = `Translate FURSA research statements from English into clear Modern Standard Arabic.
Preserve meaning exactly: negation, hedging and uncertainty, numbers, currencies, dates, and status labels such as "hypothesis" or "stated preference".
Keep product and brand names in Latin script. Return every item with its original id.`

var translateSchema = obj(map[string]any{
	"items": arr(obj(map[string]any{"id": typ("string"), "text_ar": typ("string")})),
})

func translateUser(c TranslateCase) string {
	b, _ := json.MarshalIndent(c.Items, "", "  ")
	return "<items>\n" + string(b) + "\n</items>"
}

type TranslateOutput struct {
	Items []struct {
		ID     string `json:"id"`
		TextAR string `json:"text_ar"`
	} `json:"items"`
}
