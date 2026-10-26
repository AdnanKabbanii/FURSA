# FURSA | فرصة

An Arabic-first workspace for discovering customer problems, assessing business opportunities, and testing an idea before committing significant money.

**Status:** running locally: licence-reviewed market-context pages (World Bank, ILO, OpenStreetMap), email/password accounts, private workspaces with projects, evidence, assumptions, experiments and decisions, all four plans as enforced entitlements, Studio invitations, and AI-assisted assessments (GPT-6 Luna + GPT-6.1 Sol). Not yet: payments, an email provider, the reviewed report library, export/deletion, and hosting. **Prepared:** 25 October 2026. **Owner:** solo founder. **Confirmed launch direction:** Lebanon pilot, with Saudi Arabia and UAE customer discovery.

## Start here

1. Read [Project context](PROJECT_CONTEXT.md) for the scope and decisions.
2. Read the [Product requirements](docs/product/PRD.md) and [Maya example](docs/examples/MAYA_CASE.md) to understand the experience.
3. Review [Cost per user](docs/business/COST_PER_USER.md): the original scan allowances need revision; the bounded $29 offer is the proposed test.
4. Complete the priority items in [Founder inputs](docs/delivery/FOUNDER_INPUTS.md).
5. Follow the [Roadmap](docs/delivery/ROADMAP.md) and implement the first slice in the [Backlog](docs/delivery/BACKLOG.md).

## Code

| Path | What it is |
| --- | --- |
| [services/api](services/api/README.md) | Go: migrations, source-permission-gated ingestion, read API |
| [apps/web](apps/web) | Next.js: `/ar` and `/en` public pages (markets, sources, methodology), sitemap, `llms.txt` |

Requirements: Go (the pinned 1.27.3 toolchain downloads automatically) and Node.js 22.23.4+ or 24.22.1+ (see `apps/web/.nvmrc`).

Run locally (two terminals):

```bash
cd services/api && go build -o bin/fursa ./cmd/fursa && FURSA_EMBEDDED_PG=1 ./bin/fursa dev
```

```bash
cd apps/web && pnpm install && pnpm dev
```

Then open http://localhost:3000.

## Product and customer experience

| Document | Purpose |
| --- | --- |
| [PRD](docs/product/PRD.md) | MVP requirements, exclusions, acceptance criteria |
| [User journeys](docs/product/USER_JOURNEYS.md) | Screens, flows, permissions, empty and failure states |
| [Arabic and localization](docs/product/LOCALIZATION.md) | Arabic/English, RTL, dialects, currencies, accessibility |
| [Maya case](docs/examples/MAYA_CASE.md) | Explicitly simulated end-to-end Lebanese user example |
| [Seed hypotheses](docs/examples/SEED_HYPOTHESES.md) | Research candidates; none are validated opportunities |

## Research and knowledge

| Document | Purpose |
| --- | --- |
| [Research findings](docs/research/FINDINGS.md) | What was verified, what changed from the pasted brief |
| [Source register](docs/research/SOURCE_REGISTER.md) | Dated primary sources and limitations |
| [Competitors](docs/research/COMPETITORS.md) | Public product comparison and differentiation |
| [Markets and discovery](docs/research/MARKETS.md) | Lebanon pilot, Saudi/UAE discovery, market-sizing method |
| [Data access](docs/research/DATA_SOURCES.md) | Collection permissions, provider decisions, retention |
| [Evidence methodology](docs/research/METHODOLOGY.md) | Claims, confidence, scoring, publication and corrections |
| [Arabic NLP](docs/research/ARABIC_NLP.md) | Lean language pipeline and evaluation dataset |
| [Original input](docs/research/input/user-brief.txt) | Preserved pasted conversation; unverified historical input |

## Business

| Document | Purpose |
| --- | --- |
| [Pricing](docs/business/PRICING.md) | Free and Founder launch offer, quotas, cancellation |
| [Cost per user](docs/business/COST_PER_USER.md) | Per-account costs, original versus revised plans, sensitivity and recommendation |
| [Financial model](docs/business/FINANCIAL_MODEL.md) | Report budgets, unit economics, runway assumptions |
| [Go to market](docs/business/GO_TO_MARKET.md) | Concierge pilot, distribution, pricing experiments |

Reproduce the numbers with [calculate.py](docs/business/cost-model/calculate.py), edit [assumptions.json](docs/business/cost-model/assumptions.json), and inspect the [calculated tables](docs/business/cost-model/COST_TABLES.md). This offline calculator makes no API calls.

## Engineering

| Document | Purpose |
| --- | --- |
| [Architecture](docs/engineering/ARCHITECTURE.md) | Proposed stack, components, deployment boundaries |
| [Data model](docs/engineering/DATA_MODEL.md) | Entities, invariants, tenant boundaries, example contracts |
| [API specification](docs/engineering/API_SPEC.md) | Proposed routes, job states, errors, idempotency |
| [AI research pipeline](docs/engineering/AI_PIPELINE.md) | Grounded generation, evaluation, cost controls |
| [AI model selection](docs/engineering/AI_MODEL_SELECTION.md) | Claude vs OpenAI candidates, prices, self-hosting threshold |
| [Security and privacy](docs/engineering/SECURITY_PRIVACY.md) | Access control, source removal, regional review |
| [Quality assurance](docs/engineering/QA.md) | Meaningful checks and release gates |

## Delivery and operations

| Document | Purpose |
| --- | --- |
| [Founder inputs](docs/delivery/FOUNDER_INPUTS.md) | Information and evidence the founder must prepare |
| [Roadmap](docs/delivery/ROADMAP.md) | Solo-founder phases with decision gates |
| [Backlog](docs/delivery/BACKLOG.md) | Ordered work packages and acceptance criteria |
| [Decisions and risks](docs/delivery/DECISIONS_RISKS.md) | Accepted decisions, open choices, risk register |
| [Operating runbook](docs/delivery/OPERATIONS.md) | Publication, failures, billing, deletion, backups |

## Reusable templates

- [Opportunity report](docs/templates/OPPORTUNITY_REPORT.md)
- [Customer interview](docs/templates/CUSTOMER_INTERVIEW.md)
- [Validation experiment](docs/templates/VALIDATION_EXPERIMENT.md)
- [Competitor profile](docs/templates/COMPETITOR_PROFILE.md)
- [Evidence record](docs/templates/EVIDENCE_RECORD.md)

## Reading rules

**Verified** means a cited primary source was inspected, or a documented first-party observation exists. Vendor claims are verified as claims made by the vendor, not independently verified results. **Hypothesis** means a proposition to test. **Decision** means a proposed or accepted product choice. **Demo** means synthetic material, excluded from production research and metrics.

There is no verified FURSA customer demand, revenue, market size, or proprietary dataset yet. Pricing and dates are planning assumptions. Source access does not establish reuse rights. The documents specify publication controls; they do not claim legal clearance or vendor onboarding.

Canonical ownership: scope lives in PRD; entitlements in PRICING; financial assumptions in FINANCIAL_MODEL; research rules in METHODOLOGY; source facts in SOURCE_REGISTER. Update those first when a decision changes.
