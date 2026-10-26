# Calculated cost tables

Assumptions as of 2026-10-25; modeled estimates, not measured invoices. USD per paying workspace/month.

Scenario: 100 paying workspaces; 10 active Free per paid; $0.30 per assessment; $12.00/hour labor; 14 editorial hours/month.

## Assessment token budget

| Stage | Input cost | Billed output cost | Total |
| --- | ---: | ---: | ---: |
| extract_classify | $0.00120 | $0.00100 | $0.00220 |
| synthesize | $0.04000 | $0.06000 | $0.10000 |
| check_support | $0.00100 | $0.00075 | $0.00175 |
| translate | $0.00060 | $0.00300 | $0.00360 |

AI after cache-write, retry and regional allowances: $0.16259. With embeddings and compute/retrieval: $0.20279; conservative all-in assessment budget: $0.30.

Output token counts include reasoning tokens. No cache-hit, Batch, or Flex saving is assumed.

## Revised candidate plans at full allowance

| Plan | Price | Assessments | Direct cash cost | Cost incl. free burden, fixed costs and operating labor | Remaining | Operating margin |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Explorer | $12.00 | 1 | $1.94 | $6.32 | $5.68 | 47.3% |
| Founder | $29.00 | 4 | $4.03 | $8.41 | $20.59 | 71.0% |
| Studio | $79.00 | 12 | $10.53 | $17.31 | $61.69 | 78.1% |

## Required price for target operating margin, revised full allowances

| Plan | Price at 60% margin | Price at 70% margin |
| --- | ---: | ---: |
| Explorer | $16.61 | $23.83 |
| Founder | $19.33 | $27.74 |
| Studio | $35.70 | $51.22 |

## Founder by scale, typical 2 assessments/month

| Paying accounts | Active Free | Cash operating cost/paid account | With editorial/support labor | Remaining/paid account |
| --- | ---: | ---: | ---: | ---: |
| 5 | 50 | $23.93 | $58.73 | -$29.73 |
| 20 | 200 | $8.93 | $18.53 | $10.47 |
| 50 | 500 | $5.93 | $10.49 | $18.51 |
| 100 | 1000 | $4.93 | $7.81 | $21.19 |
| 200 | 2000 | $4.43 | $6.47 | $22.53 |

## Original brief at full allowance, scan cost sensitivity

| Plan | Price | Total cost if scan costs $3 | Total cost if scan costs $10 |
| --- | ---: | ---: | ---: |
| Explorer | $12.00 | $9.92 | $16.92 |
| Founder | $29.00 | $22.81 | $50.81 |
| Studio | $79.00 | $49.71 | $105.71 |

## Founder full-allowance assessment sensitivity

| Cost per assessment | Total operating cost/account | Remaining/account |
| --- | ---: | ---: | ---: |
| $0.30 | $8.41 | $20.59 |
| $1.00 | $11.21 | $17.79 |
| $3.00 | $19.21 | $9.79 |

## Operating break-even, typical Founder usage

Cash-only break-even: 4 paying accounts.
Including modeled editorial/support labor: 12 paying accounts.
For another $1,000/month surplus after those costs: 54 paying accounts.

Excludes development/admin/sales labor, acquisition, incorporation, legal review, exceptional licenses, taxes, FX, payout charges and infrastructure step-ups. These are operating scenarios, not company-profit forecasts. Scan prices and reserve amounts are assumptions, not vendor quotations. The fixed budget must be re-priced when usage exceeds actual allowances.
