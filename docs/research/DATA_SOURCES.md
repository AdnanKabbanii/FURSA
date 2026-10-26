# Data sources, permissions and collection plan

**Baseline:** only the public statistics connectors listed under "Public API review" are enabled, for market-context use. No social, review or keyword connector is enabled. Public availability, robots.txt, API credentials, a provider's marketing claim and an open-source scraper do not independently establish all needed rights.

## Launch source decisions

| Source | Decision | Intended role | Required condition |
| --- | --- | --- | --- |
| Consented FURSA interviews | Preferred launch source | Pain, workarounds, buying behavior | Purpose-specific permission; separate private/public and quote permissions |
| Founder experiment results | Private by default | Offers, responses, pilot outcomes | User has lawful rights; separate opt-in before shared research reuse |
| Official statistics/programmes | Limited reviewed use | Regional context and constraints | Cite date/scope; inspect relevant reuse terms; no bulk copying assumption |
| Competitor websites/pricing | Limited reviewed use | Buyer-relevant alternatives | Permitted manual fact collection, minimal paraphrase; record observation date |
| Google Ads metrics | Conditional later | Country/keyword demand estimates | Approved access and permissible use, budget, display/storage review |
| Google Trends | Manual contextual use where permitted | Relative trends | Record comparable query/window/geography; never label as search volume |
| Licensed keyword/review provider | Procurement hold | Enrichment | Contract must cover collection provenance, analysis, display, retention and AI processing |
| Reddit | Disabled | Possible future problem signals | Commercial agreement plus source-specific permitted use |
| YouTube comments | Disabled pending use-case review | Possible language/problem signals | Resolve aggregation/analysis, display and retention restrictions; audit if needed |
| Apple/Google Play reviews | Disabled for competitor mining | Product gaps | Developer APIs for owned apps do not authorize arbitrary competitor corpus |
| Instagram/Facebook/TikTok/forums | Disabled | Potential community insights | Authorized interface or explicit agreement and rights review for precise use |
| WhatsApp/private conversations | No connector or bulk import | User-entered minimal research notes only | Rights and participant privacy; no contact scraping or implied public reuse |
| Google Maps/review aggregations | Deferred | Local context | Product-specific terms and redistribution/retention review before use |

