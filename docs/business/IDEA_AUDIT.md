# Idea audit and strategic plan

**Date:** 2026-10-28. **Status, 10 November 2026:** the verdict below (a $29 subscription will not hold) is what got accepted. The company version in the recommendation was not built. D30 released the repository under MIT and closed D29. **Labels:** [V] verified against a cited page, [I] inference, [UNK] could not be verified. Research ran on 2026-10-28 with public pages only; no paid tools were tested.

## 1. Verdict

FURSA as designed today will not earn a durable $29 monthly subscription. The engineering is careful and the honesty rules are a real asset, but the product sells the three things a founder can already get for free (generic AI ideas, public statistics, a notebook) and leaves the one hard thing (getting real buyers to respond and pay) entirely to the user.

One part is worth building the company around: the **14-day buyer test with a pre-set paid threshold**. It is the only feature that changes what a founder does. Nobody serves it in Arabic, and it can be turned into proprietary data that compounds.

**Recommendation:** reposition from "research before you build" to **"proof before you build"**:

1. **FURSA runs the test with the founder.** It produces a live Arabic offer page, WhatsApp links, a reservation or deposit button and a QR flyer, and the scoreboard fills itself from real clicks, chats and deposits.
2. **Every finished test, with opt-in, becomes a proof card** in a shared ledger of what actually sold, to whom, at what price, in which city. This is the dataset nobody in the region has, and it grows every week without editorial hours.
3. **A weekly Saudi/UAE "opportunity radar"** turns new regulations, programmes and platform changes into testable ideas. It is free as a newsletter and paid inside the product. It drives sign-ups.
4. **Graduation instead of churn.** Founders who pass a test keep their page as a live storefront and their scoreboard as a first-customer list. That is the reason to keep paying after day 14.

Move the paying market to **Saudi Arabia first**, keep Lebanon as the build-and-learn lab, and resolve the name before any Saudi launch.

## 2. What exists today

Source: code in `apps/web` and `services/api`, commits up to `1e42c53`. Value is the customer's view, 1 (none) to 5 (would pay for this alone).

| Feature | State | Value | Why |
| --- | --- | :-: | --- |
| Public market pages (World Bank, ILO, OSM, UNESCO, Wikimedia) | Built | 1 | The site itself says on every page that these figures never prove demand. The same data is free on the World Bank site and in Monsha'at's Business Atlas [V] |
| Sources registry and methodology pages | Built | 1 | A trust signal, not a reason to sign up |
| Accounts, sessions, workspaces, invitations | Built | – | Table stakes |
| Four plans enforced (Free, Explorer, Founder, Studio) | Built, not purchasable | 0 | Four tiers before one paying user. The project's own risk R14 ("overbuilding before evidence") describes this |
| AI idea starters (wizard, live generation, checker) | Built | 2 | Good onboarding hook. The output costs about $0.01–0.05 [V, eval file] and any free chatbot produces something similar in 30 seconds. It cannot be the paid core |
| Starter workbench (first message, channels, current alternative, risk) | Built | 3 | Useful and concrete; the best AI output in the product |
| Projects: evidence, assumptions, experiments, decisions | Built | 2 | A structured notebook. Notion, Sheets or paper are the substitutes |
| AI assessment | Built | 2 | Reads back the user's own notes with claim checks. It adds no new information about the market |
| **14-day test loop** (scoreboard, notes, pace, decision day, next test, lessons into new starters) | Built | **4** | The only part that changes behaviour. Pre-committing "2 of 10 pay" is the most valuable idea in the product |
| Today view | Built | 3 | Right instinct: a daily reason to return |
| "Your research engine" command centre (models, sources, flows) | Built | 1 | Shows the founder's architecture to the customer. Customers do not care which model checked a claim |
| Dictation (Deepgram) | Built | 2 | Fits a voice-note culture; a feature, not a reason to pay |
| Reviewed opportunity library | **0 reports** | – | It was the main paid entitlement in PRICING. It needs about 3 hours per report from a solo founder |
| Economics calculator (P08) | Not built | – | Required by the PRD |
| Export, deletion, payments, email provider | Not built | – | Required before charging anyone |

