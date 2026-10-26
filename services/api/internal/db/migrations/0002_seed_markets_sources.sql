insert into markets (country_code, iso3, fips, label_en, label_ar, coverage_status, currency_default) values
  ('LB', 'LBN', 'LE', 'Lebanon',              'لبنان',                    'pilot',     'USD'),
  ('SA', 'SAU', 'SA', 'Saudi Arabia',         'المملكة العربية السعودية', 'discovery', 'SAR'),
  ('AE', 'ARE', 'AE', 'United Arab Emirates', 'الإمارات العربية المتحدة', 'discovery', 'AED');

-- Every source starts in review. A later migration records the review outcome;
-- ingestion runs only for status = 'approved'.
insert into source_permissions
  (id, provider, name_en, name_ar, canonical_url, access_method, allowed_purposes, allowed_audiences, status, rate_limit_note)
values
  ('worldbank_wdi', 'World Bank', 'World Development Indicators', 'مؤشرات التنمية العالمية',
   'https://api.worldbank.org/v2', 'public_api', '{market_context}', '{}', 'reviewing', null),
  ('imf_weo', 'International Monetary Fund', 'World Economic Outlook', 'آفاق الاقتصاد العالمي',
   'https://api.imf.org/external/sdmx/3.0', 'public_api', '{market_context}', '{}', 'reviewing', null),
  ('ilostat', 'International Labour Organization', 'ILOSTAT', 'إحصاءات منظمة العمل الدولية',
   'https://rplumber.ilo.org', 'public_api', '{market_context}', '{}', 'reviewing', null),
  ('osm_overpass', 'OpenStreetMap contributors', 'OpenStreetMap (Overpass API)', 'خريطة الشارع المفتوحة',
   'https://overpass-api.de/api/interpreter', 'public_api', '{market_context}', '{}', 'reviewing', 'One query at a time; keep total under the public instance fair-use limits'),
  ('un_comtrade', 'United Nations Statistics Division', 'UN Comtrade (public preview)', 'قاعدة بيانات الأمم المتحدة للتجارة',
   'https://comtradeapi.un.org/public/v1/preview', 'public_api', '{market_context}', '{}', 'reviewing', 'Preview endpoint returns at most 500 records per call'),
  ('gdelt_doc', 'The GDELT Project', 'GDELT DOC 2.0', 'مشروع GDELT',
   'https://api.gdeltproject.org/api/v2/doc/doc', 'public_api', '{market_context}', '{}', 'reviewing', 'At most one request every 5 seconds'),
  ('apple_itunes_search', 'Apple', 'iTunes Search API', 'واجهة بحث آيتونز',
   'https://itunes.apple.com/search', 'public_api', '{}', '{}', 'reviewing', null),
  ('hdx_ckan', 'OCHA Humanitarian Data Exchange', 'HDX catalogue', 'منصة تبادل البيانات الإنسانية',
   'https://data.humdata.org/api/3', 'public_api', '{}', '{}', 'reviewing', 'Each dataset carries its own licence');
