# Theme reference: Glow Dark

Visual and motion reference for a possible FURSA marketing and landing theme. It is derived from a screen recording of a third-party landing page (a prop trading firm, saved as `Pin_on_Posts.mp4`, 99.7 s, 720x540, silent, no audio track).

**Status:** reference only. Nothing in `apps/web` imports or depends on this folder. `tokens.css` is a proposal and is not wired into `globals.css`.

## What is here

| Path | Purpose |
| --- | --- |
| [THEME.md](THEME.md) | The theme spec: palette, type, surfaces, motion, section patterns, and how each maps to FURSA |
| [tokens.css](tokens.css) | Proposed additive CSS variables, built on the existing dark palette |
| [SECTION_INDEX.md](SECTION_INDEX.md) | Timestamp index so any section can be found in the frames fast |
| `frames/` | 199 JPEGs, one every 0.5 s, 640 px wide, named `fNNN_tSSS.Ss.jpg` |
| `sheets/` | 13 contact sheets, 16 frames each (4x4), in the same order. Read these first, then open single frames for detail |

## How to use it (humans and coding agents)

1. Read [THEME.md](THEME.md) and [SECTION_INDEX.md](SECTION_INDEX.md).
2. To study a section, open the matching sheet, then the specific frames from `frames/`.
3. Build the theme from the existing tokens in `apps/web/src/app/globals.css`. Add the extra tokens from `tokens.css` only when a section needs them.

## Rules that override this reference

These come from [AGENTS.md](../../../AGENTS.md) and [PROJECT_CONTEXT.md](../../../PROJECT_CONTEXT.md):

- This is a visual reference, not a content reference. Do not copy the source site's copy, numbers, logo, illustrations, 3D art, or brand name. All assets in FURSA must be original.
- Every number, testimonial, review badge, payout, country count, or price seen in the frames is the source site's content. None of it is FURSA evidence. Unknown metrics stay null or unknown.
- Arabic RTL and English LTR must both work. Several effects in the reference break in Arabic. See the RTL section of THEME.md.
- Respect `prefers-reduced-motion`, and keep a working static layout when scripts or WebGL fail.
- Examples and mock data in any theme demo are labeled DEMO.
