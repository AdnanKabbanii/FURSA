package workspace

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fursa/fursa/services/api/internal/assess"
)

// Worker leases queued assessment jobs and runs the pipeline. A lease longer
// than the pipeline deadline means a crashed worker's job is picked up again
// after expiry; each job gets at most maxAttempts runs.
type Worker struct {
	Pool         *pgxpool.Pool
	AI           assess.Completer
	PollInterval time.Duration
	Limits       assess.Limits
}

const (
	leaseDuration = 6 * time.Minute
	maxAttempts   = 2
)

type leasedJob struct {
	ID, WorkspaceID, PeriodID string
	Input                     jobInput
}

func (w *Worker) Run(ctx context.Context) {
	if w.PollInterval == 0 {
		w.PollInterval = 2 * time.Second
	}
	slog.Info("assessment worker started")
	for {
		if err := w.failExhausted(ctx); err != nil && ctx.Err() == nil {
			slog.Error("fail exhausted jobs", "err", err)
		}
		if err := (&Service{Pool: w.Pool}).SweepStaleIdeaBatches(ctx); err != nil && ctx.Err() == nil {
			slog.Error("sweep idea batches", "err", err)
		}
		processed, err := w.RunOnce(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Error("worker", "err", err)
		}
		if processed {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(w.PollInterval):
		}
	}
}

// RunOnce leases and processes at most one job. It reports whether a job was found.
func (w *Worker) RunOnce(ctx context.Context) (bool, error) {
	var j leasedJob
	var raw []byte
	err := w.Pool.QueryRow(ctx, `update jobs set state = 'running', attempts = attempts + 1,
		lease_until = now() + make_interval(secs => $1), updated_at = now()
		where id = (select id from jobs
		            where (state = 'queued' or (state = 'running' and lease_until < now())) and attempts < $2
		            order by created_at for update skip locked limit 1)
		returning id, workspace_id, quota_period_id, input`, leaseDuration.Seconds(), maxAttempts).
		Scan(&j.ID, &j.WorkspaceID, &j.PeriodID, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(raw, &j.Input); err != nil {
		return true, w.finish(ctx, j, nil, "invalid job input")
	}

	var cancelled bool
	if err := w.Pool.QueryRow(ctx, `select cancel_requested from jobs where id = $1`, j.ID).Scan(&cancelled); err != nil {
		return true, err
	}
	if cancelled {
		return true, w.finish(ctx, j, nil, "")
	}

	limits := w.Limits
	if limits.MaxCostUSD == 0 {
		limits = assess.DefaultLimits
	}
	res := assess.Run(ctx, w.AI, j.Input.Input, limits)
	if err := assess.SaveLedger(ctx, w.Pool, j.ID, j.WorkspaceID, "assessment", res.PromptVersion, false, res.Ledger); err != nil {
		slog.Error("save ledger", "job", j.ID, "err", err)
	}
	return true, w.finish(ctx, j, res, "")
}

// finish stores the outcome and settles quota exactly once: a completed
// result commits the reserved unit, anything else releases it. A job that is
// no longer running (already settled elsewhere) is left alone.
func (w *Worker) finish(ctx context.Context, j leasedJob, res *assess.Result, inputErr string) error {
	return pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
		var state string
		var cancelRequested bool
		if err := tx.QueryRow(ctx, `select state, cancel_requested from jobs where id = $1 for update`, j.ID).Scan(&state, &cancelRequested); err != nil {
			return err
		}
		if state != "running" {
			return nil
		}
		release := `update quota_periods set reserved_count = reserved_count - 1 where id = $1`
		switch {
		case cancelRequested:
			if _, err := tx.Exec(ctx, release, j.PeriodID); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `update jobs set state = 'cancelled', finished_at = now(), updated_at = now(), lease_until = null where id = $1`, j.ID)
			return err
		case res == nil || res.Status != "completed":
			reason := inputErr
			if res != nil {
				reason = res.FailureReason
			}
			if res != nil {
				body, _ := json.Marshal(res)
				if _, err := tx.Exec(ctx, `insert into assessments (workspace_id, project_id, job_id, status, result, prompt_version, cost_usd)
					values ($1, $2, $3, 'failed', $4, $5, $6)`, j.WorkspaceID, j.Input.ProjectID, j.ID, body, res.PromptVersion, res.CostUSD); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, release, j.PeriodID); err != nil {
				return err
			}
			// The stored error is a generic code; provider details stay in logs.
			slog.Warn("assessment failed", "job", j.ID, "reason", reason)
			_, err := tx.Exec(ctx, `update jobs set state = 'failed', error = 'ASSESSMENT_FAILED', finished_at = now(), updated_at = now(), lease_until = null where id = $1`, j.ID)
			return err
		default:
			body, _ := json.Marshal(res)
			if _, err := tx.Exec(ctx, `insert into assessments (workspace_id, project_id, job_id, status, evidence_status, result, prompt_version, cost_usd)
				values ($1, $2, $3, 'completed', $4, $5, $6, $7)`, j.WorkspaceID, j.Input.ProjectID, j.ID, res.EvidenceStatus, body, res.PromptVersion, res.CostUSD); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `update quota_periods set reserved_count = reserved_count - 1, committed_count = committed_count + 1 where id = $1`, j.PeriodID); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `update jobs set state = 'completed', finished_at = now(), updated_at = now(), lease_until = null where id = $1`, j.ID)
			return err
		}
	})
}

// failExhausted settles jobs whose lease expired after the last allowed
// attempt (for example the worker crashed twice), releasing their quota.
func (w *Worker) failExhausted(ctx context.Context) error {
	return pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `update jobs set state = 'failed', error = 'ASSESSMENT_FAILED', finished_at = now(), updated_at = now(), lease_until = null
			where state = 'running' and lease_until < now() and attempts >= $1 returning quota_period_id`, maxAttempts)
		if err != nil {
			return err
		}
		periods, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		for _, p := range periods {
			if _, err := tx.Exec(ctx, `update quota_periods set reserved_count = reserved_count - 1 where id = $1`, p); err != nil {
				return err
			}
		}
		return nil
	})
}
