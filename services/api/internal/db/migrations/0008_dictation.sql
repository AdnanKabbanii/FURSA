-- Dictation: the browser streams microphone audio straight to Deepgram with a
-- short-lived token from POST /dictation/sessions. FURSA stores no audio and
-- no transcript, only how many seconds each session may use and was charged,
-- so the per-workspace minutes cap (docs/business/PRICING.md) can be enforced.

alter table plans add column dictation_seconds_per_period integer not null default 0 check (dictation_seconds_per_period >= 0);
update plans set dictation_seconds_per_period = case code
  when 'free' then 600 when 'explorer' then 1800 when 'founder' then 5400 when 'studio' then 14400 end;

-- Dictation counts seconds in reserved_count / committed_count.
alter table quota_periods drop constraint quota_periods_entitlement_check;
alter table quota_periods add constraint quota_periods_entitlement_check check (entitlement in ('assessment', 'idea_batch', 'dictation_seconds'));

create table dictation_sessions (
  id               uuid primary key default gen_random_uuid(),
  workspace_id     uuid not null references workspaces (id) on delete cascade,
  user_id          uuid not null references users (id) on delete cascade,
  quota_period_id  uuid not null references quota_periods (id) on delete cascade,
  language         text not null check (language in ('en', 'ar')),
  -- Held from the quota when the token is issued; the most this session can cost.
  reserved_seconds integer not null check (reserved_seconds > 0),
  -- Wall-clock time from issue to finish, capped at the reservation. Null while open.
  charged_seconds  integer check (charged_seconds between 0 and reserved_seconds),
  created_at       timestamptz not null default now(),
  settled_at       timestamptz,
  check ((settled_at is null) = (charged_seconds is null))
);

create index dictation_sessions_open on dictation_sessions (workspace_id) where settled_at is null;
