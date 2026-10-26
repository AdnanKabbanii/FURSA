# User journeys and screen specification

**Status:** proposed v1. Requirements: [PRD](PRD.md). Entitlements: [Pricing](../business/PRICING.md).

## Information architecture

~~~text
Public: Home / Samples / Methodology / Coverage / Pricing
Account: Onboarding / Discover / Report / Projects / Project detail
Project tabs: Overview / Evidence / Economics / Experiments / Decision
Account: Usage / Billing / Export & deletion / Language
Admin: Evidence inbox / Review queue / Published reports / Source removals
~~~

Suggested localized routes: /ar and /en; project and report identifiers remain stable when locale changes. Canonical report content has one version identity with separately reviewed translations.

## Journey A: find a business

1. Read a real public sample, see what is known and unknown, choose Arabic or English.
2. Create an account using email sign-in. Choose “Find an opportunity.” Complete the short profile or skip optional fields.
3. See up to 3 suggested starting points with an explanation: country match, capital assumptions and relevant skills. These are transparent filters, not calibrated predictions.
4. Read a report. The first screen shows the problem, intended buyer, evidence status, review date and cheapest useful next test.
5. Choose “Start a project.” A snapshot reference preserves the report version and imports proposed assumptions; assumptions remain untested.
6. Define an experiment, record results and save a proceed/revise/stop/investigate decision.

## Journey B: assess an existing idea

1. Choose “I already have an idea.” Enter idea, intended buyer and country. Optionally add private notes that the user has the right to process.
2. Create a private project before AI processing. Free users can use the manual workspace. Founder sees remaining assessment allowance and scope: approved existing evidence, no live market scan, AI-assisted output.
3. Submit with an idempotency key. Show queued/running; navigating away does not cancel or duplicate the job.
4. Open the assessment. Clearly distinguish supported findings, user assumptions and research gaps. A citation opens an allowed source card, not another tenant's transcript.
5. Choose the riskiest assumption and set a measurable validation test. Reopening and printing the completed report do not spend quota.

## Screen content

| Screen | Main content | Primary action |
| --- | --- | --- |
| Home | Outcome promise, sample, coverage, how evidence works | Read a sample |
| Onboarding | Goal and six short inputs | Show opportunities / Create project |
| Discover | Filters, explicit local coverage, fit reasons | Read report |
| Report | Problem, evidence, alternatives, economics assumptions, experiment | Start project |
| Project overview | Buyer, target country, riskiest assumption, current evidence status | Plan next test |
| Evidence | Permitted source, observation date, privacy, support/contradiction | Add manual evidence |
| Economics | Editable assumptions, owner labor, break-even, missing costs | Save scenario |
| Experiments | Hypothesis, threshold, recruitment, dates and results | Start / Record results |
| Decision | Proceed/revise/stop/investigate, rationale, remaining unknowns | Save decision |
| Usage/billing | Allowance, next reset timestamp, plan, cancellation link | Manage subscription |

## Access and downgrade behavior

Guests see summaries and 2 complete real samples. Free users have 1 active project and manual tools. Founder has the full reviewed pilot library, 3 active projects, 4 completed assessments per billing month, and private print/export. Account export and deletion are available on every plan.

At a downgrade, preserve existing private projects and reports read-only; let the user choose at most 1 active project for Free. Archived projects remain readable and exportable within retention rules. Creating or resuming a project must enforce the active-project cap. Never silently delete work to satisfy a quota.

## Empty, error and trust states

| Condition | Required response |
| --- | --- |
| No country coverage | State coverage is missing; suggest a private research plan; do not substitute another country without disclosure |
| No supporting evidence | “Insufficient evidence” plus the specific questions to investigate |
| Old or removed source | Stale/withdrawn badge, affected claim warning and replacement status |
| Quota exhausted | Show reset date and saved work; manual project use remains available |
| Provider timeout | Safe retry with same job identity, no double charge, useful support reference |
| User cancels job | Cancel before completion; release reservation; disclose if completion already committed |
| Payment pending/failed | Await verified billing state; never unlock solely from checkout redirect |
| Missing economics cost | Show partial operating contribution and missing input; no “net profit” label |
| User uploads third-party private notes | Rights/privacy acknowledgement and private default; no automatic library sharing |
| Unsupported report translation | Original language plus explicit translation-unavailable state |

## Prototype test

With 5 Lebanese target users, ask them to find the evidence behind a claim, identify what is uncertain, set a pilot threshold and explain whether the calculator includes their time. Observe task completion without coaching. Fix confusing evidence labels before adding automation. Track language preference separately from country.

No recruitment, email, survey distribution, social replies or customer contact is sent automatically by this flow. Users conduct their experiments and manually record results in v1.
