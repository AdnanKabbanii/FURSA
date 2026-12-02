# Decisions, assumptions and risks

**Updated:** 2026-11-10. “Confirmed” records an explicit decision. “Proposed” is a recommendation from the planning pack, not approval to build a company. D30 supersedes the paid-platform parts of earlier rows.

## Decision log

| ID | Status | Decision | Rationale / reconsider when |
| --- | --- | --- | --- |
| D01 | Confirmed | Lebanon pilot + Saudi/UAE discovery | Explicit user selection; paid coverage expansion has separate gate |
| D02 | Confirmed | Solo founder, lean budget | Explicit user selection; scope and schedule reflect limited capacity |
| D03 | Confirmed | Prepare docs/research and examine cost per user | Current task; app implementation not performed |
| D04 | Proposed | One Lebanese B2B niche; 5 prototype, 10–15 paid-pilot reports | Manageable research quality; change niche if discovery fails |
| D05 | Proposed | Validation workspace is central | Outcome and return value beyond browsing; test with pilot behavior |
| D06 | Proposed | Arabic/English v1, clear MSA UI, original-language evidence | Differentiate through usable research; validate language preference |
| D07 | Proposed | Free + Founder $29, 4 bounded assessments, 3 projects, 1 seat | Modeled cost feasibility; validate purchase and renewal |
| D08 | Proposed | No included live scans or individual human research | Original allowances exposed to unknown scan/labor costs |
| D09 | Confirmed 2026-10-25 | Next.js/TypeScript for all UI (public + app); Go API/worker/ingest; managed Postgres | Founder chose Go for performance and hosting cost. One Next.js app instead of Next.js + Vite: no measured need for a second build. Revisit if Go slows delivery of auth/billing work |
| D10 | Proposed | First-party and reviewed permitted facts first | Lower platform dependency; external connectors disabled by default |
| D11 | Proposed | No generic aggregate score when evidence incomplete | Prevent false precision; calibrate dimension review before numerical ranking |
| D12 | Proposed | Private AI assessments labeled unreviewed; catalog human reviewed | Separate cost/service expectations and trust |
| D13 | Proposed | Defer annual/lifetime/Studio/Explorer | Need retention, support and cost evidence |
| D14 | Unresolved | Entity, merchant, payout, hosting/AI regions | Actual facts needed; no provider account approved here |
| D15 | Interim (2026-10-26) | Final brand/domain/trademark | Keep FURSA for the Lebanon pilot; revisit before any paid branding, domain purchase or trademark filing. Collisions and a screened shortlist (Minzar, Bizra, FursaLab, Ghirsa, Shatla) are in [COMPETITORS.md](../research/COMPETITORS.md#naming-diligence) |
| D16 | Unresolved | Hard cash cap and founder hours | Model currently uses explicit assumptions; founder must choose |
| D17 | Proposed 2026-10-25 | Enable World Bank, ILOSTAT and OSM for market context only; hold IMF, UN Comtrade, Apple, Google Trends | Terms read; see [Data access](../research/DATA_SOURCES.md). Founder confirms; approvals expire |
| D19 | Confirmed 2026-10-25 | Own authentication in Go: argon2id (OWASP m=19MiB,t=2,p=1), opaque 256-bit session tokens stored as SHA-256 in Postgres, HttpOnly SameSite=Lax cookie (`__Host-` in production), Go `http.CrossOriginProtection` + JSON-only bodies for CSRF, Next.js proxies `/api/v1` so cookies are first-party | Founder wants custom auth on our own database. Lucia is deprecated, Better Auth would add a second (TypeScript) auth backend, authboss/gorilla are stale. Later: Google and OIDC SSO via x/oauth2 + coreos/go-oidc, magic links on the existing token table, passkeys via go-webauthn, SAML via gosaml2 after review |
| D20 | Confirmed 2026-10-25 | Sessions end after 7 days idle or 30 days absolute; "sign out other devices" available | Deliberately longer than OWASP's examples for high-value apps; acceptable for a research tool. Admin accounts (later) need MFA and shorter limits |
| D21 | Confirmed 2026-10-25 | All four plans (Free, Explorer, Founder, Studio) enforced as entitlements; no payments; operator assigns plans | Founder instruction. PRICING.md records status; billing integration replaces `set-plan` |
| D22 | Confirmed 2026-10-25 | Build AI idea starters for "find an opportunity", available on every plan (Free 3, Explorer 10, Founder 20, Studio 40 batches/month) | Founder request: new users should get a useful starting point without bringing their own idea. Kept honest by labelling starters as hypotheses and enforcing figure citations |
| D23 | 2026-10-25 | Public footer is production copy (no "working name"); `/privacy` and `/terms` pages (ar/en) describe current behaviour: email + hashed password, sessions with IP/user agent, OpenAI/Anthropic processing, session cookie only, no analytics. Operator name and contact come from `NEXT_PUBLIC_LEGAL_ENTITY` / `NEXT_PUBLIC_CONTACT_EMAIL` | Drafts are not legal clearance. Before paid launch: entity, contact, hosting region, retention figures, refund terms, governing law and native Arabic legal review (see SECURITY_PRIVACY.md) |
| D24 | Confirmed 2026-10-26 | The bare domain opens in the visitor's language: last language read on the site (cookie), else browser `Accept-Language` (Arabic or English), else English; never IP or location. Replaces the fixed `/` → `/ar` redirect | User request; [LOCALIZATION.md](../product/LOCALIZATION.md) |
| D25 | Proposed 2026-10-26 | Widen market context: 26 World Bank series (was 8), 5 ILO series (was 2), 33 OSM business categories (was 12), UNESCO UIS education data, Wikimedia topic views kept apart from country data. GDELT dropped on 2026-10-28 (rate-limited, never returned a real response). Banque du Liban, Lebanese CAS, Saudi and UAE portals, UNDP and ITU stay manual or on hold | Terms read and endpoints called live on 2026-10-26; see [Data access](../research/DATA_SOURCES.md). Still context only, never demand. Founder confirms; UIS ShareAlike means figures are shown unaltered. Reddit, YouTube, app stores, social platforms, Maps, IMF, Comtrade and iTunes stay off |
| D25 | Confirmed 2026-10-26 | Idea starters: GPT-6.1 Sol writes (Claude Sonnet 5.5 fallback), Claude Sonnet 5.5 checks in its own `ideas_check` stage (Sol fallback); founder-first prompt with short fields. Assessments keep their own routing | Read-through comparison of 5 DEMO profiles; reconsider if originality or checker catch rate drops on a harder set ([results](../../services/api/eval/results/ideas-ab-20261026.md)) |
| D26 | Proposed 2026-10-26 | Idea starters cite a market figure only when it changes the buyer, channel or price (quoted in fit, never in the problem line; the checker rejects loose links), set a paid threshold of at least 2 of N contacted at a price fixed before the test, and list AI tools as an alternative when they could do the job | Founder review of a real batch: all 3 starters cited no figures, accepted "one buyer pays" as success and ignored AI assistants as competition. A first live rerun with mandatory citation produced forced links (internet use cited for photo cleanup), so citation became optional. Watch the drop rate |
| D27 | Proposed 2026-10-26 | Idea generation tells the model today's date and drops figures older than their indicator allows: 2 calendar years by default (prices, output, flows, labour rates), 3 for slow-moving structural series (population, connectivity, education, economic structure). It no longer passes "older figure" marked facts | Official annual statistics lag 1 to 2 years, so a 1-year limit would remove most figures. Passing marked old figures spent tokens on facts the model was told to ignore. Lebanon's ILOSTAT series (2019) and several WDI business series now drop out. Web search for recent qualitative context is a separate, unbuilt proposal: its figures could not be cited |
| D28 | Proposed 2026-10-26 | Dictation in long text fields uses Deepgram Nova-3 streaming (`en`, Lebanese Arabic `ar-LB`). The Go API reserves minutes and mints a 30-second token; the browser streams microphone audio straight to Deepgram. Per-workspace monthly cap in [PRICING.md](../business/PRICING.md#dictation-contract-proposed-2026-10-26) | Replaces the browser Web Speech API, which fails in Brave and Firefox and sends audio to whichever company makes the browser. Deepgram is one named processor in all browsers, and FURSA stores no audio or text. Risks: Deepgram's data retention and model-training terms still need review before launch; live Arabic quality for Lebanese speech is untested; a modified client could stream past its 5-minute reservation because the server cannot see the stream (bounded by the per-user rate limit; reconcile against Deepgram usage reports); Safari records MP4, which streaming may not accept |
| D26 | Confirmed 2026-10-28 | After an idea, the product runs a two-week test loop (start test, tracker with buyer scoreboard and notes, decision day, next test or new starters fed by lessons, Today home). Retention comes from that loop, not engagement mechanics; email reminders and the weekly summary follow once an email provider exists | User request; pilot gate in [PRD.md](../product/PRD.md) measures external actions within 14 days and recorded decisions |
| D29 | Superseded by D30, 2026-11-10 | Reposition from "research before you build" to "proof before you build": done-with-you demand tests (Proof Kit), an opt-in anonymised ledger of real test results, a weekly Saudi/UAE opportunity radar, and a graduation path; Saudi Arabia as the first paid market, Lebanon as the lab; pause the reviewed library | Audit in [IDEA_AUDIT.md](../business/IDEA_AUDIT.md). The paid core is free elsewhere and the job is episodic. D30 released the code instead of building this company version |
| D18 | Proposed 2026-10-25 | GPT-6 Luna for extraction/synthesis/translation, GPT-6.1 Sol for claim checks and editorial drafting; Claude Sonnet 5.5 as tested fallback; no self-hosted models in pilot | Measured on 30 DEMO cases: Luna matched Sol on claim support at 1/16 the cost; Haiku inverted an Arabizi negation. Needs native-reviewer grading and real-data rerun. See [AI model selection](../engineering/AI_MODEL_SELECTION.md) |
| D30 | Confirmed 2026-11-10 | Release the repository under the MIT licence and stop the paid platform. Keep plan rows as local quotas. Do not add billing. Pricing, the cost model, go-to-market, the roadmap and the idea audit stay in the repo as history | A subscription does not fit an occasional research job, and the buyer test does not need this as a company. Someone can still run a copy. This repository will not grow a checkout |

## Risk register

| ID | Risk | Early warning | Mitigation / decision |
| --- | --- | --- | --- |
| R01 | No willingness to pay beyond generic AI | Praise but no real offers accepted | Concierge comparison and real price test before extensive build |
| R02 | Subscription is naturally one-off | Useful decisions followed by cancellation | Observe cohorts; test a bounded one-time offer if appropriate |
| R03 | Sparse Lebanese online evidence | Repeated weak sources, no independent operators | Recruit first-party research; narrow niche; state insufficiency |
| R04 | Licensing or platform restrictions | No commercial permission or unclear analysis rights | Disable connector; manual/first-party fallback; no evasion |
| R05 | Editorial/support labor dominates cost | Reports take 8 hours; support exceeds 6 minutes | Track time, limit output cadence, price bespoke work separately |
| R06 | Wrong-country or translation claims | Dialect mistaken for location; negation reversal | Explicit geography basis, held-out language tests, native review |
| R07 | Merchant/payout unavailable | Approval denial or bank payout failure | Verify actual entity early; keep free/manual pilot until approved route |
| R08 | Private founder/interview data leaks | Foreign IDs/caches/exports accessible | End-to-end workspace authorization, least privilege, isolation gate |
| R09 | AI hallucination disguised by citations | Existing URL does not support claim | Claim support checks, uncertainty, human public review, correction lineage |
| R10 | Unbounded AI or retry expense | Rising p90 cost, runaway concurrency | Per-stage caps, hard job ceiling, quota transaction and pause switch |
| R11 | Free users overwhelm paid economics | High active Free ratio or abusive requests | No free generation, resource caps, measured incremental load |
| R12 | Regional privacy/transfer mismatch | Data processed in unreviewed region/provider | Real data-flow review and processor agreements before collection |
| R13 | Name confusion | Search results favor existing FORSA products | Brand diligence before paid design/domain commitment |
| R14 | Overbuilding before evidence | Team features added while pilot incomplete | Follow ordered backlog and phase gates |
| R16 | Rate limits are in-memory per API instance | Several instances or restarts reset counters | Move limiter to Postgres/Redis before running more than one API instance |
| R17 | No email provider chosen | Verification/reset links only reach the dev mailer | API refuses to start outside development without a provider; choose one before pilot |
| R15 | Stale/removable evidence undermines conclusions | Expired pricing, inaccessible source, revoked consent | Expiry status at read time, corrections and dependency invalidation |

## Open questions from the model evaluation

- Exact evidence thresholds: how many independent, recent, target-country businesses make evidence `partial` rather than `insufficient`? Owner: METHODOLOGY.md. Current wording lets one interview count as partial.

## Top assumptions to retire

Buyer pain/price acceptance; reachable first niche; permission-cleared evidence availability; average and p90 report cost; editorial hours per report; support minutes; 10:1 active Free ratio; renewal; payment/payout operation; implementation time. Assign actual observations and dates as these are tested. Do not mark a hypothesis confirmed because a report was generated about it.

## Change process

Record date, new evidence, changed decision and affected docs. For example, if measured assessment cost is $1, update assumptions.json, regenerate cost tables, review quotas/margins, and update PRICING/PRD/API expectations together. Do not silently keep the same “70% margin” language after inputs change.
