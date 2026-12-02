# Cost per user: do the plans make sense?

**Status, 10 November 2026:** historical. This model is why the subscription was dropped (see D30). The recommendation below was the commercial plan. It is not a current price.

**Recommendation at the time:** test Free + **Founder at $29/month with 4 bounded assessments**, 3 active projects and 1 seat. Do not include live market scans, unlimited chat or researcher review of every private assessment. The earlier three-tier offer is too exposed to unknown data-acquisition costs.

**Prepared:** 2026-10-25. USD. All usage, labor, reserves and customer counts below are assumptions, not measured production costs. Vendor rates are sourced; a reproducible offline model is included.

## What one user means

A paying account is one workspace/subscription, not necessarily one person. Founder has 1 seat; a future Studio would have 3. Free costs use **monthly active Free accounts**, not all historical signups. Shared costs are allocated over paying workspaces; no imaginary revenue is assigned to Free.

The base scenario is **100 paying workspaces and 1,000 active Free accounts**, with $100/month shared cash services and $168/month shared editorial labor. It is a comparison scenario, not a growth forecast. At very small scale, allocated cost per account is much higher.

## One bounded assessment: budget $0.30

The costed product analyzes approved existing research plus the user's permitted inputs. It does not buy a new corpus, search social platforms or pay a researcher to conduct interviews for that individual user.

