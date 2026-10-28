# Proposed application API

**Status:** contract for implementation; no endpoints exist yet. Prefix /api/v1. Return UTF-8 JSON. Server components may call the same application services directly. Validate authorization in those services so UI routing is never the only access control.

## Conventions

Authenticated routes require a verified server-side session and current workspace membership. Workspace/project IDs in requests are selectors, never proof of access. State-changing browser requests require origin/CSRF protection appropriate to the authentication mechanism. Cursor lists default to 20 and cap at 50. Rate-limit sign-in, mutations, generation and export separately.

~~~json
{
  "error": {
    "code": "QUOTA_EXHAUSTED",
    "message_key": "errors.quota_exhausted",
    "request_id": "demo-request",
    "details": {"reset_at": "2026-11-25T10:00:00Z"}
  }
}
~~~

Error statuses: 400 malformed, 401 session missing, 403 entitlement denied, 404 absent or inaccessible resource, 409 idempotency/state conflict, 413 input too large, 422 invalid input, 429 rate/quota exhausted, 503 temporary processing outage. Use consistent 404 treatment for private IDs to avoid cross-tenant enumeration. Public errors contain no provider secrets or transcript fragments.

## Read and workspace routes

| Method and route | Behavior |
| --- | --- |
| GET /coverage | Country/niche coverage, real report counts, methodology version |
| GET /opportunities?country=LB&category=...&cursor=... | Allowed summaries and filter context; no private evidence |
| GET /reports/{id}?locale=ar | Entitlement/source-eligible report projection and freshness; public samples explicitly flagged |
| GET /me | Profile, workspace membership, current entitlements and exact quota period |
| PATCH /me | Validated locale/timezone/profile preferences; no role/plan updates |
| GET /projects | Own workspace projects, active/archive status |
| POST /projects | Idea, buyer, country, optional accessible origin report; enforce active cap atomically |
| GET/PATCH /projects/{id} | Own project content; version conflict handling for edits |
| POST /projects/{id}/archive | Preserve work; free an active slot |
| POST /projects/{id}/resume | Recheck active-project entitlement |
| POST/PATCH /projects/{id}/assumptions/{optional_id} | User hypothesis/status changes; do not auto-verify |
| POST/PATCH /projects/{id}/evidence/{optional_id} | Text-only manual entry with rights/privacy fields and limits |
| POST/PATCH /projects/{id}/economics/{optional_id} | Validate inputs/units and compute deterministic outputs |
| POST/PATCH /projects/{id}/experiments/{optional_id} | Hypothesis, threshold, method, results and status |
| POST /projects/{id}/decisions | Append dated decision and references; preserve prior rationale |

Each mutation checks parent/child ownership and returns only permitted data. A source correction or deletion can change what older reports may render; return affected-claim warnings rather than silently showing removed evidence.

## Dictation

| Method and route | Behavior |
| --- | --- |
| POST /dictation/sessions | Body `{"language": "en" \| "ar"}`. Verified email and a plan allowance required. Reserves up to 300 seconds, then returns 201 `{id, token, expires_in, max_seconds, model, language_code}`. The token is a 30-second Deepgram JWT for opening one `wss://api.deepgram.com/v1/listen` connection (subprotocols `bearer`, token). Errors: 403 `EMAIL_NOT_VERIFIED` / `PLAN_EXCLUDES_DICTATION`, 429 `DICTATION_QUOTA_EXHAUSTED` (with `reset_at`), 502 `DICTATION_FAILED` (reservation released), 503 `DICTATION_UNAVAILABLE` (no provider key). Rate limit 60/hour per user. |
| POST /dictation/sessions/{id}/finish | Empty body. Settles the caller's own session: charges elapsed seconds up to the reservation and releases the rest. Idempotent; returns `{charged_seconds}`. Another user's or workspace's session is 404. |

Audio and transcripts never reach FURSA's servers. `GET /me` usage includes `dictation_seconds_limit` and `dictation_seconds_used`.

## Two-week tests

A test is an experiment in status `running`. Every route is workspace-scoped; another workspace's test is 404. Changes to a test that is no longer running return 409 `TEST_NOT_RUNNING`.

