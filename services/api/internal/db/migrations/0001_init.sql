-- Catalog-side context data and source permissions.
-- Context data describes a market (economy, labour, mapped supply). It is never
-- stored or labelled as demand, willingness-to-pay or opportunity evidence.

create extension if not exists pgcrypto;

create table source_permissions (
  id                    text primary key,
  provider              text not null,
  name_en               text not null,
  name_ar               text not null,
  canonical_url         text not null,
  terms_url             text,
  license               text,
  access_method         text not null check (access_method in ('public_api', 'licensed_api', 'manual', 'first_party')),
  allowed_purposes      text[] not null default '{}',
  allowed_audiences     text[] not null default '{}',
  ai_processing_allowed boolean not null default false,
  attribution_en        text,
  attribution_ar        text,
  conditions            text,
  retention_days        integer check (retention_days is null or retention_days > 0),
  rate_limit_note       text,
  status                text not null default 'proposed'
                        check (status in ('proposed', 'reviewing', 'approved', 'restricted', 'rejected', 'expired', 'revoked')),
  reviewer              text,
  reviewed_at           timestamptz,
  expires_at            timestamptz,
  created_at            timestamptz not null default now(),
  updated_at            timestamptz not null default now()
);

create table markets (
  country_code     char(2) primary key,
  iso3             char(3) not null unique,
  fips             char(2),
  label_en         text not null,
  label_ar         text not null,
  coverage_status  text not null check (coverage_status in ('pilot', 'discovery', 'none')),
  currency_default char(3) not null
);

create table indicators (
  id            text primary key,
  source_id     text not null references source_permissions (id),
  external_code text not null,
  label_en      text not null,
  label_ar      text not null,
  unit          text not null check (unit in ('usd', 'percent', 'people', 'count', 'per_100_people')),
  category      text not null check (category in ('economy', 'digital', 'labour', 'trade', 'mapped_supply')),
  signal_class  text not null check (signal_class in ('context', 'supply')),
  caveat_en     text not null,
  caveat_ar     text not null,
  -- Per-series licence and original producer, when the provider publishes
  -- them (World Bank series metadata does; some series are third-party data).
  license       text,
  upstream      text,
  unique (source_id, external_code)
);

create table ingest_runs (
  id            uuid primary key default gen_random_uuid(),
  source_id     text not null references source_permissions (id),
  started_at    timestamptz not null default now(),
  finished_at   timestamptz,
  status        text not null check (status in ('running', 'succeeded', 'failed', 'skipped')),
  requests      integer not null default 0,
  rows_upserted integer not null default 0,
  detail        text
);

create index ingest_runs_source_time on ingest_runs (source_id, started_at desc);

-- value is null when the provider reports the period without a value.
-- Numeric zero is a reported measurement, never a stand-in for missing data.
create table indicator_observations (
  indicator_id      text not null references indicators (id),
  country_code      char(2) not null references markets (country_code),
  period            text not null,
  value             numeric,
  is_projection     boolean not null default false,
  provider_status   text,
  source_url        text not null,
  provider_updated  date,
  retrieved_at      timestamptz not null,
  ingest_run_id     uuid not null references ingest_runs (id),
  primary key (indicator_id, country_code, period)
);

create index indicator_observations_country on indicator_observations (country_code, indicator_id);

-- Mapped points of interest are a crowd-sourced snapshot, not a business census.
create table poi_counts (
  source_id      text not null references source_permissions (id),
  country_code   char(2) not null references markets (country_code),
  category       text not null,
  osm_filter     text not null,
  count          integer not null check (count >= 0),
  snapshot_at    timestamptz not null,
  retrieved_at   timestamptz not null,
  ingest_run_id  uuid not null references ingest_runs (id),
  primary key (country_code, category, snapshot_at)
);
