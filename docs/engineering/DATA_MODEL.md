# Data model and invariants

**Status:** logical design, not executable migrations. Use UUIDs for records, UTC timestamps, explicit locale/currency/country codes and schema-versioned JSON where appropriate. Names below are canonical until a recorded design change.

## Catalog and source records

| Entity | Important fields and purpose |
| --- | --- |
| source_permissions | provider, URL, access method, allowed purposes/audiences/AI processing/export, permission reference, reviewer, expires_at, status, retention policy |
| markets | country_code, optional city, label_ar/en, coverage_status, currency defaults; no implied evidence coverage |
| opportunities | slug, market_id, segment, category, capital assumptions/currency, required skills, lifecycle; no user-private content |
| catalog_evidence | source_permission_id, independent_business_key, observation date, collection date, market/geography basis, allowed original/summary, language, expiry, status |
| competitor_profiles | opportunity/market linkage, direct/substitute/manual type, buyer/workflow fit, observed pricing/currency/date, evidence references |
| report_versions | opportunity_id, version, schema_version, reviewed_by/at, published_at, expires_at, lifecycle, localized structured content, is_demo |
| claims | parent report_version OR private assessment, workspace_id when private, class, text, evidence links, support/contradiction, status |
| claim_evidence | claim_id and exactly one catalog_evidence_id OR private_evidence_id, relation, optional permitted span reference |

Catalog raw evidence and permission records are editorial/internal data. Public report DTOs expose only allowed reviewed information. An evidence source being on the public internet does not make its database row publicly readable.

## Private workspace records

| Entity | Important fields and purpose |
| --- | --- |
| profiles | auth_user_id, UI locale, timezone, onboarding preferences; minimal personal data |
| workspaces | owner_user_id, name, status, created_at; v1 personal workspace |
| memberships | workspace_id, user_id, role, status; unique pair; single member enforced in launch entitlement |
| projects | workspace_id, idea, buyer_segment, country_code, origin_report_version_id nullable, status, active flag, archived_at |
| private_evidence | workspace_id, project_id, source type, permission/consent reference, observation date, summary, visibility, expiry, is_demo; optional experiment_id and contact_id for notes taken during a test |
| assumptions | workspace_id, project_id, statement, risk, status, supporting/contradicting evidence IDs |
| experiments | workspace_id, project_id, hypothesis, method, precommitted thresholds, start/end, status, results, limitations, is_demo; for two-week tests also assumption_id, steps (checklist), target_successes and target_contacts read from "K of N", first_message |
| decisions | workspace_id, project_id, proceed/revise/stop/investigate, rationale, evidence references, decided_at, next_review_at, experiment_id (the test it closed) |
| test_contacts | workspace_id, experiment_id, founder-chosen label (initials or nickname), channel, stage (contacted, replied, interested, paid, declined); no contact details |
| assessments | workspace_id, project_id, job_id, input/source versions, model/prompt/schema versions, structured content, review_status, evidence_status, is_demo |
| economics_scenarios | workspace_id, project_id, named scenario, versioned inputs/units/sources, calculated outputs, missing-cost flags |

Project origin stores a report reference, not an uncontrolled copy of all licensed evidence. Private generated results and user notes remain readable/exportable after cancellation within retention rules. Full catalog access follows plan; source revocation overrides both.

## System and billing records

| Entity | Important fields and purpose |
| --- | --- |
| subscriptions | workspace_id, provider/customer/subscription IDs, canonical plan, status, period_start/end, paid_through, cancel_at_period_end, provider_version/last_event_at |
| quota_periods | workspace_id, entitlement, start/end, limit, reserved_count, committed_count, plan_snapshot; unique workspace/entitlement/period |
| dictation_sessions | workspace_id, user_id, quota_period_id, language, reserved_seconds, charged_seconds, created_at, settled_at; no audio or transcript |
| jobs | workspace_id, requester_id, project_id, type, immutable input/version/hash, idempotency_key, state, lease, attempts, cancellation, quota_period_id |
| usage_ledger | append-only stage/provider usage, input/cached/write/output/reasoning token metrics, tools, rate_card_version, cost, quota reserve/commit/release events |
| webhook_events | provider, unique event_id, signature status, received_at, event timestamp/version, processing outcome; restricted raw fields |
| audit_events | actor/role, action, target ID, time, outcome; no transcript text or secrets |
| deletion_requests | subject/source ID, scope, status, affected artifacts, completed_at, content-free restore tombstone |

Do not store card details. Provider identifiers are sensitive operational data. Raw webhook payload retention must be limited and redacted; reconciliation must not expose it to customers.

## Integrity rules

1. Every private child has workspace_id and a composite parent foreign key enforcing the same workspace. A valid UUID from another tenant is still unauthorized.
2. Claims have exactly one report or assessment parent; private claims match the assessment workspace. Catalog claims cannot reference private evidence. Private evidence links must match both workspace and project unless explicit same-workspace reuse is allowed.
3. Source records may be retrieved only for approved purpose/audience, active permission and unexpired retention. A source revocation invalidates dependent claims and cached artifacts.
4. published requires reviewer, source/claim checks and non-demo content. is_demo cannot be changed to real to bypass review; real evidence must be entered with provenance.
5. Preserve null for unknown price, volume, geography and dimension scores. Numeric zero is a measurement or explicit input, not missing data.
6. One active generation job per workspace; unique workspace/job-type/idempotency key and input hash. Same key with different input is a conflict.
7. For a quota period, reserved_count >= 0, committed_count >= 0 and reserved + committed <= limit. State transitions and ledger entries are atomic and idempotent.
8. Subscription event ordering uses provider version/event time plus reconciliation; duplicates never grant another allowance. The same subscription cannot attach to two workspaces.
9. Money has currency and precision; billing uses integer minor units or exact decimal. Calculator scenarios never mix currencies without explicit sourced FX.
10. Saving a decision does not automatically upgrade a hypothesis to verified evidence.

## Assessment contract example: synthetic research gap

~~~json
{
  "schema_version": "assessment.v1",
  "is_demo": true,
  "country_code": "LB",
  "review_status": "ai_assisted_unreviewed",
  "evidence_status": "insufficient",
  "problem": "Hypothesized order-management friction among home sellers",
  "claims": [],
  "unknowns": ["Problem frequency", "Current spending", "Willingness to pay"],
  "metrics": {"monthly_search_volume": null, "market_size": null},
  "next_experiment": {
    "method": "operator_interviews",
    "proposed_sample": 10,
    "purpose": "Test whether the hypothesized workflow problem recurs"
  }
}
~~~

This example is not a collected observation. Schema validation and reference authorization are required even when the model returns well-formed JSON.

## Index and access plan

Index memberships by user/workspace, projects/evidence/experiments by workspace/project, catalog evidence by market/status/expiry, claims by parent, jobs by eligible state/lease, provider IDs uniquely, and ledger by workspace/time/job. Use database constraints for ownership and quota invariants; application checks add context rather than replace them.

Enable RLS for exposed tables and grant minimum table/function access. Restrict editorial/system schemas, privileged functions and storage separately. Test real anon, user A, user B and admin roles through actual access paths; see [security](SECURITY_PRIVACY.md) and [QA](QA.md).
