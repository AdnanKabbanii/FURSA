# Prioritized implementation backlog

**Status:** ready to refine into issues after founder inputs. This is ordered work, not completed work. P0 gates launch; P1 improves a proven pilot; P2 is deferred. Each package should produce a reviewable slice. Do not build all screens before verifying the first journey.

| ID | Priority | Work package | Depends on | Acceptance |
| --- | --- | --- | --- | --- |
| B01 | P0 | Niche/discovery/rights preparation | Founder inputs | 24 buyer interviews planned, operator recruitment, consent/data map and source decision records prepared |
| B02 | P0 | Real sample research | B01 | 5 reports satisfy methodology; country/source/uncertainty/date visible; no synthetic evidence |
| B03 | P0 | App foundation and bilingual layout | Chosen stack | Pin versions, commit lockfile, /ar and /en routes, 360px RTL/LTR shell, no secrets in client |
| B04 | P0 | Auth and personal workspace | B03 | Verified session, single seat, membership, protected routes and two-user isolation |
| B05 | P0 | Catalog report vertical slice | B02, B04 | One real source-linked report, public sample projection, paywall never leaks protected fields |
| B06 | P0 | Private projects and assumptions | B04, B05 | Both entry paths, active cap, archive/resume, unknown values preserved, origin reference |
| B07 | P0 | Experiments and decisions | B06 | Precommitted thresholds, results/limitations, dated proceed/revise/stop/investigate rationale |
| B08 | P0 | Economics calculator | B06 | Explicit units/currency/labor, known fixtures pass, no net-profit claim when inputs missing |
| B09 | P0 | Editorial workflow/source rights | B05 | Restricted admin, claim links, permission expiry, reviewer/version, publish/supersede/withdraw audit |
| B10 | P0 | Removal/freshness lineage | B09 | Revoked source invalidates retrieval, reports, translations, stored exports and caches |
| B11 | P0 | Manual text evidence and privacy | B06, B10 | Own-project notes, permissions acknowledgement, no private-to-public reuse, text/storage caps |
| B12 | P0 | Durable job and quota service | B04, B11 | One active job/workspace, atomic reserve/commit/release, idempotent retries and crash recovery |
| B13 | P0 | Grounded assessment pipeline | B09–B12 | Evidence-aware/gap outputs, no live scans, schema/support checks, explicit AI review status |
| B14 | P0 | Cost ledger and budget controls | B12, B13 | Log tokens/reasoning/cache/tools/failed attempts, per-job ceiling, application pause, 30 measured fixtures |
| B15 | P0 | Discovery/filter/onboarding | B05, B06 | Goal/profile editing, explicit country coverage, up to 3 explained fit matches, honest empty state |
| B16 | P0 | Export and account deletion | B07, B10, B11 | User's own work export, source redactions, private access, deletion propagation and restore tombstones |
| B17 | P0 | Payment onboarding and policies | Actual provider approval | Entity/bank/product accepted, final policies match scope, sandbox/live modes separated |
| B18 | P0 | Checkout/webhooks/reconciliation | B12, B17 | Server plan allowlist, signature/replay checks, ordering, duplicate protection and missing-event repair |
| B19 | P0 | Cancellation/downgrade/refund operations | B16, B18 | Paid-through respected, work preserved, one active Free project, portal/support path exercised |
| B20 | P0 | Release validation and pilot | B01–B19 | QA gates pass; 10–15 reviewed reports; Arabic review; restore/removal/payment drills complete |
| B21 | P1 | Instrument outcomes and price test | B20 | Real activation, experiment/decision/renewal metrics; costs and support by cohort |
| B22 | P1 | Improve retrieval or matching | Evidence of retrieval failure | Benchmark demonstrates benefit; rights and tenant filters preserved; optional vectors justified |
| B23 | P1 | New country pilot | Market-specific evidence/payments | Country gate and economics pass; no translated foreign evidence relabeled local |
| B24 | P2 | Explorer/Studio or one-time offer | 2 paid cycles + demand/cost evidence | Separate approved scope, entitlements and support model before sale |
| B25 | P2 | External authorized source connector | Explicit source rights + cost scope | Approved collection/analysis/display/retention/AI processing and removal test |
| B26 | P2 | Surveys, monitoring, collaboration, native apps | Separate product decision | Not hidden scope in the lean launch |

## Implementation status (2026-10-25)

Built and tested locally: B03 (bilingual foundation), B04 (auth, sessions, personal workspace, two-user isolation tests), B06 (projects, archive/resume caps), B07 (experiments with locked thresholds, append-only decisions), B11 (text evidence with rights acknowledgement and limits), B12 (durable job + atomic quota, idempotency, crash recovery), most of B13/B14 (grounded pipeline, cost ledger, per-job ceiling) and Studio seats/invites. Not built: B05/B09/B10 (catalog reports and editorial tools), B08 (economics calculator), B15 (discovery/onboarding), B16 (export and deletion), B17–B19 (payments).

## First coding session

Implement B03–B08 as a narrow local slice using one isolated demo fixture until B02 real research is available. Do not create fake customer evidence to unblock UI development. The first useful demonstration is a person reading a transparent report, creating a private project, planning an experiment and saving a decision in Arabic.

## Definition of done for each package

Relevant acceptance criteria work through the actual access path; important failure states are visible; Arabic/English is usable; secrets/private content stay protected; costs and entitlements match canonical docs; necessary verification is recorded; docs updated where behavior changes. A visually complete mock screen alone does not establish working privacy, billing or research quality.

Effort estimates should be added after skills and hours/week are known. Time-box investigation tasks and record discoveries rather than treating unresolved provider access as ordinary coding work.
