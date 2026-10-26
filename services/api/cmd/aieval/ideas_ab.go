package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fursa/fursa/services/api/internal/ai"
	"github.com/fursa/fursa/services/api/internal/assess"
	"github.com/fursa/fursa/services/api/internal/db"
	"github.com/fursa/fursa/services/api/internal/workspace"
)

// ideasAB runs the real idea pipeline with each drafting model on the same
// DEMO founder profiles and saves everything (prompt input, kept and removed
// starters, cost, latency) for human review. The checker stays as configured.
// It spends real credits: about $0.01 per Luna run and $0.03 per Sol run.
func ideasAB(ctx context.Context, client *ai.Client, args []string) error {
	fs := flag.NewFlagSet("ideas-ab", flag.ExitOnError)
	dbURL := fs.String("db", os.Getenv("DATABASE_URL"), "Postgres URL with market data")
	models := fs.String("models", "gpt-6-luna,gpt-6.1-sol", "comma-separated drafting models")
	checker := fs.String("checker", "", "checking model (default: as configured)")
	out := fs.String("out", "eval/results/ideas-ab-"+time.Now().Format("20060102-1504")+".json", "output file")
	fs.Parse(args)
	pool, err := db.Open(ctx, *dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	svc := &workspace.Service{Pool: pool}

	profiles := demoProfiles()
	drafters := strings.Split(*models, ",")

	type run struct {
		Profile    string                  `json:"profile"`
		Drafter    string                  `json:"drafter"`
		Input      string                  `json:"input"`
		Status     string                  `json:"status"`
		Failure    string                  `json:"failure,omitempty"`
		Repaired   bool                    `json:"repaired"`
		Kept       []assess.Starter        `json:"kept"`
		Removed    []assess.RemovedStarter `json:"removed"`
		CostUSD    float64                 `json:"cost_usd"`
		DurationMS int64                   `json:"duration_ms"`
		Ledger     []assess.LedgerEntry    `json:"ledger"`
	}
	var runs []run
	original := assess.Stages[assess.StageIdeas]
	defer func() { assess.Stages[assess.StageIdeas] = original }()
	if *checker != "" {
		check := assess.Stages[assess.StageIdeasCheck]
		defer func() { assess.Stages[assess.StageIdeasCheck] = check }()
		c := check
		c.Models = []string{*checker}
		assess.Stages[assess.StageIdeasCheck] = c
	}
	for _, p := range profiles {
		facts, err := svc.MarketFacts(ctx, p.Profile.CountryCode)
		if err != nil {
			return err
		}
		in := assess.IdeaInput{Profile: p.Profile, Facts: facts}
		for _, d := range drafters {
			cfg := original
			cfg.Models = []string{d}
			assess.Stages[assess.StageIdeas] = cfg
			res := assess.GenerateIdeas(ctx, client, in, assess.DefaultLimits)
			runs = append(runs, run{Profile: p.Name, Drafter: d, Input: assess.IdeasUserForEval(in), Status: res.Status, Failure: res.FailureReason,
				Repaired: res.Repaired, Kept: res.Starters, Removed: res.Removed, CostUSD: res.CostUSD, DurationMS: res.DurationMS, Ledger: res.Ledger})
			fmt.Printf("%-48s %-12s %-9s kept=%d removed=%d repaired=%v $%.4f %ds facts=%d\n", p.Name, d, res.Status, len(res.Starters), len(res.Removed), res.Repaired, res.CostUSD, res.DurationMS/1000, len(facts))
			if err := save(*out, runs); err != nil {
				return err
			}
		}
	}
	return nil
}

func save(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(v, "", "  ")
	return os.WriteFile(path, b, 0o644)
}

// demoProfiles are the DEMO founders used by the idea comparisons.
func demoProfiles() []demoProfile {
	str := func(s string) *string { return &s }
	num := func(n int) *int { return &n }
	return []demoProfile{
		{"DEMO-1 Beirut seller with software skills", assess.Profile{CountryCode: "LB", BudgetBand: str("1k_5k"), Skills: []string{"sales", "software"}, WeeklyHours: num(15), Goal: str("side_income"), Interests: str("restaurants and small shops")}},
		{"DEMO-2 designer, tiny budget, no interests given", assess.Profile{CountryCode: "LB", BudgetBand: str("under_1k"), Skills: []string{"design", "marketing"}, WeeklyHours: num(10), Goal: str("exploring")}},
		{"DEMO-3 home cook and crafts", assess.Profile{CountryCode: "LB", BudgetBand: str("under_1k"), Skills: []string{"food", "crafts"}, WeeklyHours: num(20), Goal: str("side_income"), Interests: str("home-made food, women working from villages")}},
		{"DEMO-4 Saudi full-time founder", assess.Profile{CountryCode: "SA", BudgetBand: str("5k_20k"), Skills: []string{"software", "finance"}, WeeklyHours: num(40), Goal: str("full_time"), Interests: str("logistics for small businesses")}},
		{"DEMO-5 UAE teacher", assess.Profile{CountryCode: "AE", BudgetBand: str("1k_5k"), Skills: []string{"languages", "education", "customer_service"}, WeeklyHours: num(20), Goal: str("side_income"), Interests: str("tutoring, expat families")}},
	}
}

type demoProfile struct {
	Name    string
	Profile assess.Profile
}
