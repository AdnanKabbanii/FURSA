# AI model selection

**Prepared:** 2026-10-25, with measured results. Prices are from official rate cards read that day, before any account, discount or tax. They change. Recheck before a cost decision. Pipeline contract: [AI pipeline](AI_PIPELINE.md). Cost model: [cost per user](../business/COST_PER_USER.md).

## Candidates (standard API rates per 1M tokens)

| Model | API ID | Input | Cached input | Output | Batch | Context / max output | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Claude Haiku 5.5 | `claude-haiku-5-5` | $0.10 | not checked | $0.50 | 50% off | 1M / 128K | $0.50/$2.50 for prompts over 100K tokens |
| GPT-6 Luna | `gpt-6-luna` | $0.10 | $0.01 | $0.50 | $0.05 / $0.25 | 1.05M / 128K | 2x input, 1.5x output over 272K input; +10% regional residency |
| Claude Sonnet 5.5 | `claude-sonnet-5-5` | $2.00 | $0.20 | $10.00 | 50% off | 1M / 128K | Native document citations; fallbacks on refusal |
| GPT-6.1 Sol | `gpt-6.1-sol` | $2.00 | $0.10 | $10.00 | $1.00 / $5.00 | 1.05M / 128K | Cache writes $2.50; +10% regional residency |
| Claude Opus 5.5 | `claude-opus-5-5` | $4.00 | $0.20 | $20.00 | 50% off | 1M / 128K | Editorial drafting only (founder, low volume) |

