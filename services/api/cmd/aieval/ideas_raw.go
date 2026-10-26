package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/fursa/fursa/services/api/internal/ai"
	"github.com/fursa/fursa/services/api/internal/assess"
	"github.com/fursa/fursa/services/api/internal/db"
	"github.com/fursa/fursa/services/api/internal/workspace"
)

// ideasRaw runs the idea pipeline once for a DEMO profile with one drafting
// model and prints every raw model reply, for debugging output problems. It
// spends real credits.
func ideasRaw(ctx context.Context, client *ai.Client, args []string) error {
	fs := flag.NewFlagSet("ideas-raw", flag.ExitOnError)
	model := fs.String("model", "claude-sonnet-5-5", "drafting model key")
	dbURL := fs.String("db", os.Getenv("DATABASE_URL"), "Postgres URL with market data")
	fs.Parse(args)
	pool, err := db.Open(ctx, *dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	facts, err := (&workspace.Service{Pool: pool}).MarketFacts(ctx, "LB")
	if err != nil {
		return err
	}
	budget, goal, interests, hours := "1k_5k", "side_income", "restaurants and small shops", 15
	in := assess.IdeaInput{Profile: assess.Profile{CountryCode: "LB", BudgetBand: &budget, Skills: []string{"sales", "software"}, WeeklyHours: &hours, Goal: &goal, Interests: &interests}, Facts: facts}
	cfg := assess.Stages[assess.StageIdeas]
	cfg.Models = []string{*model}
	assess.Stages[assess.StageIdeas] = cfg
	res := assess.GenerateIdeas(ctx, logCompleter{client}, in, assess.DefaultLimits)
	fmt.Printf("status=%s kept=%d removed=%d repaired=%v\n", res.Status, len(res.Starters), len(res.Removed), res.Repaired)
	for _, r := range res.Removed {
		fmt.Printf("REMOVED %q: %s\n", r.Starter.TitleEN, r.Reason)
	}
	return nil
}

// logCompleter prints every request's schema name and raw reply.
type logCompleter struct{ c *ai.Client }

func (l logCompleter) Complete(ctx context.Context, model string, req ai.Request) (ai.Response, error) {
	resp, err := l.c.Complete(ctx, model, req)
	fmt.Printf("=== %s %s err=%v stop=%s out=%d\n%s\n", req.SchemaName, model, err, resp.StopReason, resp.Usage.OutputTokens, resp.Text)
	return resp, err
}
