# Arabic, English and accessibility

**Status:** product requirements, not a completed translation. Language processing research: [Arabic NLP](../research/ARABIC_NLP.md).

## Language policy

Use clear Modern Standard Arabic for shared interface text and reports, with approachable wording. Preserve permitted original Lebanese/Gulf/Arabizi expressions in evidence. Support English from the first functional slice. French and Arabizi inputs are accepted as text; full French UI and universal dialect coverage are deferred.

Country, language, dialect and currency are separate fields. Arabic text is not evidence that a person is in an Arab country; Lebanese dialect is not proof of Lebanese residence. Do not force Arabic UI based on country or infer nationality from a name.

The bare domain (`/`) opens in the visitor's own language: the language they last read on the site (a first-party `fursa_locale` cookie), otherwise the first of Arabic or English in their browser's `Accept-Language` list, otherwise English. Never use IP address or location. Every page keeps its `/ar` or `/en` URL so a link opens in the language it was shared in, and the language switch is always visible. `x-default` in hreflang points at `/`.

## RTL and mixed content

- Set document lang and dir per locale. Use CSS logical properties such as margin-inline and padding-inline.
- Mirror directional navigation where appropriate; do not mirror brands, numerical charts, media controls or source text indiscriminately.
- Isolate URLs, email addresses, IDs, numbers and currency values using bidi isolation. Test Arabic paragraphs containing English product names and negative dollar amounts.
- Evidence snippets use their own detected direction; preserving original text takes priority over normalizing display text.
- Use a legible licensed Arabic font with real Arabic shaping; record its license when selected. Body size and line height must support Arabic reading on mobile.
- Translation keys express meaning; do not concatenate fragments or assume English word order.
- Review plural forms and zero states with a native speaker. Do not equate a string-file translation with usable Arabic design.

## Money and time

Store money with an explicit currency and precise decimal/integer-minor-unit representation; never binary floating point for billing. Store currency precision metadata rather than assuming every currency has 2 decimal places. Keep original currencies in source observations.

Use USD for the initial pricing proposal; Lebanon user inputs may be USD or LBP. Do not invent a conversion rate or silently convert a budget. If FX is later supplied, record provider, timestamp and method and label converted amounts as estimates. A country filter must not compare USD and LBP budgets without a disclosed conversion.

Use timezone-aware timestamps, stored in UTC. Display billing resets in the user's selected timezone with explicit offset; default locale/timezone is a preference, not a residence fact. Founder planning timezone is Asia/Beirut. Display source publication date separately from observation and last-review date. Start with Gregorian dates in both languages; add alternative calendars only after testing.

## Key copy

These strings are proposed product copy, not research quotations.

| English | Arabic |
| --- | --- |
| Find an opportunity | ابحث عن فرصة مشروع |
| I already have an idea | لديّ فكرة مشروع |
| Review the evidence | راجع الأدلة |
| Insufficient evidence | الأدلة غير كافية |
| Working assumption | افتراض يحتاج إلى اختبار |
| Plan your next test | خطّط للاختبار التالي |
| Record your decision | سجّل قرارك |
| Proceed / Revise / Stop / Investigate | تابع / عدّل / توقّف / ابحث أكثر |
| AI-assisted assessment; not human reviewed | تقييم بمساعدة الذكاء الاصطناعي، لم يراجعه باحث |
| Illustrative example — not market evidence | مثال توضيحي — ليس دليلاً من السوق |
| Last reviewed | آخر مراجعة |
| Source unavailable | المصدر غير متاح |

Avoid translating “validated” as a blanket guarantee. Prefer the specific outcome: “interviewed 6 owners,” “tested a paid pilot,” or “evidence reviewed,” when actually documented.

## Accessibility and release checks

Test keyboard-only completion of onboarding, project creation, experiments, cancellation and export. Provide visible labels, errors linked to inputs, skip navigation, meaningful heading order and focus restoration. Do not signal confidence only by color. Tables need headers and mobile reading order.

Validate at 360 px and 200% zoom. Use native-language screen-reader spot checks for Arabic and English. Print/export must retain Arabic shaping, source URLs, direction, uncertainty and demo labels. Long source titles and mixed punctuation must not obscure buttons or produce reversed amounts.

The first release requires native Arabic review of customer-facing text, both journey tests in each language, and a mixed-direction test fixture. Machine-translated legal documents are not considered reviewed legal notices.
