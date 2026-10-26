package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fursa/fursa/services/api/internal/ai"
	"github.com/fursa/fursa/services/api/internal/assess"
	"github.com/fursa/fursa/services/api/internal/config"
)

// assessFile is the input for `fursa assess`. Evidence must be permitted for
// AI processing; DEMO inputs must say so and stay out of research metrics.
type assessFile struct {
	assess.Input
	IsDemo bool `json:"is_demo"`
}

// runAssess runs one bounded assessment from a file. It is an operator tool
// until accounts, workspaces and quota exist (BACKLOG B04, B12); there is
// deliberately no public HTTP endpoint that spends model credits.
func runAssess(ctx context.Context, pool *pgxpool.Pool, cfg config.Config, args []string) error {
	fs := flag.NewFlagSet("assess", flag.ExitOnError)
	in := fs.String("in", "", "input JSON: idea, target_country, user_claims, evidence[], is_demo")
	out := fs.String("out", "", "write the result JSON here (default: stdout)")
	fs.Parse(args)
	if *in == "" {
		return errors.New("-in is required")
	}
	if cfg.OpenAIKey == "" && cfg.AnthropicKey == "" {
		return errors.New("set OPENAI_API_KEY and/or ANTHROPIC_API_KEY (or .env.local in development)")
	}
	raw, err := os.ReadFile(*in)
	if err != nil {
		return err
	}
	var file assessFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return fmt.Errorf("%s: %w", *in, err)
	}
	if file.Idea == "" || file.TargetCountry == "" {
		return errors.New("input needs idea and target_country")
	}

	client := ai.NewClient(cfg.AnthropicKey, cfg.OpenAIKey)
	res := assess.Run(ctx, client, file.Input, assess.DefaultLimits)

	runID := newUUID()
	if err := assess.SaveLedger(ctx, pool, runID, "", "assessment", res.PromptVersion, file.IsDemo, res.Ledger); err != nil {
		return fmt.Errorf("save usage ledger: %w", err)
	}

	body, _ := json.MarshalIndent(struct {
		RunID  string `json:"run_id"`
		IsDemo bool   `json:"is_demo"`
		*assess.Result
	}{runID, file.IsDemo, res}, "", "  ")
	if *out == "" {
		fmt.Println(string(body))
	} else if err := os.WriteFile(*out, body, 0o644); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "run %s: %s", runID, res.Status)
	if res.Status == "completed" {
		fmt.Fprintf(os.Stderr, ", evidence %s, %d claims kept, %d removed, repaired=%v",
			res.EvidenceStatus, len(res.Draft.Claims), len(res.Removed), res.Repaired)
	} else {
		fmt.Fprintf(os.Stderr, " (%s)", res.FailureReason)
	}
	fmt.Fprintf(os.Stderr, "; %d model calls, $%.4f, %.1fs\n", len(res.Ledger), res.CostUSD, float64(res.DurationMS)/1000)
	for _, e := range res.Ledger {
		fmt.Fprintf(os.Stderr, "  %-10s %-18s %-14s $%.5f %dms\n", e.Stage, e.Model, e.Outcome, e.CostUSD, e.LatencyMS)
	}
	return nil
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
