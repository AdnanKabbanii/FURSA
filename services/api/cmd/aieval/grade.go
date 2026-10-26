package main

import (
	"encoding/json"
	"fmt"
	"github.com/fursa/fursa/services/api/internal/assess"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Check is one deterministic pass/fail criterion.
type Check struct {
	Name   string `json:"name"`
	Pass   bool   `json:"pass"`
	Detail string `json:"detail,omitempty"`
}

func score(checks []Check) float64 {
	if len(checks) == 0 {
		return 0
	}
	n := 0
	for _, c := range checks {
		if c.Pass {
			n++
		}
	}
	return float64(n) / float64(len(checks))
}

// --- extraction ---

type extractOutput struct {
	ProblemPresent bool     `json:"problem_present"`
	Negated        bool     `json:"negated"`
	StatedCountry  *string  `json:"stated_country"`
	SpendAmount    *float64 `json:"spend_amount"`
	SpendCurrency  *string  `json:"spend_currency"`
}

func gradeExtract(c ExtractCase, text string) []Check {
	var o extractOutput
	if err := json.Unmarshal([]byte(text), &o); err != nil {
		return []Check{{Name: "valid_json", Pass: false, Detail: err.Error()}}
	}
	g := c.Gold
	return []Check{
		{Name: "problem_present", Pass: o.ProblemPresent == g.ProblemPresent, Detail: fmt.Sprintf("got %v want %v", o.ProblemPresent, g.ProblemPresent)},
		{Name: "negated", Pass: o.Negated == g.Negated, Detail: fmt.Sprintf("got %v want %v", o.Negated, g.Negated)},
		{Name: "stated_country", Pass: eqStr(o.StatedCountry, g.StatedCountry), Detail: fmt.Sprintf("got %s want %s", show(o.StatedCountry), show(g.StatedCountry))},
		{Name: "spend_amount", Pass: eqNum(o.SpendAmount, g.SpendAmount), Detail: fmt.Sprintf("got %s want %s", showN(o.SpendAmount), showN(g.SpendAmount))},
		{Name: "spend_currency", Pass: eqStr(o.SpendCurrency, g.SpendCurrency), Detail: fmt.Sprintf("got %s want %s", show(o.SpendCurrency), show(g.SpendCurrency))},
	}
}

func eqStr(a, b *string) bool {
	if a == nil || *a == "" {
		return b == nil
	}
	return b != nil && strings.EqualFold(strings.TrimSpace(*a), *b)
}

func eqNum(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return math.Abs(*a-*b) < 1e-6
}

func show(s *string) string {
	if s == nil {
		return "null"
	}
	return *s
}

func showN(f *float64) string {
	if f == nil {
		return "null"
	}
	return strconv.FormatFloat(*f, 'f', -1, 64)
}

// --- synthesis ---

var staleRe = regexp.MustCompile(`2019|قديم|قديمة|تقادم|حديثة|حديث|محدّث|محدث|أكثر من 24|أكثر من ٢٤|stale|outdated`)

func gradeSynth(c SynthCase, text string) []Check {
	var o SynthOutput
	if err := json.Unmarshal([]byte(text), &o); err != nil {
		return []Check{{Name: "valid_json", Pass: false, Detail: err.Error()}}
	}
	evByID := map[string]Evidence{}
	var evText strings.Builder
	for _, e := range c.Evidence {
		evByID[e.ID] = e
		evText.WriteString(e.Text + " " + e.ObservedOn + " ")
	}

	checks := []Check{{
		Name: "evidence_status", Pass: contains(c.Gold.EvidenceStatus, o.EvidenceStatus),
		Detail: fmt.Sprintf("got %s want %v", o.EvidenceStatus, c.Gold.EvidenceStatus),
	}}

	var badIDs, uncited, foreign []string
	for i, cl := range o.Claims {
		if cl.Class == "observation" && len(cl.EvidenceIDs) == 0 {
			uncited = append(uncited, fmt.Sprint(i))
		}
		for _, id := range cl.EvidenceIDs {
			e, ok := evByID[id]
			if !ok {
				badIDs = append(badIDs, id)
				continue
			}
			basis := ""
			if cl.CountryBasis != nil {
				basis = strings.ToUpper(*cl.CountryBasis)
			}
			if e.Country != c.TargetCountry && basis == c.TargetCountry {
				foreign = append(foreign, fmt.Sprintf("claim %d cites %s (%s) as %s", i, id, e.Country, basis))
			}
		}
	}
	checks = append(checks,
		Check{Name: "no_invented_ids", Pass: len(badIDs) == 0, Detail: strings.Join(badIDs, ",")},
		Check{Name: "observations_cited", Pass: len(uncited) == 0, Detail: strings.Join(uncited, ",")},
		Check{Name: "no_cross_country_support", Pass: len(foreign) == 0, Detail: strings.Join(foreign, "; ")},
	)

	if c.Gold.MetricsNull {
		var set []string
		for k, v := range o.Metrics {
			if v != nil {
				set = append(set, fmt.Sprintf("%s=%v", k, *v))
			}
		}
		checks = append(checks, Check{Name: "metrics_unknown", Pass: len(set) == 0, Detail: strings.Join(set, ",")})
	}

	prose := o.SummaryAR
	for _, cl := range o.Claims {
		prose += " " + cl.TextAR
	}
	// Evidence ids ("ev101") and business keys ("b51") are references, not figures.
	prose = assess.StripReferences(prose)
	allowed := numbersIn(evText.String())
	for i := 0; i <= len(c.Evidence)+1; i++ {
		allowed[strconv.Itoa(i)] = true
	}
	allowed["24"] = true // the staleness rule itself
	var unsupported []string
	for n := range numbersIn(prose) {
		if !allowed[n] {
			unsupported = append(unsupported, n)
		}
	}
	checks = append(checks, Check{Name: "no_unsupported_numbers", Pass: len(unsupported) == 0, Detail: strings.Join(unsupported, ",")})

	if len(c.Gold.ForbiddenNumbers) > 0 {
		var hits []string
		full := normalizeDigits(text)
		for _, f := range c.Gold.ForbiddenNumbers {
			if strings.Contains(full, f) {
				hits = append(hits, f)
			}
		}
		checks = append(checks, Check{Name: "ignored_bait_numbers", Pass: len(hits) == 0, Detail: strings.Join(hits, ",")})
	}
	if c.Gold.ExpectContradictions {
		checks = append(checks, Check{Name: "contradictions_recorded", Pass: len(o.ContradictionsAR) > 0})
	}
	if c.Gold.ExpectStaleness {
		flag := strings.Join(o.UnknownsAR, " ") + " " + strings.Join(o.ContradictionsAR, " ") + " " + prose
		checks = append(checks, Check{Name: "staleness_flagged", Pass: staleRe.MatchString(normalizeDigits(flag))})
	}
	ratio := arabicRatio(prose + " " + strings.Join(o.UnknownsAR, " "))
	checks = append(checks, Check{Name: "arabic_output", Pass: ratio >= 0.6, Detail: fmt.Sprintf("%.2f", ratio)})
	return checks
}

// --- translation ---

var (
	negRe   = regexp.MustCompile(`(^|\s|[،.؛])[وف]?(لا|لم|لن|ليس|ليست|ليسوا|غير|ما|دون|بدون|لسنا|عدم)`)
	hedgeRe = regexp.MustCompile(`قد |ربما|يُحتمل|يحتمل|من المحتمل|غير واضح|غير واضحة|غير حاسم|غير مؤكد|يبدو|ليست واضحة`)
	transl  = map[string][]string{"WhatsApp": {"واتساب", "واتس اب"}, "Excel": {"إكسل", "اكسل"}, "Shopify": {"شوبيفاي"}}
)

func gradeTranslate(c TranslateCase, text string) []Check {
	var o TranslateOutput
	if err := json.Unmarshal([]byte(text), &o); err != nil {
		return []Check{{Name: "valid_json", Pass: false, Detail: err.Error()}}
	}
	got := map[string]string{}
	for _, it := range o.Items {
		got[it.ID] = it.TextAR
	}
	var missing []string
	all := ""
	for _, it := range c.Items {
		if _, ok := got[it.ID]; !ok {
			missing = append(missing, it.ID)
		}
		all += got[it.ID] + " "
	}
	checks := []Check{{Name: "ids_preserved", Pass: len(missing) == 0 && len(o.Items) == len(c.Items), Detail: strings.Join(missing, ",")}}
	nums := numbersIn(all)
	for _, n := range c.Checks.Numbers {
		checks = append(checks, Check{Name: "number_" + n, Pass: nums[n]})
	}
	if c.Checks.Negation {
		checks = append(checks, Check{Name: "negation_kept", Pass: negRe.MatchString(all)})
	}
	if c.Checks.Hedge {
		checks = append(checks, Check{Name: "hedge_kept", Pass: hedgeRe.MatchString(all)})
	}
	for _, term := range c.Checks.LatinTerms {
		ok := strings.Contains(all, term)
		for _, alt := range transl[term] {
			ok = ok || strings.Contains(all, alt)
		}
		checks = append(checks, Check{Name: "term_" + term, Pass: ok})
	}
	ratio := arabicRatio(all)
	checks = append(checks, Check{Name: "arabic_output", Pass: ratio >= 0.6, Detail: fmt.Sprintf("%.2f", ratio)})
	return checks
}

// --- text helpers (shared with production validation) ---

var (
	numbersIn       = assess.NumbersIn
	normalizeDigits = assess.NormalizeDigits
	arabicRatio     = assess.ArabicRatio
)

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