The current [official API rate card](https://developers.openai.com/api/docs/pricing) lists Standard short-context input/output rates per million tokens of $0.10/$0.50 for GPT-6 Luna and $2/$10 for GPT-6.1 Sol. These are API costs, separate from a ChatGPT/Codex subscription. Proposed use requires quality evaluation and account availability.

| Step | Candidate | Input tokens | Total billed output tokens | Unbuffered cost |
| --- | --- | ---: | ---: | ---: |
| Extract/classify | GPT-6 Luna | 12,000 | 2,000 | $0.00220 |
| Synthesize report | GPT-6.1 Sol | 20,000 | 6,000 | $0.10000 |
| Check support | GPT-6 Luna | 10,000 | 1,500 | $0.00175 |
| Translate | GPT-6 Luna | 6,000 | 6,000 | $0.00360 |
| Total before allowances | | 48,000 | 15,500 | $0.10755 |

Output counts include reasoning tokens, not just visible report text. Token budgets are unmeasured hypotheses for this pipeline. Count Arabic tokens using actual API usage during the pilot; do not derive them from English word counts.

The calculation adds 25% to all input cost as a conservative cache-write allowance, then 25% processing/retry contingency and 10% regional uplift. Add $0.0002 embeddings and $0.04 retrieval/worker allowance: **$0.20279**, rounded up to a **$0.30 all-in automated assessment budget**. No cache-hit, Batch or Flex saving is assumed. Model, context, caching and regional prices must be rechecked before implementation.

This reserve is not permission to exceed job limits. A $1 or $3 assessment is tested below. Human research and live scans are separate products/costs.

## Cost of a $29 Founder account at 100 paying accounts

| Item | Typical: 2 assessments | Full allowance: 4 | Basis |
| --- | ---: | ---: | --- |
| Payment fee | $1.95 | $1.95 | 5% × $29 + $0.50, headline Paddle structure |
| Refund/chargeback reserve | $0.58 | $0.58 | Assumed 2% of plan revenue; not a vendor fee quotation |
| Account services reserve | $0.30 | $0.30 | Incremental email/storage/egress contingency beyond fixed budget |
| Assessments | $0.60 | $1.20 | $0.30 each |
| **Direct paying-account cash cost** | **$3.43** | **$4.03** | Before free users/shared costs/labor |
| Active Free burden | $0.50 | $0.50 | 10 Free × $0.05 reserve |
| Shared cash services | $1.00 | $1.00 | $100 / 100 paying accounts |
| **Allocated cash operating cost** | **$4.93** | **$5.53** | Includes free burden and service budget |
| Support labor | $1.20 | $1.20 | 6 minutes × assumed $12/hour |
| Shared editorial labor | $1.68 | $1.68 | 14 hours × $12 / 100 |
| **Modeled operating cost/account** | **$7.81** | **$8.41** | Cash plus specified labor |
| **Remaining from $29** | **$21.19** | **$20.59** | Before exclusions below |
| **Operating margin on this basis** | **73.1%** | **71.0%** | Not accounting net margin |

Fee source: [Paddle pricing](https://www.paddle.com/pricing). Assumes one monthly checkout and fee basis equal to plan price. Transaction taxes, FX, payout costs, refunds and actual contract terms can alter effective fees. A 15% checkout tax is merely an illustrative sensitivity: if the percentage fee applies to $33.35 rather than $29, the fee increases by about $0.22. No actual country tax rate is asserted by this example.

The $12/hour labor value is a founder planning input, not a wage benchmark. Six minutes of support is an efficiency target; high-touch onboarding needs a separate launch budget.

## Why the first customers cost more

Same Founder assumptions, typical 2 assessments/month, Free:paid ratio 10:1:

| Paying accounts | Active Free | Cash operating cost/account | Including editorial/support labor | Remaining from $29 |
| --- | ---: | ---: | ---: | ---: |
| 5 | 50 | $23.93 | $58.73 | -$29.73 |
| 20 | 200 | $8.93 | $18.53 | $10.47 |
| 50 | 500 | $5.93 | $10.49 | $18.51 |
| 100 | 1,000 | $4.93 | $7.81 | $21.19 |
| 200 | 2,000 | $4.43 | $6.47 | $22.53 |

This holds the $100 service budget constant only for sensitivity analysis. Re-price compute, storage, worker concurrency, email, backups and licenses at each scale. It is not a promise that 2,200 active accounts fit every base allowance.

## Revised tiers versus original allowances

Possible future tiers at **full use**, 100 paying accounts, same shared allocation:

| Candidate | Price | Assessments | Direct paid cash cost | Operating cost incl. allocated services, Free and specified labor | Remaining | Recommendation |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| Free | $0 | 0 | $0.05 active-account reserve | Shared burden recovered from paid | Negative by design | Keep manual tools and real samples; cap abuse |
| Explorer | $12 | 1 | $1.94 | $6.32 | $5.68 | Defer: thin contribution for acquisition and support |
| Founder | $29 | 4 | $4.03 | $8.41 | $20.59 | Best initial paid test |
| Studio | $79 | 12 | $10.53 | $17.31 | $61.69 | Defer: 3-seat support/security/collaboration work required |

These are revised candidate limits, not the allowances in the pasted conversation. Studio assumes 18 minutes/month support and $0.90 account-services reserve. Shared cost allocation is equal per paying workspace for simplicity; workload-weighted allocation should replace it when measured. All users still need access checks, storage limits and export limits.

Holding the same usage/support/scale assumptions, the following prices would be needed for specified operating margins. This solves for price including the 5% payment percentage and 2% refund reserve; it does not apply a simple markup to today's cost.

| Revised full-allowance offer | Price for 60% margin | Price for 70% margin |
| --- | ---: | ---: |
| Explorer, 1 assessment | $16.61 | $23.83 |
| Founder, 4 assessments | $19.33 | $27.74 |
| Studio, 12 assessments / 3 seats | $35.70 | $51.22 |

Formula: required price = non-price-dependent account cost / (1 - payment percentage - refund-reserve percentage - target margin). This supports testing Founder at $29 while showing why Explorer at $12 is less attractive. A price floor under a cost model is not proof of willingness to pay, and early pilot margins will be lower before shared costs are spread over enough accounts.

The **original** proposal included live scans. At full original allowance:

| Original plan | Assessments + scans | Price | Operating cost if scan costs $3 | If scan costs $10 |
| --- | --- | ---: | ---: | ---: |
| Explorer | 3 + 1 | $12 | $9.92 | $16.92 |
| Founder | 12 + 4 | $29 | $22.81 | $50.81 |
| Studio | 40 + 8 | $79 | $49.71 | $105.71 |

Scan costs are explicit sensitivity assumptions; no provider has quoted these amounts. A scan may have fixed license charges, missing evidence, large retrieval bills, analyst time or reuse restrictions. Do not sell included scans until cost, scope, rights and customer value are established. Reusable editorial research must be allocated once to shared costs, while user-specific scans must be charged to the job; do not count the same data purchase in both places.

## Stress tests that can change the decision

At 100 paying accounts, Founder full 4-assessment use:

| Change | Operating cost/account | Remaining from $29 |
| --- | ---: | ---: |
| $0.30 automated assessment baseline | $8.41 | $20.59 |
| $1 automated assessment | $11.21 | $17.79 |
| $3 automated assessment | $19.21 | $9.79 |
| Baseline + 15 minutes researcher work per private assessment at $12/hour | $20.41 | $8.59 |
| Baseline + 60 minutes researcher work per private assessment at $12/hour | $56.41 | -$27.41 |
| Baseline + 30 minutes support instead of 6 | $13.21 | $15.79 |
| Baseline + 100 active Free per paid instead of 10 | $12.91 | $16.09 |

Shared editorial effort also matters: at typical use, 60 research hours/month valued at $25/hour plus 6 minutes support valued at $25/hour gives **$22.43/account**, leaving **$6.57**. This is why human-reviewed shared library reports and unreviewed private AI assessments must be distinct offers.

For a 70% operating-margin target at 100 paying accounts, full 4-assessment use and all other baseline costs, the sustainable automated cost allowance is about **$0.3725 per assessment**. At a 60% target it is about **$1.0975**. These are pricing constraints under assumptions, not promises of measured margin. At 20 paying accounts the same 70% target is infeasible because shared costs are spread over too few customers.

## Practical break-even

Typical Founder use yields $25.07 cash contribution after direct costs and the Free burden. Against $100 shared cash/month, mathematical cash operating break-even is **4 paying accounts**. Including specified editorial/support labor, it is **12**. To leave another **$1,000/month** after those costs requires about **54 paying accounts**.

These are narrow operating break-even figures. They exclude product development, general founder admin/sales, acquisition, incorporation/legal review, unusual licenses, input taxes, FX and infrastructure step-ups. They must not be marketed as business profitability forecasts. See [Financial model](FINANCIAL_MODEL.md) for setup/runway allowances.

## Recommendation and measurement gate

1. Test $29 with 4 bounded assessments; retain manual workspace value between reports.
2. Do not include live scans or human review of private reports. Price bespoke work only after measuring it.
3. Defer $12 Explorer and $79 Studio until buyer demand and costs justify the extra complexity.
4. Before increasing limits, measure 30 representative Arabic/English jobs including failures and adversarial long inputs. Record actual billed tokens, tools, cache writes, retries, latency and total provider charges.
5. Review account costs by cohort, including active Free load, support minutes, actual editorial hours, refunds and renewal. Cost feasibility does not establish willingness to pay.

## Reproduce or change the assumptions

From the repository root:

~~~powershell
python docs/business/cost-model/calculate.py
python docs/business/cost-model/calculate.py --paying-accounts 20
python docs/business/cost-model/calculate.py --report-cost 1 --free-ratio 30
python docs/business/cost-model/calculate.py --hourly-labor 25 --research-hours 60
~~~

Inputs: [assumptions.json](cost-model/assumptions.json). Calculator: [calculate.py](cost-model/calculate.py). Reference output: [calculated tables](cost-model/COST_TABLES.md). The calculator is offline and does not spend API credits.
