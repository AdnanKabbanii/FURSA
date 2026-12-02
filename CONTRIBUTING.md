# Contributing

The code is MIT. If you want to change it, start from what `services/api` and `apps/web` actually do. A lot of `docs/` describes a company that is not being built. Decision D30 in `docs/delivery/DECISIONS_RISKS.md` is the current call.

## Bugs

Say what you ran, what you expected, and what the screen or the API returned. Include the locale (`/ar` or `/en`). If a page breaks in RTL, that is a bug.

Do not put API keys, session cookies, or someone else's workspace data in an issue.

## Changes that fit

Fixes, clearer source attribution, tests that catch a real failure, and docs that match the code.

Arabic and English both ship. If you change a string in `apps/web/src/i18n/`, change both dictionaries. Machine-translated Arabic that a reader would stumble on is worse than leaving a TODO.

## Changes that don't

Payments, a hosted price list, scraping social networks, or treating model output as market evidence. The evidence rules in `docs/research/METHODOLOGY.md` still apply to anything the app states as fact. Unknown numbers stay unknown.

Icons come from Phosphor, through `apps/web/src/components/icon.tsx`. Don't add another icon set.

## Dev setup

Same commands as the [README](README.md). From `services/api`, `go test ./...`. From `apps/web`, `pnpm lint`.

The Go module path is `github.com/fursa/fursa/services/api`. That path is a name. It does not mean a GitHub organisation exists.
