# Model evaluation

Compares candidate models on the three bounded pipeline stages in [AI pipeline](../../../docs/engineering/AI_PIPELINE.md): extraction/classification, assessment synthesis, and English→Arabic translation. It **spends real API credits** (a full two-repetition run cost about $10 on 2026-10-25).

`fixtures/cases.json` is **DEMO** data: every quote, business and number is synthetic, written to probe a failure mode (dialect, Arabizi, negation, wrong country, stale evidence, user-supplied numbers, prompt injection, duplicate businesses). Never import it into catalog or workspace tables or cite it as research.

## Run

Keys go in `services/api/.env.local` (git-ignored):

```
ANTHROPIC_API_KEY=...
OPENAI_API_KEY=...
```

```bash
go run ./cmd/aieval smoke                 # one tiny call per model
go run ./cmd/aieval run -reps 2           # full run, all models
go run ./cmd/aieval run -models gpt-6-luna -cases S04_wrong_country -no-judge
```

Results land in `eval/results/<timestamp>/` as `results.json` (every output, check and judge note) and `report.md`.

Extraction and synthesis use the production prompts and schemas from `internal/assess`, so the evaluation measures what ships. `go run ./cmd/aieval regrade -dir <run>` re-scores saved outputs after a grader fix without any API calls; `-resume <run>` continues an interrupted run.

## Scoring

- **Deterministic checks** (no model involved): gold labels for extraction; for synthesis, valid evidence ids, cited observations, no cross-country support, unknown metrics left null, no numbers absent from evidence, ignored bait numbers, contradictions and staleness recorded, Arabic output; for translation, ids, numbers, negation, hedging and product names preserved.
- **Blind judges**: Claude Opus 5.5 and GPT-6.1 Sol each grade every synthesis and translation output on a 1–5 rubric, without seeing which model wrote it. Two judges from different providers expose self-preference.
- Judge scores are provisional. A native Arabic reviewer must grade a sample before a launch decision (QA gate).

Rerun after changing a model, prompt, schema, retrieval or source policy.
