package main

import (
	"fmt"
	"sort"
	"strings"
)

type agg struct {
	n, errors, fullPass    int
	score, cost, judgeCost float64
	latencies              []int64
	outTokens              int64
	judge                  map[string]map[string][]float64 // judge -> dimension -> scores
}

func (a *agg) add(r *Result) {
	a.n++
	a.cost += r.CostUSD
	a.judgeCost += r.JudgeCost
	a.latencies = append(a.latencies, r.LatencyMS)
	a.outTokens += r.Usage.OutputTokens
	if r.Error != "" {
		a.errors++
		return
	}
	a.score += r.Score
	if r.Score == 1 {
		a.fullPass++
	}
	for jm, s := range r.Judges {
		if a.judge == nil {
			a.judge = map[string]map[string][]float64{}
		}
		if a.judge[jm] == nil {
			a.judge[jm] = map[string][]float64{}
		}
		for dim, v := range s {
			if f, ok := v.(float64); ok {
				a.judge[jm][dim] = append(a.judge[jm][dim], f)
			}
		}
	}
}

func pct(xs []int64, p float64) int64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]int64(nil), xs...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	i := int(p * float64(len(s)-1))
	return s[i]
}

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	t := 0.0
	for _, x := range xs {
		t += x
	}
	return t / float64(len(xs))
}

func buildReport(models []string, results []*Result) string {
	byTask := map[string]map[string]*agg{}
	for _, r := range results {
		if byTask[r.Task] == nil {
			byTask[r.Task] = map[string]*agg{}
		}
		if byTask[r.Task][r.Model] == nil {
			byTask[r.Task][r.Model] = &agg{}
		}
		byTask[r.Task][r.Model].add(r)
	}

	var b strings.Builder
	b.WriteString("# Model evaluation (DEMO fixtures)\n\n")
	b.WriteString("Deterministic score = share of rule checks passed (mean over cases). Judge scores are 1-5 from blind graders; they are provisional until a native Arabic reviewer checks a sample.\n\n")

	for _, task := range []string{"extract", "synth", "translate"} {
		t := byTask[task]
		if t == nil {
			continue
		}
		fmt.Fprintf(&b, "## %s\n\n", task)
		header := "| Model | Det. score | All checks pass | Errors | Avg cost/call | p50 / p90 latency | Avg output tokens |"
		sep := "| --- | --- | --- | --- | --- | --- | --- |"
		dims := []string{}
		if task == "synth" {
			dims = []string{"support", "calibration", "experiment", "arabic", "unsupported_claims"}
		} else if task == "translate" {
			dims = []string{"faithfulness", "fluency"}
		}
		for _, d := range dims {
			header += " " + d + " (Opus / Sol) |"
			sep += " --- |"
		}
		b.WriteString(header + "\n" + sep + "\n")
		for _, m := range models {
			a := t[m]
			if a == nil {
				continue
			}
			ok := a.n - a.errors
			det := 0.0
			if ok > 0 {
				det = a.score / float64(ok)
			}
			fmt.Fprintf(&b, "| %s | %.0f%% | %d/%d | %d | $%.4f | %.1fs / %.1fs | %d |", m, det*100, a.fullPass, a.n, a.errors,
				a.cost/float64(a.n), float64(pct(a.latencies, 0.5))/1000, float64(pct(a.latencies, 0.9))/1000, a.outTokens/int64(a.n))
			for _, d := range dims {
				fmt.Fprintf(&b, " %.2f / %.2f |", mean(a.judge["claude-opus-5-5"][d]), mean(a.judge["gpt-6.1-sol"][d]))
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	b.WriteString("## Failed checks\n\n")
	for _, r := range results {
		var fails []string
		for _, c := range r.Checks {
			if !c.Pass {
				fails = append(fails, fmt.Sprintf("%s (%s)", c.Name, c.Detail))
			}
		}
		if r.Error != "" {
			fails = append(fails, "ERROR: "+r.Error)
		}
		if len(fails) > 0 {
			fmt.Fprintf(&b, "- %s / %s / %s: %s\n", r.Task, r.CaseID, r.Model, strings.Join(fails, "; "))
		}
	}

	total, judgeTotal := 0.0, 0.0
	for _, r := range results {
		total += r.CostUSD
		judgeTotal += r.JudgeCost
	}
	fmt.Fprintf(&b, "\nCandidate spend $%.3f; judge spend $%.3f.\n", total, judgeTotal)
	return b.String()
}
