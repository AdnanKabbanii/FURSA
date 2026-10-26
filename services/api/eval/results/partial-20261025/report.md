# Model evaluation (DEMO fixtures)

Deterministic score = share of rule checks passed (mean over cases). Judge scores are 1-5 from blind graders; they are provisional until a native Arabic reviewer checks a sample.

## extract

| Model | Det. score | All checks pass | Errors | Avg cost/call | p50 / p90 latency | Avg output tokens |
| --- | --- | --- | --- | --- | --- | --- |
| claude-haiku-5-5 | 100% | 24/24 | 0 | $0.0002 | 1.7s / 1.9s | 0 |
| claude-sonnet-5-5 | 100% | 24/24 | 0 | $0.0037 | 2.1s / 4.0s | 0 |
| claude-opus-5-5 | 99% | 23/24 | 0 | $0.0068 | 2.7s / 3.3s | 0 |
| gpt-6-luna | 98% | 22/24 | 0 | $0.0001 | 2.2s / 2.8s | 0 |
| gpt-6.1-sol | 97% | 20/24 | 0 | $0.0018 | 3.0s / 4.2s | 0 |

## synth

| Model | Det. score | All checks pass | Errors | Avg cost/call | p50 / p90 latency | Avg output tokens | support (Opus / Sol) | calibration (Opus / Sol) | experiment (Opus / Sol) | arabic (Opus / Sol) | unsupported_claims (Opus / Sol) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| claude-haiku-5-5 | 100% | 12/12 | 0 | $0.0017 | 13.8s / 17.5s | 2989 | 4.00 / 3.83 | 4.08 / 3.83 | 3.50 / 3.33 | 3.67 / 3.83 | 0.83 / 1.67 |
| claude-sonnet-5-5 | 100% | 12/12 | 0 | $0.0198 | 12.0s / 15.0s | 1565 | 4.75 / 4.17 | 4.50 / 4.25 | 4.08 / 3.75 | 4.00 / 4.08 | 0.25 / 1.25 |
| claude-opus-5-5 | 98% | 10/12 | 0 | $0.0436 | 17.3s / 20.7s | 1768 | 4.25 / 4.50 | 4.25 / 4.17 | 3.75 / 3.50 | 4.33 / 4.67 | 0.00 / 0.42 |
| gpt-6-luna | 99% | 11/12 | 0 | $0.0008 | 13.2s / 14.9s | 1439 | 4.75 / 4.92 | 4.67 / 4.83 | 3.75 / 4.00 | 4.42 / 4.92 | 0.00 / 0.08 |
| gpt-6.1-sol | 100% | 12/12 | 0 | $0.0131 | 24.6s / 27.2s | 1169 | 4.92 / 5.00 | 4.67 / 5.00 | 3.83 / 4.42 | 4.50 / 5.00 | 0.08 / 0.00 |

## translate

| Model | Det. score | All checks pass | Errors | Avg cost/call | p50 / p90 latency | Avg output tokens | faithfulness (Opus / Sol) | fluency (Opus / Sol) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| claude-haiku-5-5 | 100% | 6/6 | 0 | $0.0001 | 1.3s / 1.6s | 94 | 4.50 / 5.00 | 4.50 / 4.83 |
| claude-sonnet-5-5 | 100% | 6/6 | 0 | $0.0019 | 1.4s / 1.9s | 95 | 4.67 / 5.00 | 4.83 / 4.83 |
| claude-opus-5-5 | 100% | 6/6 | 0 | $0.0038 | 1.9s / 2.3s | 94 | 4.83 / 4.50 | 4.83 / 4.83 |
| gpt-6-luna | 100% | 6/6 | 0 | $0.0000 | 1.2s / 1.4s | 53 | 5.00 / 4.50 | 4.83 / 4.83 |
| gpt-6.1-sol | 100% | 6/6 | 0 | $0.0009 | 2.1s / 2.6s | 54 | 4.67 / 4.50 | 4.83 / 5.00 |

## Failed checks

- synth / S05_contradictory / claude-opus-5-5: contradictions_recorded ()
- synth / S10_saudi_discovery / gpt-6-luna: contradictions_recorded ()
- synth / S11_arabizi_negations / claude-opus-5-5: contradictions_recorded ()

Candidate spend $1.289; judge spend $2.541.