Relevant official constraints: [Reddit terms](https://redditinc.com/policies/data-api-terms), [YouTube policies](https://developers.google.com/youtube/terms/developer-policies), [Google Ads access](https://developers.google.com/google-ads/api/docs/api-policy/access-levels), [Apple reviews](https://developer.apple.com/documentation/appstoreconnectapi/customer-reviews), [Google Play reviews](https://developers.google.com/android-publisher/reply-to-reviews).

## Important corrections to the original plan

YouTube policies restrict API data aggregation and generally impose refresh/delete rules on stored data, with specific exceptions. FURSA's cross-channel opportunity extraction must receive a precise use-case assessment; do not treat a generic 30-day timer as permission. Reddit commercial access is a separate approval problem. Outsourcing collection to a scraper vendor does not eliminate either issue.

Google Trends reports normalized interest rather than absolute monthly searches ([official FAQ](https://support.google.com/trends/answer/4365533?hl=en)). Google Ads historical metrics require their own targeting and measurement context ([official metrics guide](https://developers.google.com/google-ads/api/docs/keyword-planning/generate-historical-metrics)). Neither is direct evidence of payment intent.

## Public API review (2026-10-25, extended 2026-10-26)

Each endpoint was called live and each provider's official terms page was read (the 2026-10-26 additions were tested the same way; World Bank, ILOSTAT and OSM only gained series and categories under their existing approvals). This is a reading of published terms, not legal advice; the founder confirms each row. Status is stored in `source_permissions` (migration `0003_source_review_2026_10_25.sql`) and enforced before collection, inside the write transaction, and at read time.

| Source | Live test | Licence | Status | Conditions / reason |
| --- | --- | --- | --- | --- |
| World Bank WDI | Works, no key | CC BY 4.0 per series | Approved, connector live | Attribute World Bank and original producer; mark translations. Connector reads each series' licence and skips non-CC-BY series |
| ILOSTAT | Works, no key | CC BY 4.0 (datasets from 2023-05-03) | Approved, connector live | Credit ILO; translation disclaimer; ILOSTAT terms page returned 403 and needs a manual read |
| OpenStreetMap (Overpass) | Works via POST | ODbL 1.0 | Approved, connector live | "© OpenStreetMap contributors" linked; keep OSM-derived tables ODbL-ready; public instance only for low-volume monthly counts. 2026-10-26: 33 business categories, queried 8 at a time with one snapshot time per country |
| GDELT DOC 2.0 | Works, 1 request / 5 s | Unrestricted with citation | Approved, connector implemented, no data collected yet | Store counts and URLs only; articles belong to publishers. Monthly article counts per topic from outlets based in each country. On 2026-10-26 GDELT answered 429 to every request from the review machine, even at 12 s spacing, so the response shape is not verified live. The connector fails rather than store zero rows |
| Wikimedia pageviews | Works, no key | CC0 | Approved, connector live (2026-10-26) | Language-wide, not country-specific; stored in `language_attention`, served at `/api/v1/attention`, never a country signal |
| HDX | Works (bot check on some paths) | Per dataset | Restricted | Allowlisted dataset licences only |
| IMF WEO (SDMX 3.0) | Works | IMF special terms | Rejected (hold) | Commercial reuse and automated download need written permission; connector exists and stays off |
| UN Comtrade preview | Works | UN licence | Rejected (hold) | Commercial/stored use needs written UNSD permission or Premium Pro |
| Apple iTunes Search | Works | Promotional terms | Rejected (hold) | Only for promoting store content |
| UNESCO UIS | Works, no key | CC BY-SA 4.0 (UIS Data Browser terms) | Approved, connector live (2026-10-26) | Credit UIS with extraction date; "Adapted from" if changed; ShareAlike on adaptations, so figures are shown unaltered; no endorsement or logo. Terms do not mention automated access: low volume, monthly |
| UNDP Human Development API | Needs an API key | — | Proposed (hold) | Apply for a key and read terms |
| ITU DataHub | No public API reachable | — | Proposed (hold) | Connectivity series already come from World Bank WDI |
| Banque du Liban | Bot challenge | — | Proposed (manual only) | Challenge not bypassed. Cite published figures by hand |
| Lebanese Central Administration of Statistics | No API; documents | — | Proposed (manual only) | Read reuse terms, then cite tables by hand |
| Saudi open data portal / GASTAT | Host unreachable in review | Per dataset | Proposed (manual only) | Review per dataset |
| Bayanat (UAE open data) | Web app, no documented API | Per dataset | Proposed (manual only) | Review per dataset |
| Google Trends API | Alpha only | Not published | Proposed (hold) | Apply for alpha access; Trends is normalised interest, not volume |
| YouTube Data API | Needs key | — | Unchanged (disabled) | Policy review above still applies |

Market context explains the economy around an idea (population, income, inflation, connectivity, unemployment, mapped businesses). It is not evidence of demand or willingness to pay, and the product labels it that way.

Google account access was not used: the browser connection was unavailable during this review. Google Ads keyword metrics, Trends alpha access and YouTube keys each need the founder to apply or create credentials personally.

## Source approval record

Every source/provider needs: owner/provider; canonical URL; approved access method; collection purpose; applicable agreement/version/date; allowed analysis and AI processor categories; display/quotation/export rules; permitted audience; retention/refresh requirement; deletion channel; geography restrictions; reviewer; approval expiry; status; and cost/rate-limit policy.

Statuses: proposed → reviewing → approved/restricted/rejected → expired/revoked. Default deny when approval or required rights are unknown. “Restricted” sources may be approved for a particular private workspace but never shared publication.

At request time, retrieval and display recheck source status, not just ingestion time. A revoked source cannot remain eligible because a report was generated before revocation.

## Minimal first-party seed collection

Target 30–50 real structured observations across at least 6 independent businesses in the selected niche. Multiple observations from one owner count once toward independent-business coverage. This is a collection target; none has been collected in this pack.

Each observation stores source/consent reference, date, explicit country basis, buyer segment, problem, original permitted text or paraphrase, translation provenance, recurring frequency, current workaround, spend/loss evidence and limitations. Do not collect contacts unless necessary for consent/follow-up; keep them separately protected.

## Retention and removal

Set a per-record expiry from the applicable permission and purpose; there is no universal right to retain text indefinitely. Proposed default for unnecessary raw interview working notes is deletion after 90 days, subject to consent and review. Preserve a permitted anonymized research summary only when separately justified.

Maintain lineage from source → observation → claim → report version → translation/export/embedding/cache. Revocation removes raw content and restricted derivatives, marks unsupported claims, withdraws or refreshes affected reports, and prevents restoration from reviving deleted data. Keep a content-free audit tombstone where lawful.

## Practical fallback

If access is denied or evidence is scarce, operate a curated manual research service and private experiment workspace. State gaps explicitly. Do not route around access controls, acquire private communities under false pretenses, or use alternative scraping accounts to replace a revoked connector.
