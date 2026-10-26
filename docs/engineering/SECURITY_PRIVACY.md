# Security, privacy and regional review

**Status:** implementation requirements and research checklist. No legal clearance, compliance certification or production security testing has occurred. Requirements apply to the lean pilot as well as later expansion.

## Data map and minimization

Store account email/profile preferences; private business ideas, assumptions, research notes and experiments; reviewed shared catalog content; provider billing IDs; and redacted operational usage. Do not request national IDs, bank statements, card data, participant contact lists or raw WhatsApp exports for core use.

Keep participant contact/consent administration separate from public evidence and analytics. Text entry is private by default and limited. Warn before entering third-party identifying/sensitive material. Avoid sensitive-sector research in the pilot and redact unnecessary identifiers before AI processing.

## Tenant and administrative access

Require current workspace membership at web services, database rows, job execution, storage, export and cache reads. Revalidate IDs server-side. Use RLS for exposed tables, restricted grants/functions and explicit ownership predicates. Test with two real isolated identities. Privileged service credentials stay server-only; editorial access is separate from paid-customer access.

Following [Supabase RLS guidance](https://supabase.com/docs/guides/database/postgres/row-level-security), ensure private rows remain protected through actual query paths, including views. Never trust user-editable metadata for roles or entitlements. Privileged worker code must explicitly constrain workspace access; a server credential does not establish tenant isolation. Admin accounts require MFA; audit publication, grants, exports, corrections and deletion.

## Threats and controls

| Threat | Required control |
| --- | --- |
| Cross-workspace ID/citation guessing | Membership checks, same-workspace foreign keys, safe 404, isolation tests |
| Prompt injection in evidence | Treat content as data, no secrets/tools, allowlisted references, schema/claim validation |
| SSRF via an “idea URL” | Do not fetch arbitrary URLs in v1; later use restricted egress and validated allowlists |
| Browser XSS through reports | Structured rendering, sanitization, safe external links, content security policy |
| Billing forgery/replay | Raw-body signature, provider event uniqueness, event ordering, reconciliation |
| Job retry/parallel abuse | Atomic reservation, idempotent ledger, workspace concurrency and action rate limits |
| Secret/private data in logs | Redaction, request/job IDs, short diagnostic retention, restricted access |
| Leaked exports | Private storage, short-lived links, authenticated creation/read, no public bucket |
| Removed source persists | Dependency invalidation across reports, translations, caches, embeddings and stored exports |
| Backup revives deleted data | Encrypted backups, retention bounds, tombstones reapplied before restoration serves traffic |

## Dependency and runtime patching

Checked 2026-10-25. Re-check before every deploy and at least weekly:

| Component | Version | Check |
| --- | --- | --- |
| Next.js | 16.4.3 (latest stable; fixes the 2026-10-22 critical RCE advisories GHSA-673q-mjm6-r5xr and GHSA-2464-fhr4-w9xw, patched in 16.4.1) | `npm view next dist-tags`, GitHub advisories for `next` |
| React / React DOM | 19.3.1 (latest stable; no advisory affects 19.3.x) | `npm view react dist-tags` |
| Node.js | `engines`: `^22.23.4 \|\| >=24.22.1`, `.nvmrc` 24.22.1 (security releases of 2026-10-20) | nodejs.org/dist/index.json |
| Go toolchain | `toolchain go1.27.3` in go.mod (fixes 14 standard-library issues found by govulncheck in 1.27.0, 10 of them reachable from our code) | `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` |
| npm packages | `pnpm audit`: no known vulnerabilities | `pnpm audit` |

Versions are pinned exactly in package.json and the lockfile. Baseline response headers: `X-Content-Type-Options`, `X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`, and no `X-Powered-By`. Still open: a Content-Security-Policy with nonces (the inline theme script needs one).

## Retention and rights

Define collection purpose, lawful basis/consent where applicable, recipients/processors, retention, deletion, cross-border transfers and contact channel before collecting real personal data. Private-to-public research reuse requires separate permission, not a mandatory buried checkbox.

Proposed defaults for review: raw interview working notes up to 90 days when needed and permitted; redacted operational logs 30 days; content-free security/job metadata 90 days; active project data while account is used; post-account-deletion removal from live systems within 30 days; backups expire on a documented provider schedule. Source permissions and applicable obligations override defaults. Billing/legal records retained when required must be separated and narrowly scoped. Do not publish these as contractual promises until tooling and final policy support them.

A deletion request cancels queued work, revokes relevant access, removes private text/embeddings/exports, processes processor deletion when needed, and records a minimal completion tombstone. Report source withdrawal may require redaction even in previous versions. Already downloaded user copies cannot be technically recalled; send an appropriate correction notice through an authorized operational process where required.

## Jurisdiction questions to resolve

Saudi Arabia's [PDPL](https://dgp.sdaia.gov.sa/wps/wcm/connect/ce84f976-2fdf-4a76-a8c4-638b7ca9e3ba/Personal%2BData%2BEnglish.pdf?CACHEID=ROOTWORKSPACE-ce84f976-2fdf-4a76-a8c4-638b7ca9e3ba-oMcvYOB&CONVERT_TO=url&MOD=AJPERES) addresses personal-data processing and transfers abroad. Assess applicability to FURSA, actual transfer arrangements, processors, notices, rights and any required registrations/assessments under current rules. Do not conclude that every customer requires Saudi-only hosting, or that choosing a regional server resolves all obligations.

The UAE's [Federal Decree-Law 45/2021](https://uaelegislation.gov.ae/en/legislations/1972/download) provides a federal framework; exemptions and distinct free-zone regimes can matter. Review the actual entity, customers, data flows and processors rather than applying a single generic “UAE compliant” badge.

Lebanon's Ministry of Economy references [Law 81/2018 and personal-data processing declarations](https://economy.gov.lb/ar/services/البيانات-ذات-الطابع-الشخصي). Determine whether declarations, authorizations, notices or other duties apply to the actual operation. This pack identifies the issue, not a complete Lebanese legal analysis.

Qualified review is needed before real personal-data collection and paid launch. Keep that review scoped to actual processing; this documentation task itself does not register an entity or submit filings.

## Documents required before paid launch

Public terms describing scope and research limitations; privacy notice with real entity/contact/processors and retention; recurring billing/cancellation/refund disclosure; interview consent and separate publication permissions; vendor DPAs and source permissions; internal deletion/security-incident procedures. Drafts must match actual infrastructure and provider terms. Do not publish placeholders or machine-translated legal notices as finalized documents.
