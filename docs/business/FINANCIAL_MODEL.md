# Financial model and budget

**Status, 10 November 2026:** historical. No company budget is being spent against this. The figures are the October 2026 operating model, not a forecast and not a bill. Account math is in [Cost per user](COST_PER_USER.md); editable inputs are in [assumptions.json](cost-model/assumptions.json).

## Shared cash services: $100/month working budget

| Item | Working allowance | Basis |
| --- | ---: | --- |
| Database/auth/storage base | $25 | Supabase Pro public starting price, subject to usage/add-ons |
| Web hosting base | $20 | Vercel Pro public headline; actual account/usage terms apply |
| Small worker | $10 | Allowance only; select and quote host before deployment |
| Transactional email | $10 | Allowance only; provider not selected |
| Monitoring/backup tooling | $10 | Allowance only; does not assume storage objects are in database backups |
| Shared optional data | $25 | Budget cap; no licensed dataset or provider approval secured |
| **Total** | **$100** | Additional projects, taxes, FX and overages excluded |

Sources: [Supabase pricing](https://supabase.com/pricing), [Vercel pricing](https://vercel.com/pricing). Do not count included compute/egress again as measured marginal cost. The account-service reserve represents uncertain incremental usage beyond the base budget; reconcile it against actual invoices rather than treating both as exact vendor costs.

The $100 budget is not sufficient for expensive enterprise data licenses or a custom multi-country cost database. If an essential license costs more, reprice the product or narrow scope before procurement. Do not automatically spend the allowance.

## Labor and one-time work

Recurring editorial baseline: 4 shared new/revised reports × 3 hours plus 2 hours refresh/quality work = 14 hours/month. At an assumed $12/hour opportunity cost, this is $168/month. This is an optimistic lean assumption; primary interviews and difficult markets may require much more time. Private AI reports do not include researcher review.

Support baseline: 6 minutes per paid solo account per month, valued at the same hourly rate; Studio modeling uses 18 minutes. At 100 Founder accounts, support consumes 10 hours/month. Measure first-month onboarding separately; 30 minutes each for 20 users is another 10 hours, not free.

Initial 15 library reports at 3 hours each imply 45 hours or $540 at that labor value. Development, design, sales, founder admin, legal/entity setup and acquisition are outside recurring editorial/support estimates. Add them to runway explicitly. For example, 200 development hours valued at $12/hour is another $2,400 of opportunity cost, not a cash invoice or delivery estimate.

## Revenue and contribution formulas

~~~text
Monthly recognized subscription revenue = paid plan revenue for service month, net of discounts, excluding transaction taxes
Payment fees = actual percentage basis × rate + per-transaction fixed fee
Direct contribution = revenue - payment fees - refund reserve - job costs - incremental account services
Operating result = direct contribution - Free burden - shared cash services - editorial labor - support labor
Company result additionally deducts development/admin/sales labor, acquisition, legal/entity costs, taxes and other overhead
~~~

Recognize annual revenue monthly if introduced; do not treat upfront annual cash as 12 times monthly profit. Refund reserve is a modeling allowance, not an extra fee guaranteed on every account. Source licenses purchased for shared reports should be amortized once; per-job data charges remain direct job cost.

## Baseline example: 100 Founder accounts

At $29/month and typical 2 assessments: revenue $2,900; direct paying-account cash costs $343; 1,000 active Free reserve $50; fixed cash services $100. Cash operating remainder is $2,407. Value support at $120 and editorial at $168: remainder **$2,119/month**, before the excluded company costs.

At full 4-assessment use, remainder after the same specified costs is **$2,059/month**. This is an arithmetic scenario, not demand or earnings prediction. A customer completing one valuable research cycle and cancelling is a likely pattern to investigate.

## Runway and spending controls

For a no-revenue 3-month pilot, base shared service allowance is $300. Add one-time domain/design/legal/entity costs only after quotes; they are unknown here. Allow another $30–$100/month for experimental job overruns and operational contingency only if the founder chooses that cash ceiling. Interview incentives, travel and participant recruitment require a separate approved budget.

Track a monthly cap and per-job limits at the application level; vendor dashboards may not be hard real-time spend stops. Start with single-job concurrency. Alert at 50% and 80% of the chosen budget and pause new expensive processing at the internal ceiling, allowing manual workspace tools to remain usable.

## What to measure before changing plans

Log actual tokens including reasoning/cache writes, model/region/tier, tool calls, retries and failed-job costs; invoices for shared services; paid and active Free accounts; refunds; support time; editorial time; renewals; paid acquisition spend by cohort; and deployment step-ups.

Report per-account median, p90 and maximum usage/cost, not just average. Reconcile summed event costs with provider invoices and flag unexplained differences. Calculate contribution by country/channel/plan without interpreting language as country.

Do not publish LTV based on assumed churn. A $30 acquisition cost already exceeds the baseline $25.07 first-month cash contribution after Free burden; a one-month customer would lose money before shared labor. Validate renewal and payback before scaling paid acquisition.
