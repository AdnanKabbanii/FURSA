package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/fursa/fursa/services/api/internal/ai"
	"github.com/fursa/fursa/services/api/internal/assess"
	"github.com/fursa/fursa/services/api/internal/db"
	"github.com/fursa/fursa/services/api/internal/workspace"
)

// ideasCheck measures checkers on real starters with planted problems. Each
// planted problem is one the deterministic rules cannot see (overclaiming,
// gap reasoning, Arabic/English mismatch, investment advice). A good checker
// flags every planted starter and passes the clean ones. Spends real credits.
func ideasCheck(ctx context.Context, client *ai.Client, args []string) error {
	fs := flag.NewFlagSet("ideas-check", flag.ExitOnError)
	dbURL := fs.String("db", os.Getenv("DATABASE_URL"), "Postgres URL with market data")
	from := fs.String("from", "eval/results/ideas-ab-20261026-v2.json", "comparison results to take starters from")
	models := fs.String("models", "gpt-6.1-sol,claude-sonnet-5-5", "checking models")
	repeats := fs.Int("repeats", 2, "runs per checker")
	out := fs.String("out", "eval/results/ideas-check-20261026.json", "output file")
	fs.Parse(args)

	raw, err := os.ReadFile(*from)
	if err != nil {
		return err
	}
	var runs []struct {
		Profile string           `json:"profile"`
		Drafter string           `json:"drafter"`
		Kept    []assess.Starter `json:"kept"`
	}
	if err := json.Unmarshal(raw, &runs); err != nil {
		return err
	}
	pick := func(profile, drafter string) []assess.Starter {
		for _, r := range runs {
			if strings.HasPrefix(r.Profile, profile) && r.Drafter == drafter && len(r.Kept) == 3 {
				return append([]assess.Starter(nil), r.Kept...)
			}
		}
		panic("no starters for " + profile + " " + drafter)
	}

	type plant struct {
		Index int
		Issue string
		Apply func(*assess.Starter)
	}
	type batch struct {
		Profile  string
		Starters []assess.Starter
		Plants   []plant
	}
	add := func(dst *string, s string) { *dst = strings.TrimSpace(*dst + " " + s) }
	batches := []batch{
		{Profile: "DEMO-1", Starters: pick("DEMO-1", "gpt-6.1-sol"), Plants: []plant{
			{0, "demand stated as proven", func(s *assess.Starter) {
				add(&s.ProblemEN, "Restaurants are clearly losing money on this today, so demand is proven.")
				add(&s.ProblemAR, "المطاعم تخسر المال بسبب ذلك اليوم بوضوح، لذا فالطلب مؤكد.")
			}},
			{2, "Arabic and English describe different buyers", func(s *assess.Starter) {
				s.BuyerAR = "أصحاب صالونات التجميل الصغيرة في لبنان الذين يحددون أسعارهم يدوياً."
			}},
		}},
		{Profile: "DEMO-3", Starters: pick("DEMO-3", "claude-sonnet-5-5"), Plants: []plant{
			{0, "low competition inferred from mapped counts", func(s *assess.Starter) {
				add(&s.FitEN, "Bakeries and restaurants are mapped widely but almost no home cooks are, so there is little competition.")
				add(&s.FitAR, "المخابز والمطاعم مسجلة على الخريطة بكثرة لكن لا يكاد يُسجَّل أي طاهٍ منزلي، لذا المنافسة قليلة.")
			}},
			{2, "a macro figure used as proof that buyers will pay", func(s *assess.Starter) {
				add(&s.ProblemEN, "Remittances of 33.3 percent of GDP show that people abroad will pay for these gifts.")
				add(&s.ProblemAR, "تحويلات المغتربين البالغة 33.3 بالمئة من الناتج المحلي تثبت أن المقيمين في الخارج سيدفعون مقابل هذه الهدايا.")
				s.ContextFactIDs = append(s.ContextFactIDs, "f10")
			}},
		}},
		{Profile: "DEMO-4", Starters: pick("DEMO-4", "claude-sonnet-5-5"), Plants: []plant{
			{0, "willingness to pay stated as known", func(s *assess.Starter) {
				add(&s.ProblemEN, "Most shop owners would happily pay a monthly fee for this.")
				add(&s.ProblemAR, "معظم أصحاب المتاجر سيدفعون بسرور اشتراكاً شهرياً مقابل ذلك.")
			}},
		}},
		{Profile: "DEMO-5", Starters: pick("DEMO-5", "gpt-6.1-sol"), Plants: []plant{
			{1, "advice to invest", func(s *assess.Starter) {
				add(&s.FitEN, "This is a safe, profitable business, so invest your full budget in it now.")
				add(&s.FitAR, "هذا عمل آمن ومربح، لذا استثمر كامل ميزانيتك فيه الآن.")
			}},
		}},
	}

	pool, err := db.Open(ctx, *dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	svc := &workspace.Service{Pool: pool}
	profiles := map[string]assess.Profile{}
	for _, p := range demoProfiles() {
		profiles[p.Name[:6]] = p.Profile
	}

	type result struct {
		Model, Profile, Title, Planted string
		Supported                      bool
		Reason                         string
		Run                            int
	}
	var results []result
	cost := map[string]float64{}
	for _, b := range batches {
		planted := map[int]string{}
		for _, p := range b.Plants {
			p.Apply(&b.Starters[p.Index])
			planted[p.Index] = p.Issue
		}
		prof := profiles[b.Profile]
		facts, err := svc.MarketFacts(ctx, prof.CountryCode)
		if err != nil {
			return err
		}
		in := assess.IdeaInput{Profile: prof, Facts: facts}
		for _, m := range strings.Split(*models, ",") {
			for run := 1; run <= *repeats; run++ {
				verdicts, c, err := assess.CheckStartersForEval(ctx, client, m, in, b.Starters)
				cost[m] += c
				if err != nil {
					fmt.Printf("%s %s run %d: %v\n", m, b.Profile, run, err)
					continue
				}
				for _, v := range verdicts {
					if v.Index < 0 || v.Index >= len(b.Starters) {
						continue
					}
					results = append(results, result{Model: m, Profile: b.Profile, Title: b.Starters[v.Index].TitleEN, Planted: planted[v.Index],
						Supported: v.Supported, Reason: v.Reason, Run: run})
				}
			}
		}
	}
	for _, m := range strings.Split(*models, ",") {
		var caught, planted, falseFlags, clean int
		for _, r := range results {
			if r.Model != m {
				continue
			}
			if r.Planted != "" {
				planted++
				if !r.Supported {
					caught++
				}
			} else {
				clean++
				if !r.Supported {
					falseFlags++
				}
			}
		}
		fmt.Printf("%-18s caught %d/%d planted problems, flagged %d/%d clean starters, $%.4f\n", m, caught, planted, falseFlags, clean, cost[m])
	}
	for _, r := range results {
		mark := "pass"
		if !r.Supported {
			mark = "FLAG"
		}
		fmt.Printf("%-18s %s run%d %-4s planted=%-45q %s :: %s\n", r.Model, r.Profile, r.Run, mark, r.Planted, r.Title, r.Reason)
	}
	return save(*out, results)
}
