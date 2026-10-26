# Proposed architecture

**Status:** implemented locally: public market-context pages, accounts and sessions, private workspaces, plans and quota, and AI assessment jobs. No hosted infrastructure, email provider, payments or production data exist yet. Scope: [PRD](../product/PRD.md). Decisions: [decision log](../delivery/DECISIONS_RISKS.md).

## Design goals

One solo-maintainable codebase; bilingual customer experience; strict private workspace isolation; small curated library; traceable claims; durable bounded research jobs; low fixed cost. Prefer explicit ordinary code and database constraints over a fleet of agents or services.

## Components (implementation decision 2026-10-25)

The founder chose a Go backend and Next.js frontend; see D09 in the [decision log](../delivery/DECISIONS_RISKS.md). Code lives in `apps/web` and `services/api`.

| Component | Choice | Reason / condition |
| --- | --- | --- |
| Public site and app UI | One Next.js (App Router, TypeScript) app, `/ar` and `/en` routes | Public pages are server-rendered/statically generated for SEO and answer engines. Signed-in pages live in the same app as client-heavy routes. A separate Vite SPA would add a second build, deploy, i18n/RTL setup and auth integration without a measured performance need |
| UI | Tailwind with logical properties (`ms-`, `pe-`, `start`/`end`) | Arabic/English from one stylesheet |
| API, worker, ingestion | One Go binary (`fursa serve`, `fursa ingest`, later `fursa worker`) using `net/http` and pgx | Low memory, single static deploy, good concurrency for connectors and jobs. Authorization lives in Go application services |
| Database | PostgreSQL (Supabase or another managed Postgres; embedded Postgres for local dev only) | Relational invariants, Postgres-backed queue; region/privacy review before provisioning |
| Auth | Supabase Auth (or equivalent) issues sessions in Next.js; Go verifies the access token against the provider's JWKS and checks workspace membership on every request | Never trust user-editable metadata; RLS denies direct client access to private tables as defence in depth |
| Jobs | Postgres table with `FOR UPDATE SKIP LOCKED` leases, run by the Go worker | Durable state and retries without another vendor |
| External data | Go connectors gated by `source_permissions` (status, purpose, audience, expiry) | Checked before fetch, again inside the write transaction, and at read time |
| AI | Provider adapter with per-stage model config; Claude and OpenAI candidates at equal list prices | Final choice by the 30-case Arabic evaluation; see [AI model selection](AI_MODEL_SELECTION.md) |
| Billing | Hosted merchant-of-record checkout candidate | Actual Lebanese entity and payout approval required; Paddle not assumed approved |
| Email | Transactional provider, not yet chosen | Sign-in and operational emails; separate opt-in for marketing |
| Observability | Structured redacted logs (`slog`) and minimal product events | Track costs/failures without copying private research into analytics |

No separate vector database initially. A small catalog can use explicit tags, normalized search and human categorization. Add PostgreSQL vector search only after an evaluation shows retrieval improvement and source-deletion handling is tested.

## Data flow

~~~mermaid
flowchart TB
  subgraph Collect["1. Collect (Go ingest, monthly)"]
    SP[(source_permissions)] -->|approved + purpose + unexpired| C[Connectors: World Bank, ILO, OSM]
    C --> IR[(ingest_runs audit)]
    C --> CTX[(indicator_observations, poi_counts)]
  end
  subgraph Edit["2. Editorial (founder)"]
    INT[Consented interviews, competitor facts] --> EV[(catalog_evidence)]
    EV --> CL[(claims + claim_evidence)]
    CL --> RV[(report_versions, human reviewed)]
  end
  subgraph Private["3. Private workspace"]
    PR[(projects, assumptions, experiments, decisions)]
    J[(jobs + quota)] --> W[Go worker] --> LLM[AI adapter]
    W --> AS[(assessments + private claims)]
  end
  CTX -->|context section, never demand evidence| RV
  CTX --> PUB[Next.js public pages: markets, sources, reports]
  RV --> PUB
  EV --> W
  PR --> W
~~~

Market context data (economy, labour, mapped businesses) can frame a report but never supports a demand, willingness-to-pay or opportunity claim. The API marks it `data_kind: market_context` and the UI labels it.

