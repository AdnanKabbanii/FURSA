package assess

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Validate applies the deterministic rules that do not need a model:
// cited ids exist, observations cite evidence, foreign evidence does not
// support the target country, metrics stay unknown, prose carries no number
// absent from the evidence, and prose is Arabic.
func Validate(in Input, d Draft) []Violation {
	evByID := map[string]Evidence{}
	var evText strings.Builder
	for _, e := range in.Evidence {
		evByID[e.ID] = e
		evText.WriteString(e.Text + " " + e.ObservedOn + " ")
	}
	allowed := NumbersIn(evText.String())
	for i := 0; i <= len(in.Evidence)+1; i++ {
		allowed[strconv.Itoa(i)] = true
	}
	allowed["24"] = true // the staleness rule itself
	unsupportedNumbers := func(s string) []string {
		var out []string
		for n := range NumbersIn(StripReferences(s)) {
			if !allowed[n] {
				out = append(out, n)
			}
		}
		return out
	}

	var vs []Violation
	for i, c := range d.Claims {
		if c.Class == "observation" && len(c.EvidenceIDs) == 0 {
			vs = append(vs, Violation{Rule: "observation_uncited", Claim: i})
		}
		basis := ""
		if c.CountryBasis != nil {
			basis = strings.ToUpper(*c.CountryBasis)
		}
		for _, id := range c.EvidenceIDs {
			e, ok := evByID[id]
			if !ok {
				vs = append(vs, Violation{Rule: "invented_evidence_id", Claim: i, Detail: id})
				continue
			}
			if e.Country != in.TargetCountry && basis == in.TargetCountry {
				vs = append(vs, Violation{Rule: "cross_country_support", Claim: i, Detail: fmt.Sprintf("%s is %s evidence", id, e.Country)})
			}
		}
		if ns := unsupportedNumbers(c.TextAR); len(ns) > 0 {
			vs = append(vs, Violation{Rule: "unsupported_number", Claim: i, Detail: strings.Join(ns, ",")})
		}
	}
	if ns := unsupportedNumbers(d.SummaryAR); len(ns) > 0 {
		vs = append(vs, Violation{Rule: "unsupported_number", Claim: -1, Detail: "summary: " + strings.Join(ns, ",")})
	}
	for k, v := range d.Metrics {
		if v != nil {
			vs = append(vs, Violation{Rule: "metric_not_unknown", Claim: -1, Detail: fmt.Sprintf("%s=%v", k, *v)})
		}
	}
	if r := ArabicRatio(d.SummaryAR + " " + strings.Join(claimTexts(d.Claims), " ")); r < 0.6 {
		vs = append(vs, Violation{Rule: "not_arabic", Claim: -1, Detail: fmt.Sprintf("%.2f", r)})
	}
	return vs
}

// --- text helpers, shared with the evaluation harness ---

var numRe = regexp.MustCompile(`\d[\d,]*(\.\d+)?`)

// referenceRe matches evidence ids ("ev101") and business keys ("b51"),
// which are references rather than figures.
var referenceRe = regexp.MustCompile(`(?i)\b(ev|b)\d+`)

func StripReferences(s string) string { return referenceRe.ReplaceAllString(s, "") }

// NumbersIn returns the set of numbers in s after normalising Arabic-Indic
// digits and removing thousands separators ("1,500,000" -> "1500000").
func NumbersIn(s string) map[string]bool {
	out := map[string]bool{}
	for _, m := range numRe.FindAllString(NormalizeDigits(s), -1) {
		m = strings.TrimRight(strings.ReplaceAll(m, ",", ""), ".")
		if m != "" {
			out[m] = true
		}
	}
	return out
}

func NormalizeDigits(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '٠' && r <= '٩':
			return '0' + (r - '٠')
		case r >= '۰' && r <= '۹':
			return '0' + (r - '۰')
		case r == '٬':
			return ','
		case r == '٫':
			return '.'
		}
		return r
	}, s)
}

func ArabicRatio(s string) float64 {
	var ar, letters int
	for _, r := range s {
		if !unicode.IsLetter(r) {
			continue
		}
		letters++
		if unicode.Is(unicode.Arabic, r) {
			ar++
		}
	}
	if letters == 0 {
		return 0
	}
	return float64(ar) / float64(letters)
}
