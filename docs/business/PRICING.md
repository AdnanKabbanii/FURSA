# Pricing and entitlements

**Status, 10 November 2026:** historical. The prices below are not for sale. Decision D30 dropped the paid platform. The same plan names still exist in the database as local quotas, changed with `fursa set-plan`. Nothing charges a card.

Prices were proposed tests, not a measured willingness to pay. Updated 2026-10-25. The [cost model](COST_PER_USER.md) was the arithmetic behind a $29 offer. It does not show that anyone would buy or renew.

## Launch offer

| Entitlement | Free | Founder — proposed $29/month |
| --- | --- | --- |
| Public summaries + complete samples | Yes; 2 real complete samples | Yes |
| Full reviewed pilot library | Samples only | Yes, within stated country/niche coverage |
| Active private projects | 1 | 3 |
| Manual assumptions, interview notes, experiment tracker, decision log | Yes | Yes |
| Completed bounded AI assessments | 0 | 4 per billing month |
| Dictation (speech to text in long text fields) | 10 minutes per billing month | 90 minutes per billing month |
| Seats | 1 | 1 |
| Project print/export and account data export | Yes, for user's accessible work | Yes |
| Live external market scans | No | No |
| Human research/review of each private assessment | No | No |
| Team collaboration, autonomous outreach | No | No |

Founder supports both “Find an opportunity” and “I have an idea.” The offer must clearly disclose the actual pilot library size and coverage; do not advertise three-country research or weekly new reports unless delivered. Initial editorial budget targets 4 new/revised reports a month; this is a capacity assumption, not a customer guarantee.

## What one assessment includes

One idea, one country and one buyer segment; permitted existing library records plus user-provided notes; a source-linked assessment of support and gaps, relevant alternatives when evidence exists, economics assumptions and one proposed validation experiment. No autonomous web/social scan.

Proposed technical scope: idea 50–2,000 characters, up to 10,000 characters of private research notes, retrieval up to 20 eligible observations and 10 eligible alternative profiles, fixed model/token budgets as defined by the pipeline. Bound selected text by token count as well as characters. If coverage is missing, an explicitly labeled research-gap report is a legitimate result; show this scope before purchase and job confirmation.

## Quota contract

- Reserve 1 assessment atomically when an eligible request is accepted. Only 1 assessment may be queued/running per workspace initially.
- Commit the unit when a valid complete assessment or clearly scoped completed gap report is saved. Failed/cancelled jobs release the reservation. Invalid schema, failed processing and system errors do not consume entitlement.
- Retries under the same job/idempotency key cannot consume another unit. Reopening, printing or switching between already generated languages does not consume a unit.
- An explicit new assessment after materially changed inputs consumes 1 unit. Manual notes and calculator edits do not.
- Reset on the provider's monthly billing-period boundary; expose exact start/end timestamps and user timezone. No calendar-month reset, rollover or automatic paid overage.
- Unused units expire at period end. Failed-job costs remain FURSA costs and are covered by internal budgets, never hidden customer charges.
- Library access is subject to source withdrawal and rights. Account data export does not confer rights to redistribute third-party material.

## Dictation contract (proposed 2026-10-26)

Allowance per workspace per billing month: Free 10 min, Explorer 30, Founder 90, Studio 240 (`plans.dictation_seconds_per_period`). Requires a verified email.

- Each session reserves up to 5 minutes before a provider token is issued; the browser stops at that limit.
- Finishing charges wall-clock time from token issue to finish, capped at the reservation, and releases the rest. The browser reports no durations, so it cannot under-report.
- A session never finished is charged its full reservation once it is 60 seconds past its window. A failed token request releases the reservation.
- Same period reset and no-rollover rules as assessments. At Nova-3 streaming list prices (about $0.005–0.009/min, check the Deepgram pricing page) a fully used Founder allowance costs under $1 a month.

## Storage and misuse limits

Proposed v1 is text-only evidence entry; no arbitrary files/transcript/audio/video upload. Dictation does not change this: audio streams from the browser to the speech provider and only the resulting text is saved, as typed text would be. Allow 100 manual evidence entries per active project, max 10,000 characters per entry, 10MB total text/metadata per workspace excluding shared library references, and 10 export requests/day. Keep 90-day audit metadata for completed jobs under the privacy policy. These limits need usability testing and server enforcement.

Use one-time email verification, action rate limits, per-workspace generation locks and an explicit service-abuse policy. Do not promise “unlimited” infrastructure or ban legitimate customers merely for using their published allowance. If a cost incident occurs, pause new jobs transparently and preserve work.

## Billing and cancellation

Use hosted checkout and a customer portal if an approved merchant provider supports the actual entity, product and bank. Paddle is a candidate, not a confirmed account. Do not assume direct Stripe onboarding is available for a Lebanese entity; see [source register](../research/SOURCE_REGISTER.md), S17–S19.

Entitlements come from verified provider events/reconciliation, not checkout redirects. Paid-through cancellation keeps paid access until that timestamp, then preserves work read-only and lets the user activate 1 Free project. Deletion follows a separate deliberate request and retention policy.

Publish clear recurring billing, total checkout amount, cancellation route, receipt, refund and support information before taking payments. Proposed pilot policy is an easy first-purchase refund request within 7 days, subject to provider and applicable mandatory rights; confirm the final policy with the actual merchant arrangement. Never copy a competitor's blanket nonrefund clause. Annual billing and prorated upgrades are deferred.

## Implementation status (2026-10-25)

The founder asked for all four plans to be implemented. Entitlements for Free, Explorer, Founder and Studio are live in the `plans` table and enforced server-side (active projects, assessments per period, seats, library flag). Payments are not connected: no plan is purchasable online, the public Plans page says so, and an operator assigns a plan with the audited `fursa set-plan` command. Quota periods are monthly from the plan start until a billing provider supplies real period boundaries. Studio seats work through owner-sent email invitations; collaboration features beyond shared project access are not built.

### AI idea starters (founder decision 2026-10-25)

"Help me find an opportunity" generates batches of 3 AI idea starters from the founder's profile and approved market context. Allowance per billing month: **Free 3, Explorer 10, Founder 20, Studio 40** batches. A batch counts only when at least one starter passes the checks; failed batches are released. Email verification is required. Measured cost is about $0.01 per batch (GPT-6 Luna plus a GPT-6.1 Sol check), so Free's allowance costs roughly $0.03 per active user per month. Starters are hypotheses, not research; they do not unlock the reviewed library.

## Future tiers, originally deferred

Explorer $12/month with 1 assessment and 1 active project is a modeled possibility; its low contribution can make acquisition/support unattractive. Studio $79/month with 12 assessments, 10 active projects and 3 seats is a modeled possibility requiring membership, collaboration and support implementation. Neither should appear as purchasable before it exists; both now exist as entitlements but are not purchasable (see Implementation status). No lifetime plan.

## Price testing

Start with real, clearly scoped $29 offers after samples. Test a limited founding cohort discount only with explicit duration and renewal price. Record accepted/declined offers, completed payments, activation, support and renewal by country; do not call a verbal “yes” a conversion.

After 2 paid cycles, compare $19/$29/$39 only if needed, without hidden billing differences or deceptive scarcity. If usage is naturally one-off, test a transparent bounded one-time decision pack separately instead of forcing a subscription. Exact future price and access period are unresolved.
