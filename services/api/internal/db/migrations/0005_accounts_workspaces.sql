-- Accounts, sessions, workspaces, plans and the private project workspace.
-- Every private child row carries workspace_id and a composite foreign key to
-- its parent, so a valid id from another workspace can never be attached.

-- ---------- accounts ----------

create table users (
  id                uuid primary key default gen_random_uuid(),
  email             text not null check (email = lower(email) and length(email) between 3 and 254),
  email_verified_at timestamptz,
  display_name      text check (length(display_name) <= 100),
  locale            text not null default 'ar' check (locale in ('ar', 'en')),
  timezone          text not null default 'Asia/Beirut',
  created_at        timestamptz not null default now(),
  disabled_at       timestamptz
);
create unique index users_email on users (email);

-- Password is optional: users who later sign in only with Google or a magic
-- link have no row here.
create table password_credentials (
  user_id    uuid primary key references users (id) on delete cascade,
  hash       text not null,
  updated_at timestamptz not null default now()
);

-- External identities (Google, OIDC/SAML SSO) link here when added.
create table user_identities (
  id         uuid primary key default gen_random_uuid(),
  user_id    uuid not null references users (id) on delete cascade,
  provider   text not null,
  subject    text not null,
  created_at timestamptz not null default now(),
  unique (provider, subject)
);

-- Only the SHA-256 of the session token is stored.
create table sessions (
  id              uuid primary key default gen_random_uuid(),
  token_hash      bytea not null unique,
  user_id         uuid not null references users (id) on delete cascade,
  workspace_id    uuid,
  created_at      timestamptz not null default now(),
  last_seen_at    timestamptz not null default now(),
  idle_expires_at timestamptz not null,
  expires_at      timestamptz not null,
  user_agent      text,
  ip              text,
  revoked_at      timestamptz
);
create index sessions_user on sessions (user_id) where revoked_at is null;

-- Single-use, expiring tokens for email verification, password reset and,
-- later, magic links. Only hashes are stored.
create table auth_tokens (
  id         uuid primary key default gen_random_uuid(),
  user_id    uuid not null references users (id) on delete cascade,
  purpose    text not null check (purpose in ('verify_email', 'reset_password', 'magic_link')),
  token_hash bytea not null unique,
  expires_at timestamptz not null,
  used_at    timestamptz,
  created_at timestamptz not null default now()
);
create index auth_tokens_user on auth_tokens (user_id, purpose) where used_at is null;

-- ---------- plans ----------

-- Entitlements per docs/business/PRICING.md. There is no payment yet: plans
-- are assigned by an operator command and audited.
create table plans (
  code                   text primary key,
  name_en                text not null,
  name_ar                text not null,
  price_usd_cents        integer not null check (price_usd_cents >= 0),
  active_projects        integer not null check (active_projects >= 0),
  assessments_per_period integer not null check (assessments_per_period >= 0),
  seats                  integer not null check (seats >= 1),
  full_library           boolean not null,
  sort_order             integer not null
);

insert into plans values
  ('free',     'Free',     'مجاني',   0,    1,  0,  1, false, 1),
  ('explorer', 'Explorer', 'مستكشف', 1200, 1,  1,  1, true,  2),
  ('founder',  'Founder',  'مؤسس',   2900, 3,  4,  1, true,  3),
  ('studio',   'Studio',   'استوديو', 7900, 10, 12, 3, true,  4);

-- ---------- workspaces ----------

create table workspaces (
  id              uuid primary key default gen_random_uuid(),
  name            text not null check (length(name) between 1 and 100),
  owner_user_id   uuid not null references users (id),
  plan_code       text not null default 'free' references plans (code),
  -- Monthly quota periods are anchored here (billing-period boundary later).
  plan_started_at timestamptz not null default now(),
  created_at      timestamptz not null default now()
);

alter table sessions add constraint sessions_workspace_fk foreign key (workspace_id) references workspaces (id) on delete set null;

create table memberships (
  workspace_id uuid not null references workspaces (id) on delete cascade,
  user_id      uuid not null references users (id) on delete cascade,
  role         text not null check (role in ('owner', 'member')),
  created_at   timestamptz not null default now(),
  primary key (workspace_id, user_id)
);
create index memberships_user on memberships (user_id);

create table invites (
  id           uuid primary key default gen_random_uuid(),
  workspace_id uuid not null references workspaces (id) on delete cascade,
  email        text not null check (email = lower(email)),
  token_hash   bytea not null unique,
  invited_by   uuid not null references users (id),
  expires_at   timestamptz not null,
  accepted_at  timestamptz,
  revoked_at   timestamptz,
  created_at   timestamptz not null default now()
);
create unique index invites_pending on invites (workspace_id, email) where accepted_at is null and revoked_at is null;

-- ---------- private project workspace ----------

create table projects (
  id            uuid primary key default gen_random_uuid(),
  workspace_id  uuid not null references workspaces (id) on delete cascade,
  idea          text not null check (length(idea) between 50 and 2000),
  buyer_segment text not null check (length(buyer_segment) between 2 and 300),
  country_code  char(2) not null,
  status        text not null default 'active' check (status in ('active', 'archived')),
  created_by    uuid not null references users (id),
  created_at    timestamptz not null default now(),
  updated_at    timestamptz not null default now(),
  archived_at   timestamptz,
  version       integer not null default 1,
  is_demo       boolean not null default false,
  unique (id, workspace_id)
);
create index projects_workspace on projects (workspace_id, status);

