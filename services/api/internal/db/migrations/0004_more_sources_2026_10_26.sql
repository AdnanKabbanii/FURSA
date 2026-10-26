-- Source expansion of 2026-10-26: wider World Bank / ILO / OSM coverage, new
-- UNESCO UIS connector, GDELT and Wikimedia connectors, and register entries for
-- candidates that were reviewed but cannot be collected yet. Terms were read on
-- the date above; this is a reading of published terms, not legal advice, and
-- the founder confirms each decision.

alter table indicators drop constraint if exists indicators_category_check;
alter table indicators add constraint indicators_category_check
  check (category in ('economy', 'digital', 'labour', 'trade', 'mapped_supply',
                      'demography', 'education', 'business', 'media'));

-- Wikimedia views are per language edition, never per country, so they live
-- outside indicator_observations (which requires a country).
create table language_attention (
  source_id     text not null references source_permissions (id),
  project       text not null,
  article       text not null,
  period        text not null,
  views         bigint not null check (views >= 0),
  source_url    text not null,
  retrieved_at  timestamptz not null,
  ingest_run_id uuid not null references ingest_runs (id),
  primary key (project, article, period)
);

insert into source_permissions
  (id, provider, name_en, name_ar, canonical_url, terms_url, license, access_method, allowed_purposes, allowed_audiences,
   ai_processing_allowed, attribution_en, attribution_ar, conditions, rate_limit_note, status, reviewer, reviewed_at, expires_at)
select 'unesco_uis', 'UNESCO Institute for Statistics', 'UNESCO UIS education data', 'بيانات معهد اليونسكو للإحصاء للتعليم',
   'https://api.uis.unesco.org/api/public', 'https://databrowser.uis.unesco.org/terms-and-conditions',
   'CC BY-SA 4.0 (UIS Data Browser terms)', 'public_api', '{market_context}', '{public,paid,private}', true,
   'Source: UNESCO Institute for Statistics (UIS), databrowser.uis.unesco.org',
   'المصدر: معهد اليونسكو للإحصاء (UIS)، databrowser.uis.unesco.org. الترجمة العربية للتسميات من إعداد فرصة.',
   'Credit UIS with the extraction date; say "Adapted from" when figures are changed; ShareAlike applies to adaptations, so show figures unaltered; do not imply UIS endorsement or use its logo. Terms do not address automated access: keep it low volume (monthly).',
   'Not stated; one request per indicator and country, monthly refresh', 'approved',
   'automated terms reading 2026-10-26; founder confirmation pending', '2026-10-26T00:00:00Z', '2027-01-26T00:00:00Z'
where not exists (select 1 from source_permissions where id = 'unesco_uis');

update source_permissions set
  conditions = 'Cite and link GDELT. Linked articles belong to their publishers: store counts and URLs only, never article text. Connector counts monthly articles per topic from outlets based in each country (sourcecountry); coverage drifts, so trends are indicative only.',
  rate_limit_note = 'At most one request every 5 seconds (connector waits 8 s)',
  reviewed_at = '2026-10-26T00:00:00Z', updated_at = now()
where id = 'gdelt_doc';

update source_permissions set
  conditions = 'Per-article views are language-wide, not country-specific: they are stored in language_attention, never in country indicators, and must never be presented as a country signal. Fixed list of business-topic articles; whole months only.',
  rate_limit_note = 'Send identifying User-Agent with contact; <=200 req/min (connector sends ~2.5/s at most)',
  reviewed_at = '2026-10-26T00:00:00Z', updated_at = now()
where id = 'wikimedia_pageviews';

-- Reviewed but not collectable. allowed_purposes stays empty and there is no
-- connector, so ingestion cannot run for them. Reasons are in conditions.
insert into source_permissions
  (id, provider, name_en, name_ar, canonical_url, terms_url, access_method, allowed_purposes, allowed_audiences,
   ai_processing_allowed, conditions, status, reviewer, reviewed_at)
values
  ('undp_hdr', 'United Nations Development Programme', 'UNDP Human Development Data API', 'واجهة بيانات التنمية البشرية - برنامج الأمم المتحدة الإنمائي',
   'https://hdrdata.org/api', 'https://hdr.undp.org/', 'public_api', '{}', '{}', false,
   'Live test 2026-10-26: the API answers "Please provide API key". Apply for a key and read the terms before any connector.',
   'proposed', 'automated live test 2026-10-26', '2026-10-26T00:00:00Z'),
  ('itu_datahub', 'International Telecommunication Union', 'ITU DataHub', 'مركز بيانات الاتحاد الدولي للاتصالات',
   'https://datahub.itu.int', 'https://datahub.itu.int/', 'public_api', '{}', '{}', false,
   'Live test 2026-10-26: no stable public API reachable without the web app. Needs a manual terms read; connectivity series are already covered by World Bank WDI.',
   'proposed', 'automated live test 2026-10-26', '2026-10-26T00:00:00Z'),
  ('bdl_lebanon', 'Banque du Liban', 'Banque du Liban statistics', 'إحصاءات مصرف لبنان',
   'https://www.bdl.gov.lb', 'https://www.bdl.gov.lb', 'manual', '{}', '{}', false,
   'Live test 2026-10-26: site is behind a bot challenge. Not bypassed. Manual citation of published figures only, with date and page.',
   'proposed', 'automated live test 2026-10-26', '2026-10-26T00:00:00Z'),
  ('cas_lebanon', 'Lebanese Central Administration of Statistics', 'Lebanese Central Administration of Statistics', 'إدارة الإحصاء المركزي اللبنانية',
   'https://www.cas.gov.lb', 'https://www.cas.gov.lb', 'manual', '{}', '{}', false,
   'No machine-readable API found 2026-10-26 (site redirects; publications are documents). Manual citation of published tables only; read reuse terms first.',
   'proposed', 'automated live test 2026-10-26', '2026-10-26T00:00:00Z'),
  ('saudi_open_data', 'Saudi Data and AI Authority / GASTAT', 'Saudi national open data portal and GASTAT', 'منصة البيانات المفتوحة الوطنية السعودية والهيئة العامة للإحصاء',
   'https://open.data.gov.sa', 'https://open.data.gov.sa', 'manual', '{}', '{}', false,
   'Live test 2026-10-26: API host unreachable from the review machine. Datasets carry their own licence terms; review per dataset.',
   'proposed', 'automated live test 2026-10-26', '2026-10-26T00:00:00Z'),
  ('bayanat_uae', 'UAE Federal Competitiveness and Statistics Centre', 'Bayanat (UAE open data portal)', 'بيانات (منصة البيانات المفتوحة الإماراتية)',
   'https://bayanat.ae', 'https://bayanat.ae', 'manual', '{}', '{}', false,
   'Live test 2026-10-26: portal answers as a web app with no documented public API. Datasets carry their own licence terms; review per dataset.',
   'proposed', 'automated live test 2026-10-26', '2026-10-26T00:00:00Z')
on conflict (id) do nothing;