| Route | Contract |
| --- | --- |
| POST /idea-starters/{id}/adopt | Also starts the starter's test: running, today to today + 13 days, steps, target, first message, linked to the riskiest assumption (marked `testing`). Response adds `experiment_id`. |
| POST /projects/{id}/tests | Body `{hypothesis, method, success_threshold, steps[], first_message?, assumption_id?}`. Starts a running two-week test; `target_successes`/`target_contacts` are read from "K of N" in the threshold (English or Arabic). 201 experiment. |
| GET /tests/{id} | `{experiment, project{id,title,buyer_segment,country_code}, assumption, contacts[], notes[], stages{}, day, days, decision}`. |
| POST /tests/{id}/contacts | Body `{label, channel?, stage?}`; label 1 to 80 characters, chosen by the founder. Max 100 per test (`CONTACT_LIMIT`). |
| PATCH /tests/{id}/contacts/{contact} | Body `{label?, channel?, stage?}`; stage is `contacted`, `replied`, `interested`, `paid` or `declined`. |
| DELETE /tests/{id}/contacts/{contact} | 204. Notes about the contact stay, unlinked. |
| PUT /tests/{id}/steps/{index} | Body `{done}`. |
| POST /tests/{id}/notes | Body `{summary, contact_id?, rights_ack: true}`. Saved as private evidence (interview, today) on the project; counts toward the evidence limit. |
| POST /tests/{id}/decide | Body `{decision, rationale, result_summary?, next_review_on?}`. One transaction: completes the test (result counted from the scoreboard when none is given), moves the tested assumption (proceed → supported, stop → contradicted, revise or investigate → unclear) and records the decision. 201 `{decision, next_assumption}`. |
| GET /today | `{tests[], week{contacts_added, notes_logged, decisions}}`; up to 10 running tests on active projects with day, next step and stage counts. |

## Assessment job

POST /projects/{id}/assessments requires an Idempotency-Key header and a project version. Country and buyer come from validated immutable job input. Body identifies the user's evidence entries and requested locale; reject foreign-workspace IDs. Return 202:

~~~json
{
  "job_id": "demo-job",
  "state": "queued",
  "status_url": "/api/v1/jobs/demo-job",
  "quota": {"reserved": 1, "remaining_unreserved": 3},
  "scope": "existing_approved_evidence",
  "is_demo": true
}
~~~

GET /jobs/{id} returns own job state and redacted stage/status. Completed jobs include an authorized assessment URL. POST /jobs/{id}/cancel requests cancellation; completion and cancellation race under one terminal-state transaction. GET /assessments/{id} returns own retained result with source-rights checks.

States: queued → running → completed / failed / cancelled. Retry scheduling and lease metadata are internal. At most one terminal result and one committed quota unit. A completed evidence-gap result consumes a unit only under the clearly disclosed contract; internal validation failure does not.

Same key/same payload returns the same job/result. Same key/different payload returns 409. Reopening a result is GET, never POST. Use backoff, maximum attempts, per-stage timeouts and a five-minute total processing deadline; operational pauses return 503 before accepting costly work.

## Billing and account lifecycle

| Route | Behavior |
| --- | --- |
| POST /billing/checkout | Server allowlist resolves canonical plan/provider price; no trusted client amount |
| POST /billing/portal | Authorized owner receives scoped hosted billing-management session |
| POST /webhooks/billing | Raw-body signature/replay validation, event inbox idempotency, asynchronous processing |
| GET /usage | Current allowance, reservations, committed use and exact reset; no raw provider payload |
| POST /exports | Own-account/project export; check license/redaction rules; quota/rate-limit |
| GET /exports/{id} | Own status or short-lived private download link |
| POST /deletion-requests | Deliberate user-confirmed scope; enqueue deletion, cancel future jobs and reconcile billing |
| POST /corrections | Report/claim reference and issue; no confidential content in public channels |

Billing provider state is authoritative for purchase events. A successful redirect never grants access. Store immutable plan/period snapshots, ignore duplicate events, reconcile missing or out-of-order delivery, and distinguish cancellation from refund/revocation. Manual pilot grants need an audited entitlement record and must not be reported as revenue.

## Editorial routes

Use a separate admin surface/server permission for source approval, evidence entry, review, publish/supersede/withdraw and removal requests. Require admin MFA and fresh authorization. Never accept a customer-supplied reviewed_by, publication status, admin flag, cost rate or paid-through date.

## Scope not supported

No arbitrary URL fetching, social scraping, external customer messaging, file upload, hosted surveys, public API keys, team invites or subscription upgrade proration in v1. Returning 404/unsupported is preferable to implementing an unbounded hidden workflow.