create table private_evidence (
  id             uuid primary key default gen_random_uuid(),
  workspace_id   uuid not null,
  project_id     uuid not null,
  source_type    text not null check (source_type in ('interview', 'observation', 'competitor', 'other')),
  observed_on    date not null,
  country_code   char(2) not null,
  business_label text check (length(business_label) <= 100),
  summary        text not null check (length(summary) between 1 and 10000),
  rights_ack     boolean not null check (rights_ack),
  created_by     uuid not null references users (id),
  created_at     timestamptz not null default now(),
  foreign key (project_id, workspace_id) references projects (id, workspace_id) on delete cascade
);
create index private_evidence_project on private_evidence (workspace_id, project_id);

create table assumptions (
  id           uuid primary key default gen_random_uuid(),
  workspace_id uuid not null,
  project_id   uuid not null,
  statement    text not null check (length(statement) between 3 and 1000),
  risk         text not null default 'medium' check (risk in ('high', 'medium', 'low')),
  status       text not null default 'untested' check (status in ('untested', 'testing', 'supported', 'contradicted', 'unclear')),
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),
  foreign key (project_id, workspace_id) references projects (id, workspace_id) on delete cascade
);
create index assumptions_project on assumptions (workspace_id, project_id);

create table experiments (
  id                uuid primary key default gen_random_uuid(),
  workspace_id      uuid not null,
  project_id        uuid not null,
  hypothesis        text not null check (length(hypothesis) between 3 and 1000),
  method            text not null check (length(method) between 2 and 500),
  success_threshold text not null check (length(success_threshold) between 2 and 500),
  starts_on         date,
  ends_on           date,
  status            text not null default 'planned' check (status in ('planned', 'running', 'completed', 'cancelled')),
  result_summary    text check (length(result_summary) <= 5000),
  limitations       text check (length(limitations) <= 2000),
  created_at        timestamptz not null default now(),
  updated_at        timestamptz not null default now(),
  check (ends_on is null or starts_on is null or ends_on >= starts_on),
  foreign key (project_id, workspace_id) references projects (id, workspace_id) on delete cascade
);
create index experiments_project on experiments (workspace_id, project_id);

-- Append-only: a new decision never overwrites an earlier rationale.
create table decisions (
  id             uuid primary key default gen_random_uuid(),
  workspace_id   uuid not null,
  project_id     uuid not null,
  decision       text not null check (decision in ('proceed', 'revise', 'stop', 'investigate')),
  rationale      text not null check (length(rationale) between 3 and 5000),
  next_review_on date,
  decided_by     uuid not null references users (id),
  decided_at     timestamptz not null default now(),
  foreign key (project_id, workspace_id) references projects (id, workspace_id) on delete cascade
);
create index decisions_project on decisions (workspace_id, project_id, decided_at desc);

-- ---------- quota and jobs ----------

create table quota_periods (
  id              uuid primary key default gen_random_uuid(),
  workspace_id    uuid not null references workspaces (id) on delete cascade,
  entitlement     text not null check (entitlement in ('assessment')),
  period_start    timestamptz not null,
  period_end      timestamptz not null,
  quota_limit     integer not null check (quota_limit >= 0),
  reserved_count  integer not null default 0 check (reserved_count >= 0),
  committed_count integer not null default 0 check (committed_count >= 0),
  plan_code       text not null references plans (code),
  unique (workspace_id, entitlement, period_start),
  check (period_end > period_start),
  check (reserved_count + committed_count <= quota_limit)
);

create table jobs (
  id              uuid primary key default gen_random_uuid(),
  workspace_id    uuid not null,
  project_id      uuid not null,
  requester_id    uuid not null references users (id),
  type            text not null check (type in ('assessment')),
  idempotency_key text not null check (length(idempotency_key) between 8 and 100),
  input_hash      text not null,
  input           jsonb not null,
  state           text not null default 'queued' check (state in ('queued', 'running', 'completed', 'failed', 'cancelled')),
  attempts        integer not null default 0,
  lease_until     timestamptz,
  cancel_requested boolean not null default false,
  quota_period_id uuid not null references quota_periods (id),
  error           text,
  created_at      timestamptz not null default now(),
  updated_at      timestamptz not null default now(),
  finished_at     timestamptz,
  unique (workspace_id, type, idempotency_key),
  unique (id, workspace_id),
  foreign key (project_id, workspace_id) references projects (id, workspace_id) on delete cascade
);
-- One queued or running generation per workspace.
create unique index jobs_one_active on jobs (workspace_id) where state in ('queued', 'running');
create index jobs_ready on jobs (state, created_at) where state in ('queued', 'running');

create table assessments (
  id              uuid primary key default gen_random_uuid(),
  workspace_id    uuid not null,
  project_id      uuid not null,
  job_id          uuid not null,
  status          text not null check (status in ('completed', 'failed')),
  evidence_status text,
  result          jsonb not null,
  prompt_version  text not null,
  cost_usd        numeric(12, 6) not null,
  review_status   text not null default 'ai_assisted_unreviewed',
  created_at      timestamptz not null default now(),
  unique (job_id),
  foreign key (project_id, workspace_id) references projects (id, workspace_id) on delete cascade,
  foreign key (job_id, workspace_id) references jobs (id, workspace_id)
);
create index assessments_project on assessments (workspace_id, project_id, created_at desc);

alter table usage_ledger add constraint usage_ledger_workspace_fk foreign key (workspace_id) references workspaces (id) on delete set null;

-- ---------- audit ----------

-- Who did what, without content: no idea text, notes, tokens or passwords.
create table audit_events (
  id           bigint generated always as identity primary key,
  actor_id     uuid references users (id) on delete set null,
  workspace_id uuid references workspaces (id) on delete set null,
  action       text not null,
  target_id    text,
  outcome      text not null default 'ok',
  ip           text,
  created_at   timestamptz not null default now()
);
create index audit_events_time on audit_events (created_at);
