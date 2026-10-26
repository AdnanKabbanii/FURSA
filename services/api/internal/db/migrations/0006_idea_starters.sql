-- "Find an opportunity": AI idea starters built from the founder's profile and
-- approved market context. Starters are hypotheses to test, never evidence of
-- demand (docs/research/METHODOLOGY.md).

alter table plans add column idea_batches_per_period integer not null default 0 check (idea_batches_per_period >= 0);
update plans set idea_batches_per_period = case code
  when 'free' then 3 when 'explorer' then 10 when 'founder' then 20 when 'studio' then 40 end;

-- Onboarding answers (PRD P02). All optional except country; editable.
create table founder_profiles (
  user_id        uuid primary key references users (id) on delete cascade,
  country_code   char(2) not null,
  budget_band    text check (budget_band in ('under_1k', '1k_5k', '5k_20k', 'over_20k')),
  skills         text[] not null default '{}',
  weekly_hours   integer check (weekly_hours between 1 and 80),
  goal           text check (goal in ('side_income', 'full_time', 'exploring')),
  interests      text check (length(interests) <= 200),
  updated_at     timestamptz not null default now()
);

alter table quota_periods drop constraint quota_periods_entitlement_check;
alter table quota_periods add constraint quota_periods_entitlement_check check (entitlement in ('assessment', 'idea_batch'));

create table idea_batches (
  id              uuid primary key default gen_random_uuid(),
  workspace_id    uuid not null references workspaces (id) on delete cascade,
  user_id         uuid not null references users (id) on delete cascade,
  idempotency_key text not null check (length(idempotency_key) between 8 and 100),
  -- 'running' is the quota reservation while the pipeline runs.
  status          text not null check (status in ('running', 'completed', 'failed')),
  profile         jsonb not null,
  result          jsonb,
  prompt_version  text not null,
  cost_usd        numeric(12, 6) not null default 0,
  quota_period_id uuid not null references quota_periods (id),
  created_at      timestamptz not null default now(),
  unique (workspace_id, idempotency_key),
  unique (id, workspace_id)
);
create index idea_batches_workspace on idea_batches (workspace_id, created_at desc);

-- A project started from a starter keeps a reference to it.
alter table projects add column origin_idea_batch_id uuid;
alter table projects add column origin_idea_index integer;
alter table projects add constraint projects_origin_batch_fk
  foreign key (origin_idea_batch_id, workspace_id) references idea_batches (id, workspace_id);

alter table usage_ledger drop constraint usage_ledger_run_kind_check;
alter table usage_ledger add constraint usage_ledger_run_kind_check check (run_kind in ('assessment', 'extraction', 'idea_batch'));
