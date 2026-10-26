# Glow Dark theme spec

A dark, atmospheric landing theme: near-black canvas, one green accent, soft volumetric light, glass cards, and large scroll-driven type. This file describes the reference and how to adapt it to FURSA. See [README.md](README.md) for the rules that override it, [SECTION_INDEX.md](SECTION_INDEX.md) for frame lookup, and [tokens.css](tokens.css) for proposed variables.

## 1. Fit with what FURSA already has

`apps/web/src/app/globals.css` already ships a dark palette that is close to this reference: true black canvas (`#000`), near-black surface (`#0d0d0d`), neutral grey lines, and a green accent (`--brand: #5fc499`). The font is IBM Plex via `--font-plex`. So this theme is an **extension of the dark mode**, not a new palette.

What the reference adds that FURSA does not have today:

- Atmospheric light: radial green gradients behind sections.
- Glass cards with a hairline border and a glowing active state.
- Display-scale type: marquee text and very large headlines.
- Scroll-driven choreography: pinned sections, crossfades, counters.
- Hero-level 3D or illustrated objects.

What FURSA keeps: its tokens, its Plex type, its light theme (this theme is dark-only, and light mode must still work), and its calm, evidence-first tone. Hero glow is decoration. It must never make a data table or a report harder to read.

## 2. Palette

| Role | Reference (sampled) | FURSA mapping |
| --- | --- | --- |
| Canvas | `#000` at edges, `#101414` in sections | `--canvas` `#000`, `--surface` `#0d0d0d` |
| Text, headline | `#f8f8f8` | `--ink` `#ededed` |
| Text, body | `~#c8c8c8` | `--muted` `#a3a3a3` (check contrast on glass) |
| Accent, neon | `~#36fc78` | `--glow-accent-neon` `#4cf0a0`, display text only |
| Accent, interactive | `~#2aa26c` | `--brand` `#5fc499` |
| Hairline | white at about 10% | `--glass-border` `#ffffff1a` |
| Highlight word in headline | pale green, a second lighter tint | `--brand-hover` `#7fd4ae` |

Use the neon tint for one highlighted word per headline at most. Buttons and links keep `--brand` so contrast stays predictable. Check text contrast on every glass card against the WCAG AA threshold. Several captions in the reference are too faint to pass.

## 3. Typography

- Reference: a clean grotesk, medium weight, tight tracking on headlines (about -0.04em), small low-contrast body.
- FURSA: keep IBM Plex Sans and its Arabic counterpart. The existing `hero-title` already uses `letter-spacing: -.045em` for Latin and a looser value for Arabic. Reuse that.
- Display scale: `--display-l` for hero and section headlines, `--display-xl` only for marquee text. Do not use display-xl for anything a user must read quickly.
- Headline pattern: two lines, second line carries the highlighted word (for example "Conquer the *market*" with the last word in green).

## 4. Surfaces and components

- **Glass card:** translucent white at 3 to 6% over the canvas, 1px border at 10%, radius 16px, blur 14px. On hover or active, the border turns accent and a soft outer glow appears. Frames: sheet 7 (feature cards), sheet 10 (FAQ).
- **Tabs and pills:** small pill row, active pill is solid white or light with dark text; inactive is ghost. Seen in the pricing section (sheet 4-5).
- **Comparison table:** header row of big numbers, one column highlighted with a green border and glow, rows in small grey type. Expandable with a "see more" pill. For FURSA this maps to the Free versus Founder table. Entitlements come from [PRICING.md](../../business/PRICING.md), never from the reference.
- **Accordion (FAQ):** thin full-width rows, plus icon at the end, green corner brackets as decoration. In RTL, the icon moves to the start side.
- **Buttons:** primary is a light pill with an icon chip; secondary is an outlined ghost. Both pairs sit side by side under headlines.
- **Counters:** large number with a small unit and a grey caption, ticking up when the section enters view. Only for real, sourced numbers. See the content rules below.
- **Footer:** big marquee text sliding over a visual, then three link columns, social icons, a contact email.

## 5. Light and atmosphere

- Hero: a soft green spotlight cone from the top edge, plus a few very faint floating symbols that drift. Use an SVG or CSS radial gradient, not video.
- Section haze: a low-opacity green radial gradient pooled at one corner or at the bottom edge, different per section so the page does not feel flat.
- Planet horizon: a large circle clipped at the bottom with a thin bright rim and small shooting stars. Works as a pure SVG or CSS element.
- Grid floor: a perspective grid in faint green for the timeline section.

## 6. Motion

Everything in the reference is tied to scroll position. Patterns to reproduce:

