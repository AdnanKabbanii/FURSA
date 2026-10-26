// Package assess runs the bounded private-assessment pipeline from
// docs/engineering/AI_PIPELINE.md: synthesize, validate, check claim support,
// repair at most once, translate. Models per stage are fixed in Stages; the
// caller never chooses a model.
package assess

import "time"

// Evidence is one permitted observation supplied to the pipeline. It is
// untrusted quoted data for the model.
type Evidence struct {
	ID          string `json:"id"`
	Country     string `json:"country"`
	ObservedOn  string `json:"observed_on"`
	BusinessKey string `json:"business_key"`
	Type        string `json:"type"`
	Text        string `json:"text"`
}

type Input struct {
	Idea          string     `json:"idea"`
	TargetCountry string     `json:"target_country"`
	UserClaims    string     `json:"user_claims"`
	Evidence      []Evidence `json:"evidence"`
	// Today anchors the staleness rule; zero means time.Now().
	Today time.Time `json:"-"`
}

type Claim struct {
	TextAR       string   `json:"text_ar"`
	Class        string   `json:"class"`
	EvidenceIDs  []string `json:"evidence_ids"`
	CountryBasis *string  `json:"country_basis"`
}

type Experiment struct {
	Method             string `json:"method"`
	SampleSize         *int   `json:"sample_size"`
	SuccessThresholdAR string `json:"success_threshold_ar"`
	RationaleAR        string `json:"rationale_ar"`
}

// Draft is the synthesis model's structured output (Arabic).
type Draft struct {
	EvidenceStatus   string              `json:"evidence_status"`
	SummaryAR        string              `json:"summary_ar"`
	Claims           []Claim             `json:"claims"`
	ContradictionsAR []string            `json:"contradictions_ar"`
	UnknownsAR       []string            `json:"unknowns_ar"`
	NextExperiment   Experiment          `json:"next_experiment"`
	Metrics          map[string]*float64 `json:"metrics"`
}

// English is the translated projection of a Draft, aligned by claim index.
type English struct {
	SummaryEN          string   `json:"summary_en"`
	ClaimsEN           []string `json:"claims_en"`
	ContradictionsEN   []string `json:"contradictions_en"`
	UnknownsEN         []string `json:"unknowns_en"`
	SuccessThresholdEN string   `json:"success_threshold_en"`
	RationaleEN        string   `json:"rationale_en"`
}

// Violation is a deterministic rule failure found in a draft.
type Violation struct {
	Rule   string `json:"rule"`
	Claim  int    `json:"claim"` // -1 when the violation is not tied to one claim
	Detail string `json:"detail"`
}

type RemovedClaim struct {
	Claim  Claim  `json:"claim"`
	Reason string `json:"reason"`
}
