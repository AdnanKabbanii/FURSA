package main

import (
	"context"
	"fmt"
	"sort"

	"github.com/fursa/fursa/services/api/internal/ai"
)

// smoke sends one tiny structured request to each model to confirm keys,
// model IDs and structured output work before spending on the full set.
func smoke(ctx context.Context, client *ai.Client) {
	keys := make([]string, 0, len(ai.Models))
	for k := range ai.Models {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	schema := map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"capital": map[string]any{"type": "string"}},
		"required":             []string{"capital"},
		"additionalProperties": false,
	}
	for _, k := range keys {
		res, err := client.Complete(ctx, k, ai.Request{
			System: "Answer in Arabic.", User: "What is the capital of Lebanon?",
			SchemaName: "smoke", Schema: schema, Effort: "low", MaxTokens: 2000,
		})
		status := "ok"
		if err != nil {
			status = "ERROR: " + err.Error()
		}
		fmt.Printf("%-18s %-6s in=%-4d out=%-4d $%.5f %5dms %s %s\n", k, res.StopReason, res.Usage.InputTokens, res.Usage.OutputTokens,
			res.CostUSD, res.Latency.Milliseconds(), res.Text, status)
	}
}
