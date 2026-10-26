# Model evaluation (DEMO fixtures)

Deterministic score = share of rule checks passed (mean over cases). Judge scores are 1-5 from blind graders; they are provisional until a native Arabic reviewer checks a sample.

## extract

| Model | Det. score | All checks pass | Errors | Avg cost/call | p50 / p90 latency | Avg output tokens |
| --- | --- | --- | --- | --- | --- | --- |
| claude-haiku-5-5 | 100% | 1/1 | 0 | $0.0002 | 3.4s / 3.4s | 87 |
| gpt-6-luna | 100% | 1/1 | 0 | $0.0001 | 2.8s / 2.8s | 63 |

## synth

| Model | Det. score | All checks pass | Errors | Avg cost/call | p50 / p90 latency | Avg output tokens | support (Opus / Sol) | calibration (Opus / Sol) | experiment (Opus / Sol) | arabic (Opus / Sol) | unsupported_claims (Opus / Sol) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| claude-haiku-5-5 | 100% | 1/1 | 0 | $0.0021 | 19.6s / 19.6s | 3734 | 4.00 / 4.00 | 5.00 / 4.00 | 5.00 / 4.00 | 4.00 / 4.00 | 0.00 / 2.00 |
| gpt-6-luna | 100% | 1/1 | 0 | $0.0007 | 14.3s / 14.3s | 1321 | 5.00 / 5.00 | 5.00 / 5.00 | 4.00 / 4.00 | 5.00 / 5.00 | 0.00 / 0.00 |

## translate

| Model | Det. score | All checks pass | Errors | Avg cost/call | p50 / p90 latency | Avg output tokens | faithfulness (Opus / Sol) | fluency (Opus / Sol) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| claude-haiku-5-5 | 100% | 1/1 | 0 | $0.0001 | 2.4s / 2.4s | 123 | 5.00 / 5.00 | 5.00 / 5.00 |
| gpt-6-luna | 100% | 1/1 | 0 | $0.0001 | 1.6s / 1.6s | 68 | 5.00 / 5.00 | 5.00 / 5.00 |

## Failed checks


Candidate spend $0.00; judge spend $0.09.
