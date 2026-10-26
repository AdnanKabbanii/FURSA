package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/fursa/fursa/services/api/internal/ai"
	"github.com/fursa/fursa/services/api/internal/assess"
	"github.com/fursa/fursa/services/api/internal/db"
	"github.com/fursa/fursa/services/api/internal/workspace"
)

// ideas runs the real idea-starter pipeline against the database's approved
// market facts and prints every removal reason. It spends real credits.
func ideas(ctx context.Context, client *ai.Client, args []string) error {
	fs := flag.NewFlagSet("ideas", flag.ExitOnError)
	country := fs.String("country", "LB", "target country")
	dbURL := fs.String("db", os.Getenv("DATABASE_URL"), "Postgres URL with market data")
	fs.Parse(args)
	pool, err := db.Open(ctx, *dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	facts, err := (&workspace.Service{Pool: pool}).MarketFacts(ctx, *country)
	if err != nil {
		return err
	}
	hours, budget, goal := 15, "1k_5k", "side_income"
	interests := "restaurants and small shops"
	in := assess.IdeaInput{Profile: assess.Profile{CountryCode: *country, BudgetBand: &budget, Skills: []string{"sales", "software"}, WeeklyHours: &hours, Goal: &goal, Interests: &interests}, Facts: facts}
	res := assess.GenerateIdeas(ctx, client, in, assess.DefaultLimits)
	fmt.Printf("status=%s repaired=%v kept=%d removed=%d cost=$%.4f %dms facts=%d\n", res.Status, res.Repaired, len(res.Starters), len(res.Removed), res.CostUSD, res.DurationMS, len(facts))
	for _, r := range res.Removed {
		fmt.Printf("REMOVED %q: %s\n", r.Starter.TitleEN, r.Reason)
	}
	for _, s := range res.Starters {
		b, _ := json.Marshal(s)
		fmt.Printf("KEPT %s\n", b)
	}
	for _, e := range res.Ledger {
		fmt.Printf("  %-10s %-18s %-14s $%.5f %dms %s\n", e.Stage, e.Model, e.Outcome, e.CostUSD, e.LatencyMS, e.Detail)
	}
	return nil
}
