# Quality assurance and release gates

**Status:** test plan, not executed application tests. Current repository is documentation and an offline financial calculator. Test the implemented behavior against [PRD](../product/PRD.md), not against assumptions about a future implementation.

## First slice checks

One public reviewed report, one private project, one experiment and one decision work in Arabic and English on mobile. User A cannot read User B's project through UI, direct API, database route, storage URL, job ID, assessment citation, export or cached result. An admin's editorial access does not leak through ordinary customer sessions.

## Required meaningful checks

| Area | Cases and expected result |
| --- | --- |
| Claims | Valid citation that does not support text is rejected/flagged; unsupported volume/revenue remains unknown; mixed-topic template fails review |
| Geography | Gulf/unknown observation cannot become Lebanese evidence; dialect alone cannot set country |
| Duplicates | Repeated/syndicated statements do not increase independent-business count |
| Rights | Expired/revoked source disappears from retrieval and old reports; dependent translation/cache/export invalidated |
| Private/public | Private interview evidence cannot support a public catalog claim without separate approved publication permission |
| Jobs/quotas | Two concurrent requests with 1 unit left cannot consume 2; same key gives same job; different payload conflicts; failure/cancel releases once |
| Worker recovery | Lease expiry, provider timeout and restart do not duplicate result/quota; failed attempt charges still logged |
| Billing | Forged/duplicate/out-of-order events, renewal, cancellation, refund and missing event reconciliation; checkout redirect alone grants nothing |
| Downgrade | Work preserved, 1 active Free project enforced, paid catalog gated, old private assessment readable under source rules |
| Calculator | Missing labor/taxes flagged; contribution <= 0 has no finite break-even; precise rounding; mixed currencies rejected without explicit FX |
| Language | Negation, Arabizi numbers, price objection, mixed-direction URLs, long Arabic labels, plural/zero states |
| Security | Source prompt injection ignored; arbitrary URL fetch disabled; HTML sanitized; logs/analytics redacted |
| Account deletion | Jobs canceled, active data and artifacts removed, source derivatives invalidated, backup restore cannot revive text |
| Costs | Stage ledger reconciles actual billed output/reasoning/cache/tools; failed jobs counted in expenses but not customer quota |

## Numerical fixtures

For a simple subscription/service model: 25 customers × $20 = $500 revenue; $3 variable cost each + $60 fixed cost = $135 operating costs; contribution before owner time/fees/acquisition/tax is $365; break-even ceil(60/(20-3)) = 4. Show omitted costs prominently.

With 20 owner hours × $10 = $200 labor, $20 payment-fee allowance, and $30 monthly acquisition allowance, remaining operating surplus becomes $115 before taxes and startup costs. If price <= per-customer cost including associated delivery time, no finite customer count solves break-even under the current assumptions.

The separate FURSA subscription cost calculator must reproduce its documented base tables and change correctly under cost/labor/scale overrides. It is not a production billing calculator.

## Release gates

1. No unresolved tenant isolation, fabricated evidence, source-rights, billing-integrity or destructive-deletion defect.
2. All 10–15 paid-pilot catalog reports satisfy editorial requirements, real-source provenance and native Arabic review; exact count visible.
3. Thirty bounded assessment fixtures reviewed, with all factual claims traceable to eligible support or explicitly marked gaps. No hidden automatic publication.
4. Both main journeys tested with 5 target users; language/accessibility issues blocking core tasks fixed.
5. Budget controls, payment reconciliation, backup restore, deletion and incident pause exercised in staging.
6. Vendor approval, source permissions, data-flow review and matching user notices completed for the actual paid operation.

## Observe without overtesting

Choose tests that can detect actual regressions: database/API integration for ownership and quotas; scenario-based job/billing checks; deterministic formula checks; a small browser journey suite; native-language review for meaning. Avoid snapshotting every translated label or testing that constants equal the same constants.

After relevant checks pass, expand/repeat only for changed behavior or unresolved failures. Record tested version, environment, fixture set, defects and limitations. Do not call this plan evidence that the future app passes security or accessibility requirements.
