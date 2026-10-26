# Evidence, confidence and publication methodology

**Version:** 0.1. These are FURSA editorial rules, not a statistically calibrated predictor. Apply to every language and market. Source permissions: [Data sources](DATA_SOURCES.md).

## AI idea starters

Idea starters are generated hypotheses, not findings. They may cite only approved market-context figures (economy, labour, mapped businesses), and every figure must match a cited fact. They must not state demand, willingness to pay, market size, revenue or profitability as known. Generation uses only figures within their indicator's age limit (2 calendar years by default, 3 for slow-moving structural series) and gives the model today's date. A starter cites a figure only when it changes who to sell to, which channel to use or what price buyers can likely afford, quotes it in the fit line and keeps figures out of the problem line; a figure is context, never proof that buyers exist or will pay, and no citation is better than a loose one. Its success threshold is set before the test as "K of N contacted pay or put down a deposit" at a price the founder fixes in advance, with K at least 2; interest or replies do not count. When general AI tools could do part of the job, they are listed among what buyers do today. A deterministic validator and a separate model check enforce this; starters that fail after one repair are dropped. Starters never enter the shared library, never count as evidence, and adopting one creates only untested assumptions.

## Evidence classes

| Class | Meaning | Permitted conclusion |
| --- | --- | --- |
| Observation | Traceable permitted statement, behavior, official metric or direct test | What was actually observed, for this sample and date |
| Inference | Researcher's interpretation of one or more observations | Explicitly qualified interpretation with supporting and conflicting evidence |
| Hypothesis | Claim to test | No factual status until supported |
| Estimate | Calculation from stated inputs and method | Conditional result with units, ranges and exclusions |
| Demo | Invented example | Illustration only; excluded from evidence and production counts |

A source existing does not imply that it supports a claim. A complaint proves an experience was reported, not a market size. A survey intention is weaker than a paid pilot. A paid pilot demonstrates payment in that instance, not repeatable product-market fit.

## Claim record and independence

Claims need stable IDs, plain-language text, class, target country/segment, linked observations, support/contradiction relation, dates, reviewer and status. Observations record publication/observation and collection dates separately. Country basis is explicit or unknown; language is not geography.

Track an independence key for business/respondent/source event. Syndicated articles, repeat comments, duplicate interviews and multiple employees describing the same event must not inflate independent demand. Researchers count independent businesses and sampling routes, not raw rows.

Contradictory evidence stays visible. A competitor solving the problem is an alternative to assess, not automatically proof the opportunity is impossible or attractive.

## Publication gate for curated pilot reports

Publish only when all are satisfied:

1. Clearly scoped buyer, country, workflow and research question.
2. At least 3 independent relevant customer-problem observations, including at least 1 direct first-party operator interview for the Lebanon pilot. This is an editorial minimum, not representative demand measurement.
3. Rights checked for all evidence and allowed displayed material; no contact information in public report.
4. At least 2 relevant alternatives assessed, including manual/status-quo alternatives when appropriate. Pricing unknown is acceptable if disclosed. Do not invent named competitors to meet a quota.
5. Every factual claim is supported by allowed evidence or marked unverified and removed from factual conclusions.
6. Economic numbers carry units, source/assumption class, date and exclusions.
7. Willingness to pay is identified as unknown, expressed, previously observed spend, or observed payment; no upgrade by intuition.
8. One actionable next experiment, success/failure thresholds, limitations, reviewer and review/expiry dates.
9. Arabic/English meaning reviewed; demo content excluded.

Reports may publish with unknown willingness to pay if that gap is prominent. Do not describe all published reports as validated businesses. If the gate fails, keep the item a research candidate; private users may still receive a labeled research-gap assessment.

## Confidence rubric

Show a plain-language status plus dimension coverage. **Insufficient:** missing direct relevant evidence or unresolved rights. **Preliminary:** publication minimum met but small/convenience sample and major assumptions remain. **Supported within sample:** repeated independent observations with a direct relevant behavioral/spend signal and contradictory cases examined. **Paid test observed:** payment documented for the scoped experiment; scale/retention remain unknown.

These statuses are not a monotonic guarantee of opportunity quality. A paid test can be economically unattractive. Record why the status was assigned; do not generate a percentage confidence from model fluency.

## Optional opportunity assessment rubric

Use dimension scores 0–4 with anchors: 0 = observed adverse evidence; 1 = weak; 2 = mixed/moderate; 3 = repeated relevant support; 4 = strong behaviorally supported evidence within scope. Unknown is null, never zero.

| Dimension | Weight | Examples of evidence |
| --- | --- | --- |
| Problem evidence | 30% | Independent relevant operators describing specific recurring workflows |
| Willingness to pay | 25% | Current paid workaround, deposit/pilot with price/date; stated interest is weaker |
| Urgency/frequency | 20% | Dated examples of recurring consequences, documented time or cost |
| Alternative gap | 15% | Specific switching constraint or unmet requirement against relevant alternatives |
| Buyer reachability | 10% | Tested channel with actual eligible responses, not a broad audience total |

If all dimensions are known and publication rules pass:

~~~text
assessment = sum(weight_percent × dimension_score / 4)
~~~

Suppress the overall score when any dimension is unknown. Do not reweight the remaining dimensions to disguise missing willingness to pay. MVP defaults to the dimension explanations and evidence status; a numeric aggregate is optional and deferred until reviewer consistency improves.

**Founder fit** is separate: country, budget/currency comparability, time, skills and customer access. Show match/mismatch/unknown with reasons. Fit must not raise evidence confidence.

## Freshness and correction

Proposed review intervals: competitor price 30 days; local cost 30 days or quote expiry; problem evidence 180 days; legal/platform policy at integration and before release. Actual license/consent expiry takes precedence. Historical facts can remain historical if allowed and clearly dated.

Report lifecycle: draft → in_review → published → stale / superseded / withdrawn. Source expiry or removal invalidates affected claims at read time; no stale confidence badge may survive on an old cache. Keep version history only to the extent permitted; remove restricted text from superseded versions too.

For corrections, log issue, affected claim IDs, decision, reviewer and date; publish a clear notice if the conclusion changes. Re-review translations and exports. In a solo team, label “reviewed by founder”; never imply an independent research panel.

## Quality measurement

For each batch record factual-claim support coverage, broken sources, country mismatches, duplicate inflation, unresolved rights and human disagreement. Before release, all sampled factual claims must have traceable permitted support; rights errors and fabricated evidence are stop-ship defects. Calibrate the rubric with a second occasional Arabic reviewer when possible; until then, do not claim inter-rater reliability.
