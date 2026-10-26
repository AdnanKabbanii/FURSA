# Model evaluation (DEMO fixtures)

Deterministic score = share of rule checks passed (mean over cases). Judge scores are 1-5 from blind graders; they are provisional until a native Arabic reviewer checks a sample.

## extract

| Model | Det. score | All checks pass | Errors | Avg cost/call | p50 / p90 latency | Avg output tokens |
| --- | --- | --- | --- | --- | --- | --- |
| gpt-6-luna | 80% | 0/1 | 0 | $0.0001 | 5.4s / 5.4s | 179 |

## Failed checks

- extract / E06_dialect_not_residence / gpt-6-luna: problem_present (got false want true)

Candidate spend $0.000; judge spend $0.000.
