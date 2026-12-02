# Product requirements

**Version:** 0.1, 2026-10-25. **Status, 10 November 2026:** specification from the product plan. D30 released the code under MIT and dropped the paid offer. Where this file and the code disagree, the code is what runs. Constraints are in [Project context](../../PROJECT_CONTEXT.md).

## Problem and desired outcome

Arabic-speaking founders can gather generic business ideas cheaply. Their harder task is deciding whether a particular customer problem is real in their market and what to test before investing. FURSA packages traceable local research and a structured testing workflow.

The initial customer is a self-directed Lebanese founder exploring a small B2B service or software business. They have limited capital and can personally reach prospective buyers. Saudi and UAE discovery tests whether this segment, language, workflow and pricing transfer; it is a separate research cohort.

The primary job: “Given my country, resources and idea, help me identify the riskiest assumption and run a test that supports a decision.” Success is a documented decision supported by new evidence, not time spent browsing.

## MVP boundaries

| Include in v1 | Defer |
| --- | --- |
| Arabic/English, mobile web, explicit country coverage | Native apps, 22-country coverage |
| 10–15 reviewed reports in one niche | Hundreds of generated opportunities |
| Basic filters and transparent fit explanations | Learned recommendations and opaque rankings |
| “Find an idea” and “Assess my idea” entrances | Autonomous company formation or MVP building |
| Source cards, limitations, reviewed date, corrections | Global revenue directory and investment predictions |
| Projects, assumptions, interview notes, experiments, decisions | Team seats, client portals, hosted survey builder |
| Bounded assessment using approved shared + private evidence | On-demand social listening and arbitrary URL crawling |
| Editable unit economics; original-currency inputs | Live financial feeds and permit-price databases |
| Print/export with evidence and demo labels | Branded client decks |
| Free/Founder entitlements, editorial tools | Unlimited/lifetime plans and live market scans |

The working niche is order-management/admin problems among small service and social-commerce operators. Final selection follows discovery. FURSA is the research product; it does not itself become the order-management app featured in an opportunity.

## Functional requirements

| ID | Requirement and acceptance |
| --- | --- |
| P01 | Guest can read methodology and 2 real complete sample reports without an account; no fake report is presented as real. |
| P02 | Onboarding asks goal, target country, budget band/currency, skills, weekly time and preferred category. All are editable; optional questions can be skipped. Phone, ID and bank access are unnecessary. |
| P03 | Discovery filters country, category, capital and skills. Missing fit data says unknown; hard mismatches are explained. Zero results offers a private project, not foreign findings relabeled as local. |
| P03a | "Help me find an opportunity" offers AI idea starters: the founder saves a short profile (country, budget band, skills, weekly hours, goal, interests) and receives 3 starters, each labelled "Hypothesis, not validated", citing only approved market figures, listing unknowns, the riskiest assumption and a first cheap test with a pre-set threshold. Adopting a starter creates a private project with those assumptions untested and the test planned. Reviewed library reports, once published, rank above starters. |
| P04 | Each published report distinguishes observation, inference and hypothesis, with evidence dates, country basis, alternatives, uncertainty, next experiment and reviewer/version. Unsupported numbers are absent. |
| P05 | User opens an opportunity or enters a 50–2,000 character idea, buyer description and target country to create a private project. A hypothesis-only project is allowed. |
| P06 | Founder may request an assessment after scope and quota confirmation. It is an asynchronous, bounded job with status, retry policy and a research-gap outcome. It does not promise fresh external research. |
| P07 | Projects hold assumptions, user-provided evidence, manual interview summaries, experiment thresholds and results. Private evidence is never automatically shared. |
| P08 | Calculator supports subscription/service economics, explicit owner labor, acquisition assumptions, one-time costs and downside/base/upside scenarios. Missing costs prevent a net-profit claim. |
| P09 | Founder records proceed/revise/stop/investigate with rationale, dated evidence and next review. Stopping is an accepted successful outcome. |
| P09a | Two-week test loop. Starting a starter (or the next belief after "proceed") opens a running 14-day test: the plan as a checklist, the pre-set target read as "K of N pay", the first message, and a scoreboard of the people contacted (labels only, never phone numbers or emails) with stages contacted, replied, interested, paid or deposit, said no. Conversation notes, typed or dictated, are saved as private evidence on the project. The tracker shows the day, honest pace and when the target is reached or out of reach. Decision day compares the result with the target and records proceed, revise, stop or "not sure yet" with the founder's reason; it completes the test and marks the tested assumption supported, contradicted or unclear. Then: "proceed" offers the next untested high-risk assumption as the next test; "revise" and "stop" lead to new starters that receive the founder's recent decisions and reasons as lessons. A Today view lists running tests with their next step and this week's real actions, and decision day can be added to the founder's own calendar. |
| P10 | User can print/export their own workspace, see quota usage, manage subscription, request correction, export data and delete account. Source restrictions may require redaction in export. |
| P11 | Admin can enter evidence, review claim support, inspect source rights, publish, supersede, mark stale and withdraw reports. Publishing is audited and distinct from ordinary customer permissions. |

## Research and report types

**Curated opportunity:** reviewed editorial analysis meeting the [publication policy](../research/METHODOLOGY.md). It is available according to plan access.

**Private assessment:** AI-assisted analysis of approved evidence plus a user's private inputs. Mark unreviewed; every factual market claim needs allowed supporting evidence. No evidence produces a useful gap report and experiment plan, not a fabricated demand analysis.

**Demo:** synthetic example with persistent labels in every view and export; excluded from public library counts and real metrics.

## Nonfunctional requirements

- Private workspace isolation is a release gate; no cross-user result leakage through jobs or caches.
- Usable at 360 CSS px, keyboard operable, sensible focus order, Arabic screen-reader labels, visible contrast and accessible error messages.
- First report opens without completing a long profile. Test comprehension with 5 people before adding screens.
- Target common library page loading under 3 seconds on a throttled mid-range mobile test. This is an internal target, not a published service guarantee.
- Assessment target under 3 minutes for the bounded scope; hard timeout 5 minutes, visible failure, and no quota charge on system failure.
- Sources can be invalidated and all derived artifacts identified. Reports show stale or withdrawn status immediately at read time.
- Money, dates, country and uncertainty labels survive switching language and export.

## Pilot success and decision gate

Use raw counts as well as rates. For a cohort of 10 activated pilot founders: at least 6 identify a concrete assumption to test, at least 4 complete an external validation action within 14 days, at least 3 record a reasoned decision, and at least 3 accept a real paid continuation offer when payments are available. These are internal experiment thresholds, not predicted conversion or industry standards.

For 20 paying founders, measure renewals and cancellations for at least 2 billing cycles before increasing tiers, annual billing or acquisition spend. If founders cannot explain why the output beats their existing research method, improve the research/workflow before expanding the library.

## Product guardrails

Do not use “guaranteed profitable,” fabricated urgency, unsupported testimonials, precise market sizing from comments, or scraped private contact lists. Do not obscure unknowns to increase upgrades. An upgrade buys defined workflow and analysis access, not certainty or individualized legal, tax or investment advice.