Sources: [Anthropic pricing](https://docs.anthropic.com/en/docs/about-claude/pricing) (cached in the Claude API reference, 2026-10-06), [OpenAI pricing](https://developers.openai.com/api/docs/pricing), [GPT-6 Luna](https://developers.openai.com/api/docs/models/gpt-6-luna), [GPT-6.1 Sol](https://developers.openai.com/api/docs/models/gpt-6.1-sol). Neither provider states Arabic or Lebanese-dialect quality on these pages.

## What the comparison shows

List prices are identical in each tier: Haiku 5.5 = Luna, Sonnet 5.5 = Sol. Using the modeled assessment (extract 12K/2K, synthesize 20K/6K, check 10K/1.5K, translate 6K/6K tokens), both cheap+strong pairs cost **$0.1076 per assessment before caching, retries and uplifts**. OpenAI's cheaper cached input saves at most about $0.002 per assessment at these sizes. Price does not decide this.

What decides it:

1. **Arabic quality.** Lebanese dialect, Arabizi, negation, and keeping MSA output faithful to English claims. First measured below.
2. **Claim-support accuracy.** How often the checker catches a citation that does not support its claim.
3. **Schema reliability.** Both offer structured outputs. Claude's citations feature cannot be combined with structured outputs in one call, so the pipeline would use structured outputs plus our own claim-evidence IDs on either provider.
4. **Data handling.** Retention, regional processing and processor terms for Lebanese/Gulf users (D14).

## Measured results (2026-10-25, DEMO fixtures)

Harness: [services/api/eval](../../services/api/eval/README.md). 30 synthetic cases across the three bounded stages; full results in `services/api/eval/results/partial-20261025/report.md`. Extraction ran twice per model; synthesis and translation once (the run was halved to limit spend). Total spend $4.13: $1.59 on candidates, $2.54 on judging.

| Model | Extraction (24 runs) | Synthesis checks | Synthesis support (Opus / Sol judge) | Unsupported claims per draft (Opus / Sol) | Arabic (Opus / Sol) | Synthesis cost / call | Synthesis p50 latency |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Claude Haiku 5.5 | 24/24 | 12/12 | 4.00 / 3.83 | 0.83 / 1.67 | 3.67 / 3.83 | $0.0017 | 13.8 s |
| Claude Sonnet 5.5 | 24/24 | 12/12 | 4.75 / 4.17 | 0.25 / 1.25 | 4.00 / 4.08 | $0.0198 | 12.0 s |
| Claude Opus 5.5 | 23/24 | 10/12 | 4.25 / 4.50 | 0.00 / 0.42 | 4.33 / 4.67 | $0.0436 | 17.3 s |
| **GPT-6 Luna** | 22/24 | 11/12 | **4.75 / 4.92** | **0.00 / 0.08** | 4.42 / 4.92 | **$0.0008** | 13.2 s |
| GPT-6.1 Sol | 20/24 | 12/12 | 4.92 / 5.00 | 0.08 / 0.00 | 4.50 / 5.00 | $0.0131 | 24.6 s |

Translation: all five passed every deterministic check (6/6) and scored 4.5–5.0 for faithfulness and fluency; cost is negligible for all.

What the numbers mean:

- **Extraction is at ceiling for every model.** The few misses were on deliberately borderline cases: Luna read a paid accountant as "no problem" (E06); Sol marked "no problem with the software, but staff don't update stock" as negated (E04).
- **Synthesis separates the models.** Claude Haiku inverted an Arabizi negation ("ma 3ande moshkle", I have no problem, reported as a difficulty) and replaced Jounieh with Jiyeh. Both judges flagged both errors. That disqualifies it for synthesis.
- **GPT-6 Luna matched GPT-6.1 Sol on support and calibration at 1/16 of the cost**, and was twice as fast. Luna missed one expected contradiction (S10).
- **Claude Opus 5.5 left contradictions and unknowns empty on two contradictory-evidence cases** despite the instruction, at the highest price.
- **Judge bias check.** The Sol judge was harsher on Claude drafts than the Opus judge. But the Opus judge also ranked both GPT models at or above every Claude model on support, so the ranking does not rest on one provider grading itself.

Limits: 12 synthesis cases, one run each, synthetic evidence, LLM judges. No native Arabic reviewer has graded these yet, and no real interview data was used.

## Decision

Proposed (D18, updated): **GPT-6 Luna for extraction, synthesis and translation**, at low effort for extraction/translation and medium for synthesis. **GPT-6.1 Sol for the claim-support check stage** and for founder editorial drafting, where accuracy matters more than cost. Estimated automated cost per assessment from these runs: about $0.02–0.03 (Luna stages plus one Sol check), against the $0.30 budget. Do not reprice plans on this; DEMO fixture costs are a floor, so measure real assessments first (B14).

Implemented in `services/api/internal/assess` (`assess.Stages`). First end-to-end DEMO run: 3 calls (Luna, Sol, Luna), $0.0082, 32 s, no repair needed.

Keep the provider adapter. Claude Sonnet 5.5 passed every deterministic synthesis check and is the tested fallback if OpenAI is unavailable or its data terms fail the regional review (D14). Do not use Claude Haiku 5.5 for synthesis. Haiku remains fine for extraction.

Before launch:

1. A native Arabic reviewer blind-grades a sample of Luna and Sonnet drafts, especially the Arabizi cases.
2. Rerun on real, consented interview evidence once B02 exists.
3. Define the exact minimum for `insufficient` vs `partial` in [Methodology](../research/METHODOLOGY.md). All five models called one interview, and four interviews from one owner, "partial" under the current wording.

## Idea starters (2026-10-26)

Idea starters are judged on originality and fit, which the assessment fixtures do not measure, so they were compared separately on 5 DEMO founder profiles and read in full ([results](../../services/api/eval/results/ideas-ab-20261026.md)). Most of the quality gain came from rewriting the prompt and input; among models, GPT-6.1 Sol wrote the most original starters. Both Sol and Claude Sonnet 5.5 caught 12/12 planted problems with no false flags as checkers. Chosen: **GPT-6.1 Sol writes, Claude Sonnet 5.5 checks**, each the other's fallback: about $0.04 and 45 s per batch, with a cross-provider check.

## Self-hosting models

Not for the pilot. A single GPU server costs roughly $700–1,500 a month. At the measured $0.02–0.03 per assessment, that breaks even only around 25,000–75,000 assessments a month, before operations work and with weaker Arabic quality from open-weight models. The plan's pilot is 20 paying founders × up to 4 assessments.

Revisit when one of these is true: sustained volume above about 50,000 assessments a month; a data-residency requirement no API provider meets; or a measured need for local embeddings (a small multilingual embedding model runs on CPU and is the cheapest first step).
