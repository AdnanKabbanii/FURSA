-- Append-only record of every model call, including failed attempts, so real
-- per-assessment cost can be measured (BACKLOG B14). It stores token counts
-- and cost only: never prompts, evidence or outputs.
create table usage_ledger (
  id               bigint generated always as identity primary key,
  run_id           uuid not null,
  run_kind         text not null check (run_kind in ('assessment', 'extraction')),
  -- Set once assessments run inside private workspaces (B04/B12).
  workspace_id     uuid,
  stage            text not null,
  model            text not null,
  outcome          text not null check (outcome in ('ok', 'provider_error', 'invalid_output')),
  input_tokens     bigint not null default 0 check (input_tokens >= 0),
  cached_tokens    bigint not null default 0 check (cached_tokens >= 0),
  output_tokens    bigint not null default 0 check (output_tokens >= 0),
  reasoning_tokens bigint not null default 0 check (reasoning_tokens >= 0),
  cost_usd         numeric(12, 6) not null check (cost_usd >= 0),
  rate_card        text not null,
  prompt_version   text not null,
  latency_ms       integer not null default 0,
  is_demo          boolean not null default false,
  created_at       timestamptz not null default now()
);

create index usage_ledger_run on usage_ledger (run_id);
create index usage_ledger_time on usage_ledger (created_at);
