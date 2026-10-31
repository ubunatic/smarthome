# 018 — Create a mockup for a better app design/style

**Status**: Closed — mockup published, see §4.
**Priority**: P3 (Low)
**Severity**: Trivial
**Category**: UX / Design
**Related**: [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md), [017-group-app-features-for-future-additions-tv-controls-channels-series-online-time.md](017-group-app-features-for-future-additions-tv-controls-channels-series-online-time.md)

---

## 1. Problem & Motivation

The app was built functionality-first (turn off the TV, then bonus-time booking) with no visual
design pass — it works, but has never had a deliberate look. Now that 017 is defining the
feature grouping (TV Controls / Channels-Series / Online Time), it's worth producing an actual
visual mockup before further screens get bolted on ad hoc.

## 2. Technical Specification / Questions to Investigate

- Produce a mockup (static image set or an interactive HTML/Figma-style prototype) covering the
  grouped screens from 017, once that grouping is settled.
- Consider the household context: this is a family-facing utility app (parent controlling a
  kid's screen time / TV), so legibility, quick-glance status (is the TV on/off, how much bonus
  time is left), and low cognitive load matter more than visual flourish.
- Decide on a small design system (palette, type, spacing) consistent enough to carry forward
  into future screens rather than restyling per-feature.

## 3. Deliverables & Exit Criteria

- [x] A concrete mockup artifact (image(s) or interactive prototype) covering the app's current
      + near-term planned screens.
- [x] A short design-token summary (palette/type/spacing) other tickets can reuse.
- [ ] Exit criteria: mockup is reviewed and either approved as the target style or revised once
      based on feedback — not an open-ended iteration loop.

**Reconciliation note (issue 059)**: The last item needs the owner's review of the mockup. No review is recorded in the repo, so it stays unchecked.

## 4. Mockup & Design Tokens

**Artifact**: https://claude.ai/code/artifact/0b655239-8063-4334-8f64-16f8acb89b06 —
"Example TV Control", a static HTML mockup showing the app's current three-group structure
(TV Controls → Channels & Series → Online Time, per issue 017 §4) as a phone-frame mockup with
realistic example data (Example TV OFF, 23/45 min bonus time used, 2 tickets left, Tagesschau/
ARD Mediathek shortcuts), alongside a design-token reference panel. Both light and dark themes
are implemented.

**Token summary**:
- **Palette** (6 named tokens): `ink` #1B2430 (text / dark ground), `paper` #E9EFEE (page
  ground), `signal` #1E7D78 (accent — primary actions), `amber` #B36A16 (bonus-time meter & CTA),
  `moss` #2F6B47 (semantic state — reachable/unblocked), `clay` #A83F34 (semantic state —
  off/blocked). Dark theme redefines all six with brighter/lighter values on a near-black ground;
  the two state colors (moss/clay) are reserved for device/network status and never reused
  decoratively.
- **Type**: "Big Shoulders Display" (condensed, bold) for card titles and the page heading, used
  sparingly like control-panel signage; "IBM Plex Sans" for body copy and button labels; "IBM Plex
  Mono" for every number — status pills, the bonus-time budget line, timestamps — so digits stay
  tabular and don't jitter as a countdown updates.
- **Layout**: a single-column, stacked-card phone mockup mirroring `activity_main.xml`'s real
  structure 1:1 (three `MaterialCardView`-equivalent cards in the 017-defined order), spaced on a
  4px step scale, with one shared card radius (16px) and shadow so grouping reads consistently;
  a token-reference panel sits alongside it for reuse by future tickets.

**Rationale**: this is a parent-facing household utility checked at a glance, often mid-argument
about screen time — so the design leans on high-contrast state pills (on/off, blocked/unblocked),
a tabular-numeral bonus-time meter, and a restrained condensed display face for headings rather
than any illustrative or playful treatment; the accent (`signal`, a muted teal reminiscent of an
old CRT glow) stays reserved for primary actions so it doesn't compete with the semantic
moss/clay status colors that actually need to be scanned fastest. This is a starting point for
future visual polish, not a final locked design — see the mockup's own closing note on what to
carry into `colors.xml` first if this direction is approved.
