-- Licence review of 2026-10-25: official terms pages read and summarised in
-- docs/research/DATA_SOURCES.md ("Public API review"). This is a reading of
-- published terms, not legal advice. The founder confirms or changes each
-- decision; approvals expire so they get re-read.

update source_permissions set
  status = 'approved', license = 'CC BY 4.0 (per-series; non-CC-BY series are skipped at ingest)',
  terms_url = 'https://www.worldbank.org/ext/en/legal/terms-conditions/datasets',
  allowed_audiences = '{public,paid,private}', ai_processing_allowed = true,
  attribution_en = 'The World Bank: World Development Indicators',
  attribution_ar = 'البنك الدولي: مؤشرات التنمية العالمية. الترجمة العربية للتسميات من إعداد فرصة.',
  conditions = 'Attribute World Bank and the original producer; indicate translations/changes; no implied endorsement; pass attribution duty downstream.',
  rate_limit_note = 'Reasonable request volume; monthly refresh',
  reviewer = 'automated terms reading 2026-10-25; founder confirmation pending',
  reviewed_at = '2026-10-25T00:00:00Z', expires_at = '2027-04-25T00:00:00Z', updated_at = now()
where id = 'worldbank_wdi';

update source_permissions set
  status = 'approved', license = 'CC BY 4.0 (datasets from 2023-05-03)',
  terms_url = 'https://www.ilo.org/node/9321',
  allowed_audiences = '{public,paid,private}', ai_processing_allowed = true,
  attribution_en = 'Source: International Labour Organization, ILOSTAT',
  attribution_ar = 'المصدر: منظمة العمل الدولية، ILOSTAT. هذه ترجمة لم تُعدّها منظمة العمل الدولية ولم تراجعها أو تعتمدها.',
  conditions = 'Credit ILO; translation disclaimer on Arabic labels; no ILO logo. ilostat.ilo.org/about/terms-of-use returned 403 and still needs a manual read.',
  rate_limit_note = 'Not stated; monthly refresh',
  reviewer = 'automated terms reading 2026-10-25; founder confirmation pending',
  reviewed_at = '2026-10-25T00:00:00Z', expires_at = '2027-01-25T00:00:00Z', updated_at = now()
where id = 'ilostat';

update source_permissions set
  status = 'approved', license = 'ODbL 1.0',
  terms_url = 'https://www.openstreetmap.org/copyright',
  allowed_audiences = '{public,paid,private}', ai_processing_allowed = true,
  attribution_en = '© OpenStreetMap contributors',
  attribution_ar = '© المساهمون في OpenStreetMap',
  conditions = 'Attribution linked to openstreetmap.org/copyright (full URL in print/PDF); keep derived OSM tables separate and ODbL-ready; production volume moves to own Overpass instance or extracts.',
  rate_limit_note = 'Public Overpass: ~10,000 requests/day and <1 GB/day; one country query at a time',
  reviewer = 'automated terms reading 2026-10-25; founder confirmation pending',
  reviewed_at = '2026-10-25T00:00:00Z', expires_at = '2027-04-25T00:00:00Z', updated_at = now()
where id = 'osm_overpass';

update source_permissions set
  status = 'approved', license = 'Unrestricted use with citation',
  terms_url = 'https://www.gdeltproject.org/about.html',
  allowed_audiences = '{public,paid,private}', ai_processing_allowed = true,
  attribution_en = 'The GDELT Project (gdeltproject.org)',
  attribution_ar = 'مشروع GDELT (gdeltproject.org)',
  conditions = 'Cite and link GDELT. Linked articles belong to their publishers: store counts and URLs only, never article text. No connector implemented yet.',
  rate_limit_note = 'At most one request every 5 seconds',
  reviewer = 'automated terms reading 2026-10-25; founder confirmation pending',
  reviewed_at = '2026-10-25T00:00:00Z', expires_at = '2027-04-25T00:00:00Z', updated_at = now()
where id = 'gdelt_doc';

update source_permissions set
  status = 'restricted', license = 'Per-dataset licence',
  terms_url = 'https://docs.humdata.org/about/data-licenses',
  conditions = 'Only allowlisted per-dataset licences (CC BY, CC BY-IGO, ODC-BY, PDDL, CC0); "Other"/"Multiple" need manual review. No connector implemented yet.',
  reviewer = 'automated terms reading 2026-10-25; founder confirmation pending',
  reviewed_at = '2026-10-25T00:00:00Z', updated_at = now()
where id = 'hdx_ckan';

update source_permissions set
  status = 'rejected', license = 'IMF Special Terms for Statistical Data',
  terms_url = 'https://www.imf.org/en/About/copyright-and-terms',
  allowed_purposes = '{}',
  conditions = 'HOLD: commercial reuse and automated bulk download need written permission (copyright@imf.org).',
  reviewer = 'automated terms reading 2026-10-25', reviewed_at = '2026-10-25T00:00:00Z', updated_at = now()
where id = 'imf_weo';

update source_permissions set
  status = 'rejected', license = 'UN Comtrade licence agreement',
  terms_url = 'https://comtrade.un.org/licenseagreement.html',
  allowed_purposes = '{}',
  conditions = 'HOLD: commercial use, stored data and automated download need written UNSD permission or a Premium Pro subscription.',
  reviewer = 'automated terms reading 2026-10-25', reviewed_at = '2026-10-25T00:00:00Z', updated_at = now()
where id = 'un_comtrade';

update source_permissions set
  status = 'rejected', license = 'Apple Search API promotional terms',
  terms_url = 'https://performance-partners.apple.com/search-api',
  allowed_purposes = '{}',
  conditions = 'HOLD: permitted only to promote store content; market research is outside that use.',
  reviewer = 'automated terms reading 2026-10-25', reviewed_at = '2026-10-25T00:00:00Z', updated_at = now()
where id = 'apple_itunes_search';

insert into source_permissions
  (id, provider, name_en, name_ar, canonical_url, terms_url, license, access_method, allowed_purposes, allowed_audiences,
   ai_processing_allowed, attribution_en, attribution_ar, conditions, rate_limit_note, status, reviewer, reviewed_at, expires_at)
values
  ('wikimedia_pageviews', 'Wikimedia Foundation', 'Wikimedia pageviews', 'مشاهدات صفحات ويكيميديا',
   'https://wikimedia.org/api/rest_v1/metrics/pageviews',
   'https://www.mediawiki.org/wiki/Wikimedia_APIs/Rate_limits', 'CC0 1.0', 'public_api',
   '{market_context}', '{public,paid,private}', true,
   'Wikimedia pageviews (CC0)', 'مشاهدات صفحات ويكيميديا (CC0)',
   'Per-article views are language-wide, not country-specific: never present them as a country signal. No connector implemented yet.',
   'Send identifying User-Agent; <=200 req/min; <=3 concurrent', 'approved',
   'automated terms reading 2026-10-25; founder confirmation pending', '2026-10-25T00:00:00Z', '2027-04-25T00:00:00Z'),
  ('google_trends_api', 'Google', 'Google Trends API (alpha)', 'واجهة Google Trends',
   'https://developers.google.com/search/apis/trends',
   'https://developers.google.com/search/apis/trends', null, 'licensed_api',
   '{}', '{}', false, null, null,
   'HOLD: alpha limited to selected testers; apply via the page; terms not published. Trends is normalised interest, never search volume.',
   null, 'proposed', 'automated terms reading 2026-10-25', '2026-10-25T00:00:00Z', null);
