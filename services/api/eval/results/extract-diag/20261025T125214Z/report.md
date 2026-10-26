# Model evaluation (DEMO fixtures)

Deterministic score = share of rule checks passed (mean over cases). Judge scores are 1-5 from blind graders; they are provisional until a native Arabic reviewer checks a sample.

## extract

| Model | Det. score | All checks pass | Errors | Avg cost/call | p50 / p90 latency | Avg output tokens |
| --- | --- | --- | --- | --- | --- | --- |
| gpt-6.1-sol | 90% | 1/2 | 0 | $0.0020 | 3.7s / 3.7s | 114 |

## Failed checks

- extract / E04_gulf_partial_negation / gpt-6.1-sol: negated (got true want false)

Candidate spend $0.004; judge spend $0.000.
