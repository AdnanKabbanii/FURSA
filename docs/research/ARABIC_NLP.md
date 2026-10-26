# Arabic and Arabizi research pipeline

**Goal:** preserve intended meaning across Arabic scripts, Lebanese expressions, English/French mixing and Arabizi while keeping human review affordable. Do not build a custom foundation model for v1.

## Lean processing sequence

1. Check the source's approved processing purpose and AI-provider permissions. Remove unnecessary personal identifiers before remote processing.
2. Preserve allowed original text separately from a search-normalized form. Normalize Unicode, optional diacritics and common letter variants only for retrieval; never silently rewrite a quotation.
3. Identify script/language and possible mixed language. Dialect is optional metadata with an unknown state.
4. Extract problem, actor/buyer, workflow, negation, existing workaround, frequency and any explicitly stated geography. Require text spans or observation IDs for extracted facts.
5. Retrieve candidate related signals using simple normalized text/tag search first. Add semantic embeddings only if the evaluation shows a useful improvement.
6. Review high-impact merges and uncertain translations. Separate “expensive,” “unavailable,” and “works fine” rather than treating all as negative sentiment.
7. Produce clear MSA/English summaries while retaining permitted original meaning and translation provenance.

Do not infer location from a dialect classifier. Do not convert Arabizi numbers mechanically inside prices, phone numbers or IDs. Preserve negation: “ما عندي مشكلة بالحجوزات” means the speaker reports no booking problem.

## Tooling findings

CAMeL's dialect component distinguishes 25 city labels plus MSA and documents that the component is unavailable on Windows ([component docs](https://camel-tools.readthedocs.io/en/latest/api/dialectid.html)). Its [package catalog](https://camel-tools.readthedocs.io/en/latest/reference/packages.html) lists different licenses for different models/resources. If evaluated later, use a compatible Linux environment and review the exact artifacts selected. Library availability is not proof of suitability for short Arabizi or code-switched text.

For the pilot, deterministic preprocessing plus a bounded multilingual model and human review is simpler. Model selection is an evaluation decision; low price alone does not establish dialect quality. Do not fine-tune on interviews or upstream platform text without explicit appropriate rights.

## Evaluation dataset to prepare

Create 120 rights-cleared labeled items: 30 Lebanese Arabic, 20 Arabizi, 20 MSA, 20 English/French code-switching, 20 Saudi/Gulf items and 10 ambiguous/negative-control items. These are target counts, not existing collected data.

Split by respondent/business and duplicate family, not randomly by sentence: 80 development, 40 held-out. Label problem presence, buyer, negation, geography basis, translation adequacy, related-problem cluster, and uncertainty. Keep synthetic adversarial fixtures distinct from real research observations. Use a native reviewer; record disagreements.

## Proposed acceptance checks

- No known negation inversions or fabricated geography on the release fixture set.
- At least 90% precision for problem-present extractions on the held-out set; also report recall so the system cannot pass by abstaining on everything.
- At least 90% precision on proposed duplicate merges; uncertain pairs stay separate for human review.
- No material translation error that reverses payment intent, severity, actor or price in sampled published reports.
- Report exact numerators, denominators and failure examples. A small fixture pass is a release signal, not a benchmark claim about all dialects.

## Synthetic fixtures, never evidence

| Input | Intended interpretation | Important trap |
| --- | --- | --- |
| ما في نظام للحجوزات | Speaker reports lack of a booking system | Does not establish country |
| Ma fi system lal reservations | Similar concept in mixed Arabizi | Transliteration varies |
| ما عندي مشكلة بالحجوزات | Speaker says bookings are not a problem | Negation |
| بدي برنامج يمسكلي المخزون | Request for inventory software | Request is not willingness to pay |
| كل شوي الزبون بيكنسل | Repeated customer cancellations reported | Frequency is qualitative |
| $20 ktir 3aleh | Price objection, subject/context unclear | Do not treat “3” as a quantity |

All rows above were written as examples. Assign demo IDs and exclude them from the opportunity library, market counts and customer quotations.
