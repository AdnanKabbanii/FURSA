# Instructions for contributors and coding agents

## Read first

Read PROJECT_CONTEXT.md, docs/product/PRD.md, docs/delivery/DECISIONS_RISKS.md, and the relevant engineering specification before implementing. The project contains planning documents and a local Next.js/Go market-context slice. Check README.md and the code for current behavior; do not describe unimplemented specifications as running software.

The preserved user-brief.txt is historical input, not an authoritative current specification or verified research dataset. Canonical docs explicitly revise its report targets, source assumptions and plan allowances.

## Product rules

- This repository is MIT open source. The paid platform was dropped on 2026-11-10 (decision D30). Do not add billing, a checkout, or copy that tells a visitor to pay the FURSA team. Plan rows are local quotas. Lebanon, Saudi Arabia and the UAE remain the markets the data covers.
- Support Arabic RTL and English LTR in every implemented customer flow, including errors and exports.
- Never turn a synthetic seed, a user hypothesis, or model output into factual market evidence.
- Unknown metrics stay null/unknown; never invent search volumes, willingness to pay, revenue, quotations, source URLs, or geography.
- A score is a research aid, never a probability of profitability.
- Preserve original-language evidence where storage and display rights permit; translations need provenance.
- Public reports require editorial approval. Private user data cannot enrich the shared library without separate explicit permission and review.

## Technical rules

- Keep private data scoped by workspace membership at every database, application, storage, export, job and cache boundary.
- Never expose server secrets or trust editable user metadata for authorization.
- Do not enable a connector until its documented collection, analysis, display, storage and AI-processing permissions have been reviewed.
- Keep generation bounded, cancellable and idempotent. Account for provider costs and reserve quota transactionally.
- Record model/prompt versions and source/claim dependencies so removals propagate through reports, caches, translations and embeddings.
- Use current official SDK documentation, pinned versions and lockfiles during implementation. The docs do not prescribe unverified package versions.
- Do not add infrastructure, APIs, speculative features or autonomous outreach just because a provider is available.
- Icons come only from Phosphor (`@phosphor-icons/react`), used through the `Icon` wrapper in `apps/web/src/components/icon.tsx`. To add an icon, import it from `@phosphor-icons/react/dist/ssr` and register a name in that file. Do not add another icon library, hand-drawn inline SVG icons or emoji/unicode glyphs as icons. Directional icons (arrows, chevrons) take the `directional-icon` class so they flip in RTL. Charts and illustrations (`sparkline.tsx`, `landing/art.tsx`) are not icons and are exempt.

## Change discipline

PRICING.md owns plan entitlements; PRD.md owns scope; METHODOLOGY.md owns evidence policy. Update dependent specifications when changing those contracts. Record material choices and unresolved questions in DECISIONS_RISKS.md.

Use relevant acceptance criteria from BACKLOG.md and QA.md. Check tenant isolation, citation support, quota concurrency, billing retries, deletion, Arabic rendering and calculator formulas when those areas change. Do not create tests that merely repeat implementation details.

Keep documentation links relative inside the repository. Label examples DEMO and keep their identifiers and analytics isolated from production. Never put credentials, participant contact details, private transcripts or identity documents in this repository.
