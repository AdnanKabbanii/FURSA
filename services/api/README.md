# FURSA API (Go)

One binary for the HTTP API and data ingestion. The licence is MIT, at the repository root. It does not cover data this process downloads. See [NOTICE](../../NOTICE). Requires Go 1.27+.

```bash
go build -o bin/fursa ./cmd/fursa
```

## Local development without Docker

`FURSA_EMBEDDED_PG=1` starts a local Postgres under `.data/pg` (development only; the binaries download once).

```bash
FURSA_EMBEDDED_PG=1 ./bin/fursa dev
```

`dev` applies migrations, ingests approved sources if nothing has been collected yet, and serves on `:8080`. With your own Postgres, set `DATABASE_URL` instead.

## Commands

| Command | Does |
| --- | --- |
| `fursa migrate` | Apply `internal/db/migrations/*.sql` in order |
| `fursa ingest [source ids]` | Collect sources whose `source_permissions.status` is `approved` for `market_context`; every run is recorded in `ingest_runs` |
| `fursa serve` | Serve `/healthz` and `/api/v1/{coverage,sources,markets/{country}/context}` |
| `fursa worker` | Run the assessment job worker on its own (production); `serve` runs it in-process in development |
| `fursa set-plan -email owner@x -plan founder` | Assign `free`, `explorer`, `founder` or `studio` to the workspace that email owns. Local quota only. There is no billing, and none is planned |
| `fursa assess -in input.json [-out result.json]` | Run one bounded AI assessment (spends credits). Operator tool until accounts and quota exist; there is no public endpoint that calls models |

## Accounts and workspace API

Auth routes under `/api/v1/auth/`: `signup`, `login`, `logout`, `verify-email`, `resend-verification`, `password/forgot`, `password/reset`, `password/change`, `sessions` (list, `DELETE {id}`, `revoke-others`). Workspace routes: `me`, `plans`, `projects` (+ `archive`, `resume`), `projects/{id}/{evidence,assumptions,experiments,decisions,assessments}`, `jobs/{id}` (+ `cancel`), `assessments/{id}`, `workspace/members`, `workspace/invites`, `invites/accept`. Design: [Architecture](../../docs/engineering/ARCHITECTURE.md#authentication-and-access-implemented).

In development, emails are not sent: they are logged and readable at `GET /api/v1/dev/mail?to=<email>`. Outside development the API refuses to start until an email provider is added.

## AI assessment pipeline

`internal/assess` implements the stages in [AI pipeline](../../docs/engineering/AI_PIPELINE.md). Models per stage are set in one table, `assess.Stages`, following [AI model selection](../../docs/engineering/AI_MODEL_SELECTION.md):

| Stage | Model | Fallback on provider failure |
| --- | --- | --- |
| Synthesize (Arabic draft) | GPT-6 Luna, medium effort | Claude Sonnet 5.5 |
| Check claim support | GPT-6.1 Sol, medium effort | Claude Sonnet 5.5 |
| Translate to English | GPT-6 Luna, low effort | Claude Haiku 5.5 |
| Extract (raw note) | GPT-6 Luna, low effort | Claude Haiku 5.5 |

Each run: synthesize → deterministic validation + model support check → at most one repair → claims still unsupported are removed → translate. A summary that stays unsupported fails the run rather than being shown. Limits: $1 cost ceiling, 5-minute deadline. Every call, including failed attempts, is written to `usage_ledger` (tokens and cost only, never text). Input format: `eval/inputs/demo_salon_booking.json` (DEMO). Keys come from `OPENAI_API_KEY` / `ANTHROPIC_API_KEY`, or `.env.local` in development.

## Adding a data source

1. Add a `source_permissions` row in a new migration with status `reviewing`.
2. Read the provider's terms and record licence, audiences, AI processing, attribution, conditions and an expiry. Only then set `approved`. Rights rules: [Data access](../../docs/research/DATA_SOURCES.md).
3. Implement `sources.Connector` and register it in `sources.All()`.

Context data must use `signal_class` `context` or `supply`. There is deliberately no `demand` class.

## Tests

```bash
go test ./...
```

Integration tests start a throwaway embedded Postgres per package, or use `FURSA_TEST_DATABASE_URL`.

## Environment

See `.env.example`.