## Authentication and access (implemented)

- **Accounts:** `users` (email, verification), `password_credentials` (argon2id, optional so OAuth-only users work later), `user_identities` (Google/SSO later), `auth_tokens` (single-use, hashed, expiring: email verification 24 h, reset 1 h, magic link later).
- **Sessions:** random 256-bit token in an HttpOnly cookie; only its SHA-256 is stored. Idle 7 days (extended at most hourly), absolute 30 days. A new session on every sign-in; password reset or change revokes other sessions. Users can list and revoke devices.
- **CSRF:** Go's `http.CrossOriginProtection` (Sec-Fetch-Site/Origin) on all routes, plus JSON-only request bodies. State never changes on GET (email verification needs a click).
- **Enumeration:** login, reset and signup give the same response whether or not an email exists; unknown-email logins spend the same hashing time.
- **Browser path:** Next.js rewrites `/api/v1/*` to Go, so the cookie is first-party. `proxy.ts` sends visitors without a session cookie to sign-in; Go remains the only authority. Signed-in pages are static shells that load data in the browser (project ids travel as `?id=`, so private pages are never prerendered per id).
- **Workspaces:** every request re-checks membership of the session's active workspace; children carry `workspace_id` with composite foreign keys; foreign ids return 404. Plan caps (projects, seats, quota) are checked under a row lock on the workspace.
- **Jobs and quota:** one unit reserved atomically per request with an idempotency key; one active job per workspace (partial unique index); the worker commits on a saved result and releases on failure, cancellation or exhausted retries.

## Request and job lifecycle

1. Validate server-side session, workspace membership, plan and input bounds.
2. In one transaction, deduplicate idempotency key, enforce one active job, reserve quota against a period, and enqueue the immutable job input/version.
3. Return 202 and a stable job ID. The browser polls status with bounded backoff; refresh does not create a new job.
4. Worker leases one job atomically, checks current eligibility, retrieves minimum evidence, processes within limits, and records stage usage/cost.
5. Before completion, recheck source rights, workspace access and cancellation. Atomically save result and commit quota once; failures release once.
6. Render results only after a fresh access/rights check. Queue processing never runs as a long-lived background promise attached to a web request.

Use a durable lease, heartbeat, attempt count and terminal-state guard. A worker restart can recover an expired lease without duplicating quota or result. Provider charges from failed/abandoned attempts remain visible in the cost ledger.

## Deployment boundary

Proposed pilot topology (not provisioned): Next.js on a commercial web host plan; the Go binary on one small VM or container host; managed Postgres in the same region. The Go service is stateless, so it scales by adding instances. Ingestion runs monthly; production OpenStreetMap volume moves to extracts or a self-hosted Overpass per the OSM usage policy.

Local development first, staging with synthetic fixtures, then a limited production pilot. Separate secrets, databases and billing modes. Never send production transcripts to a preview deployment. Use a commercial-suitable web plan; confirm worker hosting and scheduling support rather than assuming web-function limits fit long jobs.

The initial $100 monthly shared cash budget includes only allowances for worker/email/monitoring/data; those providers and costs are not selected. See [financial model](../business/FINANCIAL_MODEL.md).

Select a hosting/database/AI processing region only after mapping data and transfer requirements. Availability in a region is not legal clearance. Maintain encrypted backups plus a tested restore and deletion-tombstone replay procedure.

## Integration and change policy

Review current [Supabase RLS guidance](https://supabase.com/docs/guides/database/postgres/row-level-security), [server-side clients](https://supabase.com/docs/guides/auth/server-side/creating-a-client?queryGroups=framework&framework=nextjs) and [changelog](https://supabase.com/changelog) before implementation. This document intentionally avoids guessed framework/SDK signatures. Pin dependencies and commit a lockfile once code starts.

External source connectors remain disabled unless the source registry records permitted use and expiry. Model/provider changes require the [evaluation gate](QA.md) and updated cost rate card. No platform account, paid service or data partnership is created by accepting this architecture.

## First vertical slice

Implement one real reviewed report and one private project with a manual assumption/experiment/decision flow in both languages. Prove session handling, private access and RTL before AI or billing. Add the curated catalog, then bounded jobs, then approved payment integration.