1. **Type-in:** hero headline reveals line by line. Reproduce with a mask reveal, not per-letter splitting (see RTL).
2. **Counter tick:** numbers count up when the section enters.
3. **Marquee text:** huge text translates horizontally as the user scrolls through the section.
4. **Pinned steps:** a section stays fixed while content swaps through steps 1 to 3 with crossfades.
5. **Card cycle:** one large card at a time fades in and out as you scroll (tier picker).
6. **Scale-up product shot:** a dashboard image starts tilted and small, then scales to fill the width.
7. **Staggered fade:** review cards and grids fade in with 60 to 120 ms offsets.

Suggested timing: reveal 700 ms, swaps 450 ms, hover 180 ms, easing `cubic-bezier(0.22, 1, 0.36, 1)`. Tokens are in `tokens.css`.

Implementation order for a solo founder, cheapest first: CSS gradients and glass cards, then CSS scroll-driven animations or IntersectionObserver reveals, then a small scroll library for pinned sections, and only then any 3D. Skip WebGL until the page proves it needs it.

## 7. RTL and Arabic

The product is Arabic-first, so check each effect:

- **No per-letter animation on Arabic.** Splitting Arabic text into characters breaks letter joining. Animate by line or by word, with a mask or opacity reveal.
- **No letter-spacing on Arabic.** Set it to 0. This is already how `globals.css` treats `:lang(ar)`.
- **Marquee direction:** in RTL, the scroll-linked marquee should run the opposite way. Use logical properties and flip the translate sign under `:dir(rtl)`.
- **Layout mirroring:** two-column splits (cube left, text right) swap sides. Use `inline-start` and `inline-end`, not left and right. Arrows and chevrons use the existing `.directional-icon` class.
- **Numbers:** use `bdi` and tabular numerals so digits stay stable inside Arabic text, as the existing CSS does.
- **Line height:** Arabic needs about 1.9, which the stylesheet already sets. Display-size Arabic headlines may need a larger line height than the Latin ones to avoid clipped diacritics.
- Test every section in `/ar` and `/en`, including the empty, error, and loading states.

## 8. Content rules for the sections

Pattern mapping from the reference to FURSA's real structure:

| Reference section | FURSA use |
| --- | --- |
| Hero, two-line headline plus two buttons | Home hero: the promise and the two entrances, "Help me find an opportunity" and "I already have an idea" |
| Stats counters | Market-context numbers only, each with a visible source and date (World Bank, ILOSTAT, OpenStreetMap). Never usage claims or demand claims |
| Pinned 3-step section | The loop **Discover, Evaluate, Validate, Decide**. That is four steps, so extend the pattern to four |
| Feature cards (2x2) | Four product principles: evidence-linked, bilingual, bounded AI, private by default |
| Pricing table with tabs | Free and Founder plans from PRICING.md. Tabs are not needed for two plans |
| Tier picker | Not needed for v1 |
| Reviews, rating badge, payouts, certificates | Do not mock. No fake testimonials or ratings. Add only real, permitted quotes later |
| Countdown, competition banner | Not needed |
| Timeline with pins | Optional: roadmap or methodology history, only with real dates |
| FAQ accordion | Yes: pricing, data sources, privacy, Arabic quality |
| Blog carousel | Later, when there are real posts |
| Footer with marquee | Yes, with the Arabic and English variants of the wordmark |

Per [AGENTS.md](../../../AGENTS.md): never present a synthetic seed or model output as evidence, keep unknown metrics null, and label example material DEMO. A glowing number is still just a number.

## 9. Assets: what to make, not copy

The reference's helix, ribbons, glass cube, coin ring, globe, tier artwork, and dashboard mockups are the source site's own art. Do not trace or reuse them. Original substitutes that fit FURSA:

- A simple wireframe or glass shape built from SVG, related to FURSA's brand mark.
- A soft gradient "aurora" background rendered as CSS or a short looping video.
- A dashboard image taken from FURSA's own real app UI, clearly marked DEMO if it shows sample data.
- Abstract light-line curves in SVG for the "who we are" section.

## 10. Performance and accessibility budget

- Keep the first view under a small, fixed JS and image budget. Lazy-load everything below the fold.
- Provide a static, readable layout with no scripts and no WebGL. Pinned sections must degrade to ordinary stacked sections.
- Honor `prefers-reduced-motion`: no marquee scrolling, no parallax, counters show their final value.
- Keyboard focus rings use the existing `3px solid var(--brand)` outline.
- Do not rely on colour alone for state. Active tabs and plans also differ by weight or an icon.
- Text over moving or glowing backgrounds needs a contrast check at the worst frame, not the average one.

## 11. Suggested adoption steps

1. Add `tokens.css` variables to `globals.css` under the existing dark selectors.
2. Build the home hero with the spotlight gradient and the two-line headline, in both locales.
3. Add the glass card and use it for the four principles.
4. Add the pinned four-step section for Discover, Evaluate, Validate, Decide.
5. Add the FAQ and the footer.
6. Only then consider scroll-linked marquee text and any illustration or 3D.

Record any accepted deviation from this spec in [DECISIONS_RISKS.md](../../delivery/DECISIONS_RISKS.md).