**Credibility bug:** the landing page hero lists IMF, UN Comtrade, Google Trends and Apple iTunes Search as sources (`apps/web/src/i18n/dictionaries.ts`), but D17 and D25 hold or exclude them. For a product whose promise is honest sourcing, this is the first thing a careful visitor would catch. Remove them now whatever else is decided.

**Are the features abundant?** No. There are many screens, but only one of them (the test loop) gives value the user cannot get elsewhere for free. The features that would justify money (the library, the calculator, done-for-you testing) do not exist. Meanwhile effort went into tiers, invitations, dictation, model provenance and animation.

## 3. Critique

### 3.1 The job is episodic and the price is recurring

A founder picks an idea, tests it and decides. After that, the reason to pay is gone. "Stop" is a success by FURSA's own rules, and it is also a cancellation. The docs already flag this (R02, FINDINGS), but the product has no answer except "get new starters", which most people will not want every month. The category's history confirms the risk:

- Starter Story dropped monthly billing for a one-time archive, then made the archive free after HubSpot bought it, and now earns from programmes [V/S].
- StartupIdeasDB shows zero active subscriptions [V].
- AI validators (DimeADozen, IdeaProof) sell one-off reports [V].
- The survivors hold subscribers with annual-only billing, archive cutoffs or live cohorts (section 4.2).

### 3.2 The headline sells the weakest layer

"Know the market. Then test the idea." leads with market context, and the product spends real effort saying that context means nothing for demand. Macro statistics are free, and the Saudi government offers them in a better tool [V]. People do not wake up wanting "source-linked market context". They want a first customer, side income, or permission to quit a job.

### 3.3 The AI is a commodity

Starters and assessments are well guarded, but the substitute is free and good: a general assistant plus search. The eval shows the model is not the bottleneck. With a better prompt, every model produced reasonable ideas [V, `ideas-ab-20261026.md`]. If the output can be reproduced by pasting a profile into a chatbot, it cannot carry $29 a month.

### 3.4 The test loop leaves the hard part to the user

The scoreboard records contacts, replies and payments, but the founder still has to:

- find 15 buyers;
- write a convincing offer;
- give them something to look at;
- collect a deposit.

That is the part first-time founders fail at, and the product gives them a paragraph of advice. Recording outcomes is useful. Producing outcomes is what people pay for.

### 3.5 Nothing compounds

All user work is private and stays private. There is no network effect, no shared data and no content that improves with more users. A competitor can copy every screen in weeks. The careful privacy model is correct, but it needs an opt-in path that turns private tests into shared, anonymised knowledge. AGENTS.md already allows this with "separate explicit permission and review".

### 3.6 Lebanon is the wrong first paying market

Lebanon's economy is projected to contract 6.4% in 2026 with 17.5% inflation after the March escalation [V, [World Bank](https://www.worldbank.org/en/news/press-release/2026/08/21/renewed-conflict-derails-lebanon-s-fragile-economic-recovery)]. Stripe and PayPal are reportedly unavailable to Lebanese merchants [3P]. Startup funding was $1.1M across 12 startups in 2023 [V, [AGBI](https://www.agbi.com/opinion/economy/2024/10/lebanons-startups-face-a-battle-to-survive/)]. $29 is about 9% of the minimum wage [I]. Lebanon is a good place to learn and a poor place to prove revenue. In Saudi Arabia $29 is about SAR 109, under 1% of the average Saudi monthly wage (SAR 11,103 [V, [Okaz](https://www.okaz.com.sa/economy/na/2246131)]), and small founders already pay similar amounts for storefronts and invoicing.

### 3.7 The name collides in the target market

