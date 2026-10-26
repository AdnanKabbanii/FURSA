# Project context

**Updated:** 2026-10-25. **Status:** planning baseline. Read [README](README.md) for the complete index.

## User-confirmed constraints

- Build toward an Arabic-first SaaS inspired by BusinessIdeasDB, with original positioning and research.
- Start with a Lebanon pilot and Saudi Arabia/UAE customer discovery.
- Assume a solo founder and a lean budget.
- Current deliverable is Markdown specifications and researched knowledge documents. Implementation follows separately.

## Product promise

Help a founder discover a real customer problem, examine the evidence and economics, run an inexpensive test, and record a decision. The product loop is **Discover → Evaluate → Validate → Decide**.

Two entrances lead to one workspace: “Help me find an opportunity” and “I already have an idea.” A useful outcome can be proceeding, changing direction, or avoiding a bad investment.

## Proposed v1

Arabic and English responsive web app; one selected Lebanese B2B service or small-software niche; 10–15 reviewed reports at the paid-pilot gate; country/budget/skill filters; source-linked reports; private projects; assumptions and experiment tracker; editable economics calculator; bounded AI-assisted assessments; print-friendly export; simple billing and an editorial admin.

Use 5 real reports for the concierge/prototype phase. Library reports are human reviewed. Private generated assessments are marked AI assisted and unreviewed unless actually reviewed. Neither is described as a guaranteed business opportunity.

Saudi/UAE interviews do not imply Saudi/UAE library coverage. Show country coverage explicitly and offer a research-gap result when local evidence is missing.

## Proposed business and technology choices

- Launch Free and Founder, with Founder proposed at $29/month, 4 completed assessments per billing month, 3 active projects, and 1 seat. Reopening a report is free. See [Pricing](docs/business/PRICING.md) for exact semantics.
- Defer annual subscriptions and additional tiers until retention, costs and payment operations are measured.
- Start with consented interviews, first-party experiments, and reviewed competitor/official sources with documented permissions. External platform connectors are disabled by default.
- Stack (founder decision 2026-10-25): Next.js/TypeScript for public and signed-in pages, a Go API/worker/ingestion binary, managed PostgreSQL. Deployment region, merchant approval and model provider remain unresolved; model choice follows the Arabic evaluation in [AI model selection](docs/engineering/AI_MODEL_SELECTION.md).
- Public statistics (World Bank, ILOSTAT, OpenStreetMap) are enabled as market context only, after a terms review; they never count as demand evidence.
- Avoid automated social scraping, live market scans, autonomous outreach, broad physical-business feasibility reports, mobile apps, and team collaboration in v1.

## Cost conclusion

Under explicit assumptions, a $29 Founder account costs about $7.81/month at typical use or $8.41 at full allowance when shared costs are spread over 100 paying accounts with 1,000 active Free accounts. These operating estimates include modeled research/support time, but exclude development, acquisition and other company costs. The automated assessment budget is $0.30; actual Arabic jobs have not been benchmarked. See [Cost per user](docs/business/COST_PER_USER.md) and its editable calculator before changing entitlements.

## Why the plan is narrower than the pasted brief

The pasted plan's 50–100 reports, 12 monthly validations plus live scans, and three launch countries exceed a prudent solo-founder baseline. Begin with smaller coverage, capped processing, and observed costs. These are revised recommendations, not changes to the user's confirmed preferences.

## Next concrete milestone

Complete founder inputs, conduct 12 Lebanon discovery interviews plus 6 each in Saudi Arabia and UAE, produce 5 real sample reports, and run a concierge pilot with 5 founders. Price discussions and pilot commitments precede paid infrastructure and extensive automation. See [Roadmap](docs/delivery/ROADMAP.md).

FURSA/فرصة remains a working name. No domain, trademark, company, payment account, external data permission, or customer evidence has been secured by preparing these docs.
