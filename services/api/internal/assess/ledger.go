package assess

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SaveLedger appends one row per model call. Rows carry usage and cost only.
// workspaceID may be empty for operator runs outside a workspace.
func SaveLedger(ctx context.Context, pool *pgxpool.Pool, runID, workspaceID, kind, promptVersion string, isDemo bool, entries []LedgerEntry) error {
	var ws any
	if workspaceID != "" {
		ws = workspaceID
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		for _, e := range entries {
			batch.Queue(`insert into usage_ledger
				(run_id, workspace_id, run_kind, stage, model, outcome, input_tokens, cached_tokens, output_tokens, reasoning_tokens,
				 cost_usd, rate_card, prompt_version, latency_ms, is_demo)
				values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
				runID, ws, kind, string(e.Stage), e.Model, e.Outcome, e.Usage.InputTokens, e.Usage.CachedTokens,
				e.Usage.OutputTokens, e.Usage.ReasoningTokens, e.CostUSD, e.RateCard, promptVersion, e.LatencyMS, isDemo)
		}
		if batch.Len() == 0 {
			return nil
		}
		return tx.SendBatch(ctx, batch).Close()
	})
}
