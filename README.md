# FURSA

I'm releasing this under the MIT licence. It was meant to be a paid product for founders working in Arabic, Lebanon first, then a look at Saudi Arabia and the UAE. I don't think that business works. A monthly fee for an occasional research job is a bad fit, and the test that actually matters (talk to buyers, at a price you wrote down beforehand) does not need a platform. The notes from that plan are still in `docs/business/`. They are notes.

What runs is a local workspace in Arabic and English. You keep an idea, the evidence, a small test, and the decision. The public pages show market context from the World Bank, ILOSTAT, OpenStreetMap and UNESCO UIS for Lebanon, Saudi Arabia and the UAE, plus Wikipedia page views per language. Those numbers describe a country. They are not proof anyone will pay you. The interface says that too.

The name is a working name. Other products are already called FORSA. I have not filed a trademark.

## What is in the repo

`services/api` is a Go binary. Accounts, private workspaces, projects, evidence, assumptions, experiments, decisions, and the two-week test: you write down "K of N pay" before you start, track who you contacted, and decide on the last day.

The AI parts need `OPENAI_API_KEY` or `ANTHROPIC_API_KEY`: idea starters fitted to your profile and the market figures, and an assessment that reads back your own evidence. With both keys, one provider writes and the other checks. Without a key, those stay off. Dictation needs `DEEPGRAM_API_KEY`; audio goes from the browser to Deepgram and never through the API.

`apps/web` is a Next.js app. `/ar` and `/en`, market pages, sources, methodology, privacy, terms, and the signed-in workspace.

Plan names (Free, Explorer, Founder, Studio) are quotas in Postgres. A new workspace is Free. `fursa set-plan` changes it. There is no checkout. I'm not adding one.

Not built, and not on the list: payments, a real email sender, a reviewed report library, export and deletion, hosting.

## Run it

You need Go 1.27 (the toolchain fetches 1.27.3) and Node.js 22.23.4+ or 24.22.1+. pnpm is pinned in `apps/web/package.json` (`pnpm@11.18.0`).

API, from `services/api`:

```bash
go build -o bin/fursa ./cmd/fursa
```

PowerShell:

```powershell
$env:FURSA_EMBEDDED_PG = "1"
.\bin\fursa.exe dev
```

bash:

```bash
FURSA_EMBEDDED_PG=1 ./bin/fursa dev
```

That downloads a local Postgres into `.data/pg` on first run, applies migrations, ingests the approved sources if the database is empty, and listens on `:8080`. If you already have Postgres, set `DATABASE_URL` and leave the embedded flag unset. See `services/api/.env.example`.

Web, from `apps/web`:

```bash
pnpm install
pnpm dev
```

Open http://localhost:3000. In development, mail is not sent. The API keeps it at `GET /api/v1/dev/mail?to=you@example.com`.

`go test ./...` in `services/api` runs the tests. Some of them start another embedded Postgres.

## Docs

`PROJECT_CONTEXT.md` is the short history. `docs/product/PRD.md` is the product as it was specified. `docs/research/METHODOLOGY.md` is still the rule for what the software is allowed to claim. In those files, verified means a source was actually checked. Hypothesis means untested. Demo means synthetic. `docs/examples/MAYA_CASE.md` is a made-up walkthrough. It is not a customer.

If a document and the code disagree, trust the code. Decision D30 in `docs/delivery/DECISIONS_RISKS.md` is the one that retired the company plan.

## Licence

[MIT](LICENSE) for the code and the original writing in this repository.

Collected data is not included in that grant. OpenStreetMap is ODbL, UNESCO UIS figures are CC BY-SA, World Bank and ILOSTAT series in use are CC BY 4.0, Wikimedia pageviews are CC0. Attribution is in [NOTICE](NOTICE). IBM Plex Sans Arabic (the UI font) is SIL OFL 1.1 and is not vendored here.

The web `package.json` has `"private": true` so the app is not published to npm. The licence is still MIT.

Don't commit `.env` files, interview notes, or anyone's contact details.

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md). [Security](SECURITY.md) if you find an access bug. [Code of conduct](CODE_OF_CONDUCT.md) for the usual community rules.