The Saudi Human Resources Development Fund (HRDF) runs **Forsah (فرصة)**, an SME tender marketplace. It has 38,000+ suppliers, and SMEs won SAR 2.6B there in 2025 [V, [HRDF](https://www.hrdf.org.sa/en/products-and-services/programs/establishments/other/nine-tenths-program/forsah-tender-management/)]. It serves exactly the audience FURSA wants in Saudi Arabia. Combined with the issues in COMPETITORS.md, the name should change before any Saudi marketing.

### 3.8 The build order contradicts the roadmap

ROADMAP Phase 1 says to run 24 interviews, write 5 real reports and run a concierge pilot before extensive engineering. Git history and FOUNDER_INPUTS show no completed interviews, reports or paid commitments, while the app has four tiers, team invitations and dictation. The next engineering hour is worth less than the next buyer conversation.

### 3.9 What is genuinely strong

- **Honesty as a brand.** Arabic "profitable project" content is full of hype. "We don't promise; we prove" can be a distinctive position.
- **Pre-set paid thresholds.** "Interest doesn't count; 2 of 10 pay" is better validation practice than most global tools.
- **Arabic-first, dialect-aware AI with claim checking,** and cost engineering that keeps generation cheap.
- **No Arabic competitor** in idea validation [V, absence in search; not exhaustive].

## 4. Competitors

MENA findings are below. The global competitor sweep is in section 4.2.

### 4.1 Arabic market and substitutes

| Alternative | What it is | Implication |
| --- | --- | --- |
| Monsha'at Business Atlas and templates | Free bilingual sector and region data, free feasibility template, e-Academy (51k users in Q4 2024) [V] | Do not sell data in Saudi Arabia. Cite it, link to it, and sell doing |
| HRDF Forsah | Free SME tender marketplace, 38k suppliers [V] | Name collision. Also a source of opportunities for the radar (tender categories) |
| Misk, Badir, KAUST MOOC, MSMEDA (Egypt) | Free or equity-based programmes and courses [V] | They are potential channels and B2B buyers, not just competitors |
| Almentor, Udemy, Arabic creator communities | Courses at about $20–22 a month [V] | Shows a price ceiling for learning content |
| Salla, Zid | Storefronts; paid tiers SAR 99 and SAR 299 a month; Salla 68k+ merchants [V] | Shows where money flows: tools tied to revenue. Also a distribution channel |
| Qoyod, Wafeq, Daftra | Accounting at SAR 119–138 a month [V] | Same: systems of record get monthly payments |
| General AI assistants (ArabGPT, ChatGPT, Claude, Gemini) | Free or cheap Arabic chat [V] | The real substitute for starters and assessments |
| Dedicated Arabic idea-validation app | **None found** [V, absence] | The category is open, but willingness to pay is unproven |

### 4.2 Global idea-discovery and validation tools

Reddit, ideabrowser.com, bigideasdb.com and indiehackers.com blocked the research crawler. Figures for those come from secondary pages and are marked [S].

| Product | Model and price | What it teaches FURSA |
| --- | --- | --- |
| IdeaBrowser (Greg Isenberg) | About 2,000 ideas, a free Idea of the Day that expires after 24 hours, an AI generator, a monthly live 7-day accelerator, and MCP agents for Claude and ChatGPT. Annual only; by October 2026 only Pro at $1,499/yr was visible [S]. Revenue claims circulating online are unverified | It retains through a daily habit, annual billing and a recurring live cohort. Competitors attack it for unsourced reports |
| BusinessIdeasDB | $39/mo "Weekly Drop" with only 90 days of archive; lifetime archive $129–199 with a scarcity counter [V] | It holds monthly subscribers by withholding the back catalogue |
| BigIdeasDB | $49/mo, or lifetime at $99/$199/$349 [S] | Lifetime deals are its main acquisition tool |
| StartupIdeasDB | $9 / $29 one-time; zero active subscriptions on TrustMRR [V] | An idea database by itself does not retain |
| Starter Story (HubSpot, February 2026) | Went from $29–39/mo to a one-time archive (about $1.5M/yr), then made the database **free** after the acquisition. It now sells 5-week sprints, an Academy (about $66/mo [S]) and a $3,995 Build programme [V/S] | The clearest evidence: content gets bought once; live programmes get recurring money |
| Exploding Topics (Semrush) | $39–249/mo; limits are set by tracked trends and alerts [V]. Trustpilot score 2.1, and almost all complaints are about billing and auto-renewal [V] | Alerts justify monthly billing. Some of its retention comes from billing friction, which FURSA's guardrails rightly forbid |
| GummySearch | **Shut down** (announced November 2025) because it could not get a commercial Reddit API licence [V]. A lifetime deal had taken it from 25 to 325 customers in 2 months [S] | Building on scraped platforms is existential risk; FURSA's own permission rules avoid it |
| PainOnSocial | $19/$49/mo; verified $1,084 MRR, 46 subscriptions [V] | A realistic ceiling for a standalone pain-point feed |
| DimeADozen.ai | $9 / $129 one-time reports; claims 3,100+ paying customers (self-reported); sold for about $150k after a fast start [V/S] | AI validation reports sell once |
| IdeaProof | One-time credit packs, €19.99–99.99; claims Arabic output [V/S] | The nearest thing to an Arabic AI validator, and it is one-off |
| ValidatorAI | Free tools, about 300k founders claimed; monetisation unclear [V] | Free AI validation is everywhere |
| Venturekit | $8–38/mo, with recurring revenue from LLC formation and registered-agent fees [V] | Recurring money comes from compliance, not from validation |
| **Prelaunch.com** | **$279–1,399/mo** for validation through **reservation deposits**, price A/B tests and concierge help, aimed at physical-product brands with 1,000+ brands claimed [V] | Proof that deposit-based demand tests command high prices. Nobody offers this cheaply, in Arabic, for service founders |
| LEANSTACK, Strategyzer | Lean Canvas, 90-day validation cycles, licensed to accelerators and universities; Strategyzer Individual $25/mo [V] | Validation workflow is sold to institutions; supports the programme channel (concept F) |
| LivePlan | $20–40/mo; retains through budget-vs-actual tracking and accounting sync [V] | Graduation into running the business is what keeps planning tools paid |
| MicroConf Connect, WIP.co, Buildspace | Communities at $49/mo, public daily progress, free cohorts [S/V] | Social accountability retains; it is also costly to run |
| idea-L (UAE) | Raised a $1M pre-seed in 2025 for an AI "idea realization" platform [V via Wamda]; language support unstated | The nearest regional competitor to watch |
| General chatbots | Free or $20/mo. A 2026 *Science* study found 11 frontier models affirmed users 49% more than humans did [V] | They flatter. A product that says "stop" with real buyer data is differentiated |

**What retains in this category [I, from the pricing evidence]:**

- fresh signal on a schedule (weekly drops, alerts);
- live, time-boxed cycles that restart (sprints, monthly accelerators);
- graduating into running the business (accounting sync, compliance).

Static reports and idea archives are bought once. Nobody runs a cheap, structured buyer test with a recorded decision. Prelaunch does deposit tests, but at $279+ a month for consumer brands.

## 5. Ideas considered

Each scored 1–5 on pull (would it make people register), recurring value (reason to pay in month 3), defensibility, and solo-founder feasibility.

| Concept | Pull | Recurring | Moat | Feasible | Note |
| --- | :-: | :-: | :-: | :-: | --- |
| A. Current plan: library + starters + workspace | 2 | 1 | 1 | 2 | The library costs 3+ hours a report; everything else is free elsewhere |
| B. **Proof Kit**: done-with-you live demand test (offer page, WhatsApp, deposit, auto-scoreboard) | 5 | 3 | 3 | 4 | Turns advice into evidence; extends the code already built |
| C. **Proof Ledger**: opt-in shared results of real tests, give-to-get | 4 | 5 | 5 | 3 | The moat; cold start solved by the concierge tests and partners |
| D. **Opportunity Radar**: weekly Saudi/UAE opportunities from new rules, programmes and platform changes | 4 | 4 | 2 | 4 | Acquisition engine and recurring content; mostly founder time |
| E. Graduation: the test page becomes a live storefront and the scoreboard becomes a customer list | 3 | 5 | 3 | 3 | Converts "proceed" into continued payment; keep it narrow so it does not become a CRM |
| F. Programme seats for incubators, universities and government programmes | 2 | 4 | 3 | 2 | Real money in the region, but long sales cycles. Second revenue line after the ledger exists |
| G. Reverse marketplace: businesses post problems they would pay to solve | 5 | 4 | 5 | 1 | Most exciting, hardest two-sided cold start. Revisit once the ledger has volume |
| H. One-off paid "Proof Sprint" pass | 3 | 1 | 1 | 5 | Honest fit for the episodic job; the right first offer to sell by hand |
| I. Sprint cohorts: every test starts on the 1st or 15th with others; shared, anonymised cohort scoreboard and a weekly live call | 4 | 4 | 2 | 3 | Copies the strongest retention pattern observed (IdeaBrowser's monthly accelerator, Starter Story sprints) at low cost |

**Recommended combination:** B + C + D, with E and I as the retention path and H as the first thing to sell manually.

## 6. The recommended concept

**Working line (needs native Arabic copywriting):** "Don't guess. Find out in 14 days whether people will pay." / «لا تخمّن. اعرف خلال ١٤ يومًا هل سيدفع الناس.»

### 6.1 Proof Kit: the test is done with you, not described to you

From an adopted starter or the user's own idea, one screen produces:

- **An offer page** in Arabic and English on a FURSA subdomain: problem, offer, price, "reserve" or "pay a refundable deposit", WhatsApp click-to-chat. It is generated from the starter fields that already exist (buyer, problem, threshold, first message).
- **Tracking with no cookies or personal data:** page views, WhatsApp taps, reservations and deposits feed the scoreboard automatically. The manual contacts stay as they are.
- **Outreach assets:** WhatsApp status image, Instagram story, printable QR flyer for walk-in visits, DM script variants, all in dialect-aware Arabic.
- **An honest pre-order frame:** the page states that the product is being tested, deposits are refundable, and what happens if it does not launch. This keeps the "no fabricated urgency" guardrail and protects buyers.
- **Later, optional:** a small paid boost (for example $20–50 of Meta ads aimed at the stated buyer and city), billed at cost plus a fee. Hold it until ad-account policy and margins are checked.

Prelaunch.com already charges $279–1,399 a month for deposit-based validation, aimed at consumer brands in English [V]. That shows the job has value, and leaves the cheap, Arabic, service-founder end empty.

Why it pulls: "Test your idea on real people this weekend" is a promise a founder can feel. Why it is honest: the evidence comes from the market's behaviour, not from FURSA's opinion. METHODOLOGY already prefers first-party experiments.

### 6.2 Proof Ledger: the dataset nobody has

When a test ends, the founder can choose to publish an anonymised **proof card**:

- category, buyer type, city or region, country;
- offer and price, channel, test length;
- people reached, replies, reservations, deposits;
- the decision taken and the founder's one-line lesson.

No names, no contact data, no verbatim interview text without separate permission. Every card passes editorial review before it is shown, as AGENTS.md already requires.

- **Give to get:** free users see headline results; founders who publish a card, and paying members, see full cards (message, price, conversion, lesson).
- **Recurring value:** "This week: 18 new tests in Riyadh and Jeddah" is genuine new content every week, without 3 hours of founder research per report.
- **Moat:** after a year it is the only record of real conversion results for small offers in Arabic markets. Competitors can copy screens, not data.
- **Small-cell rule:** do not show a city or category slice with fewer than 5 cards, so a single founder cannot be identified.

The ledger replaces the editorial library as the main paid content. Human review then means checking cards, not writing reports.

### 6.3 Opportunity Radar: the acquisition engine

The radar is a weekly Arabic digest for Saudi Arabia and the UAE. Each item answers: what changed, who now has a problem, what a small founder could offer, and the 14-day test. Possible triggers [I, each needs checking at the time]:

- new compliance waves, such as further e-invoicing phases;
- new licence categories, home-business activities and productive-family rules;
- Saudization decisions for specific jobs;
- new Monsha'at or bank financing products;
- HRDF Forsah tender categories;
- seasonal demand (Ramadan, Hajj, school year, Riyadh Season);
- platform changes on Salla, Zid and TikTok Shop.

- **Free:** newsletter and public archive pages (good for search and for `llms.txt`).
- **Paid:** the full brief plus one click into a Proof Kit test.
- **Sources:** official announcements, linked and summarised, never copied wholesale. The existing source-permission review applies.

This is where "very creative" lives. ChatGPT does not tell you on Monday that a rule published on Sunday creates a market for small service providers. The founder's reading discipline does.

### 6.4 Graduation: why they keep paying after day 14

- **Proceed:** the offer page becomes the live page for the first customers. The scoreboard becomes the first-customer list with follow-up reminders. The next risky belief (usually price or repeat purchase) starts automatically as the next test.
- **Revise:** the page is edited and relaunched as test 2. The comparison against test 1 is shown.
- **Stop:** the card goes to the ledger (if the founder agrees), the radar and the ledger suggest the next idea, and the founder can pause the plan without losing anything.

Keep graduation deliberately small: one page, one list, one reminder. Salla, Zid and accounting tools own the business after it works. FURSA can link to them, or partner with them.

### 6.5 What to cut, keep and change

| Area | Action |
| --- | --- |
| Landing page | Rewrite around proof: one real test story (with permission), the 14-day promise, the ledger. Move market statistics to a supporting page. Remove unapproved sources from the hero today |
| Market context pages | Keep as free SEO and trust pages. Stop leading with them |
| Command centre animation, model and prompt provenance in the UI | Hide from customers. Keep provenance in the database and in an "about this AI" detail |
| Idea starters | Keep free as the hook. Feed them radar items and ledger results so they stop being generic |
| AI assessment | Fold into decision day: a short summary of what the test showed, against the threshold |
| Library of reviewed reports | Pause. The ledger and radar replace it |
| Explorer and Studio tiers | Hide until payments exist. Studio becomes a programme plan later (concept F) |
| Calculator | Build a minimal price, deposit and break-even check inside the test, not a separate tool |
| Dictation | Keep; it is cheap and it fits voice-note habits |

## 7. Pricing proposal (hypotheses to test, not decisions)

| Offer | Price to test | Contains |
| --- | --- | --- |
| Free | 0 | Starters, the manual test loop, 1 Proof Kit page with FURSA branding, headline ledger, radar newsletter |
| **Proof Pass** (one-off) | SAR 149–199 (about $40–53) | One 14-day test fully equipped, full ledger access for 30 days, decision summary. **Sell this first, by hand** |
| Pro, monthly | SAR 79–99 (about $21–26) | Unlimited tests (fair use), full ledger, full radar, graduated page kept live |
| Programme | Per cohort, quoted | Seats for incubators and programmes, cohort dashboard, cohort ledger. After the ledger has volume |

The Pro price sits at the first paid tier of Salla and Zid (SAR 99), the anchor Saudi small founders already accept [V]. Show prices in SAR, VAT-inclusive, in Arabic; offer roughly 17% off annual plans, as is common in the region [V]. Lebanon: keep Free plus a manual paid pass through whatever collection route works for the founder (for example Whish or OMT); do not use Lebanese conversion to predict Saudi conversion. Egypt: free funnel only.

## 8. Plan: 90 days with gates

### Weeks 1–2: stop building, sell by hand

- Freeze new features, except removing the unapproved sources from the landing page.
- Talk to 20 target founders: 10 Saudi, 5 UAE, 5 Lebanon. Use the existing interview template, focused on the last idea they considered and what they did.
- Run **5 concierge Proof Sprints** by hand: write the offer page with an existing page builder, set up the WhatsApp link, help with outreach, and track it in FURSA's test loop. Charge a one-off fee in at least 3 of them.
- Start the radar: publish 2 issues manually, for Saudi Arabia.
- Start name diligence for Saudi Arabia (trademark search and native review of the shortlist).

**Gate 1:** at least 3 of 10 offered founders pay for a sprint, and at least 3 sprints reach buyers who reserve or pay something. If fewer, change the offer (price, niche, segment) before writing code. This is the same "K of N pay" discipline the product teaches.

### Weeks 3–6: Proof Kit v1

- Offer page generator from starter fields, Arabic RTL and English. One template, mobile first.
- WhatsApp click-to-chat, reservation form and refundable-deposit link (start with a payment link from whatever provider is approved; a reservation without payment is acceptable at first).
- Cookie-free event counting that writes to the existing scoreboard stages.
- Outreach assets: one status image, one QR flyer, three message variants.
- Radar: weekly issues, landing page, sign-up.

**Gate 2:** 10 self-serve tests launched by users who were not hand-held, and at least 5 that reached the founder's own contact target.

### Weeks 7–10: Proof Ledger v1 and payments

- Opt-in proof card at decision day, editorial review queue, small-cell suppression, give-to-get access rules.
- Seed with the concierge tests (with permission).
- Choose a payment route for the actual entity (merchant-of-record options, or a Saudi gateway once an entity exists). Implement Proof Pass first, then Pro.
- Email provider for reminders and the radar.

**Gate 3:** 20 published proof cards, 300 radar subscribers, and first self-serve payments.

### Weeks 11–13: retention and channels

- Graduation path (page stays live, first-customer list, next test).
- Price test: Proof Pass versus Pro as the default offer.
- Approach one incubator or university programme with the cohort view.
- Approach one platform partner (Salla or Zid app store, or an accounting tool) about co-marketing.

**Gate 4 (go or no-go for the company):** 20 paying founders, and a month-2 renewal rate measured on real payments. If renewal is weak but Proof Pass sells, accept a one-off business model plus the programme channel, rather than forcing a subscription. FINDINGS.md already anticipated this.

### Metrics to watch from day 1

- Tests launched per sign-up.
- Share of tests reaching their contact target.
- Share of tests with at least one reservation or deposit.
- Proof cards published per finished test.
- Radar subscriber to sign-up conversion.
- Paid conversion and month-2 renewal, in raw counts.
- Support minutes per paying founder.

## 9. Risks of the new direction

| Risk | Mitigation |
| --- | --- |
| Pre-order pages can mislead buyers | A fixed honest frame: "in testing", deposits refundable, clear timeline. No fake scarcity. Founders accept the terms before publishing |
| Ledger privacy and re-identification | Opt-in per card, no contact data, editorial review, small-cell suppression, withdrawal on request with propagation (already a design principle) |
| Ledger cold start | Concierge sprints, programme partners and the founder's own tests seed the first cards. Do not invent cards; label demo cards DEMO |
| Deposits need a payment provider | Start with reservations and payment links; deposits only after merchant approval |
| Paid ads boost breaks ad policies or margins | Deferred until checked; organic and WhatsApp first |
| Radar becomes a content treadmill | Fixed format, 5 items a week, founder time capped; AI drafts from official sources, the founder edits |
| FURSA becomes a storefront or CRM competitor | Graduation stays at one page and one list; partner with Salla, Zid and accounting tools for the rest |
| Saudi payments, entity and name | Name decision and payment route are prerequisites for Saudi paid launch, tracked in D14 and D15 |

## 10. Documents to update if this is accepted

- **PRD:** scope, Proof Kit, ledger, radar, and the library moved to deferred.
- **PRICING:** Proof Pass and Pro, SAR pricing, ledger access rules.
- **METHODOLOGY:** behavioural evidence types (views, taps, reservations, deposits) and proof-card publication rules.
- **DATA_MODEL and SECURITY_PRIVACY:** public offer pages, event counting, card consent and withdrawal.
- **GO_TO_MARKET:** concierge sprints, radar, partners.
- **MARKETS:** Saudi Arabia as the paid market; Lebanon as the lab.
- **DECISIONS_RISKS:** D29 accepted, risks above added.
