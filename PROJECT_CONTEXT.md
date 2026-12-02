# Project context

**Updated:** 2026-11-10. **Status:** open source under MIT. The paid platform is not being built. Read [README](README.md) to run the code.

## What changed on 10 November 2026

I was going to sell this. Lebanon pilot, then Saudi Arabia and UAE discovery, Free plus a $29 Founder plan. I don't think that works as a business, so the repository is public instead. Decision D30 in [Decisions and risks](docs/delivery/DECISIONS_RISKS.md). Plan rows in the database are still local limits. Nothing charges a card.

The October documents under `docs/` are the planning pack from that attempt. Prices, interview quotas and launch phases in them are not a current offer.

## Earlier constraints

These were the constraints while it was a product plan. They explain why the code looks the way it does.

- Arabic-first, original research, not a clone of BusinessIdeasDB.
- Lebanon first, Saudi Arabia and UAE as the other markets with public context.
- One person, lean budget.
- Specs and a local app, not a hosted service.

## Product promise

Help a founder discover a real customer problem, examine the evidence and economics, run an inexpensive test, and record a decision. The product loop is **Discover → Evaluate → Validate → Decide**.

Two entrances lead to one workspace: “Help me find an opportunity” and “I already have an idea.” A useful outcome can be proceeding, changing direction, or avoiding a bad investment.

## Proposed v1, from the product plan

This list is what the October spec asked for. Simple billing was on it. That part is not being built.

Arabic and English responsive web app; one selected Lebanese B2B service or small-software niche; 10–15 reviewed reports at the paid-pilot gate; country/budget/skill filters; source-linked reports; private projects; assumptions and experiment tracker; editable economics calculator; bounded AI-assisted assessments; print-friendly export; simple billing and an editorial admin.

Use 5 real reports for the concierge/prototype phase. Library reports are human reviewed. Private generated assessments are marked AI assisted and unreviewed unless actually reviewed. Neither is described as a guaranteed business opportunity.

Saudi/UAE interviews do not imply Saudi/UAE library coverage. Show country coverage explicitly and offer a research-gap result when local evidence is missing.

## Technology choices that still hold

- Stack (2026-10-25): Next.js/TypeScript for public and signed-in pages, a Go API/worker/ingestion binary, Postgres. Model choice follows the Arabic evaluation in [AI model selection](docs/engineering/AI_MODEL_SELECTION.md). There is no deployment and no merchant account.
- Plan names still exist as local quotas. The old $29 Founder proposal is in [Pricing](docs/business/PRICING.md), marked historical.
- Consented interviews, first-party experiments, and reviewed official sources with documented permissions. External platform connectors stay off.
- Public statistics (World Bank, ILOSTAT, OpenStreetMap) are market context only. They never count as demand evidence.
- No automated social scraping, live market scans, autonomous outreach, or mobile apps.

## Cost notes, historical

The October model put a $29 Founder account at about $7.81/month at typical use, or $8.41 at full allowance, if shared costs were spread over 100 paying accounts and 1,000 active Free accounts. Those figures are assumptions. They exclude development and acquisition, and no Arabic job was benchmarked against the $0.30 assessment budget. The calculator is still in [Cost per user](docs/business/COST_PER_USER.md). It is not a price list.

## Why the plan is narrower than the pasted brief

The pasted plan's 50–100 reports, 12 monthly validations plus live scans, and three launch countries were more than a solo founder could support. The narrower version is what the October docs describe. D30 then dropped the company around that version.

## Where it stands

The local app runs. Payments, outbound email, a reviewed library, export/deletion and hosting were never built. The old milestone (interviews, five sample reports, a concierge pilot) is in the [Roadmap](docs/delivery/ROADMAP.md) as history.

FURSA/فرصة is still a working name. No domain, trademark, company, payment account, or customer evidence came out of the planning pack.
