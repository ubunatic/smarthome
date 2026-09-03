# 017 — Group app features for future additions (TV controls, channels/series, online time)

**Status**: Open
**Priority**: P3 (Low)
**Severity**: Trivial
**Category**: Architecture / UX
**Related**: [002-phase-1-turn-off-example-tv-lg-webos-tv.md](002-phase-1-turn-off-example-tv-lg-webos-tv.md), [009-phase-2-fritzbox-kindersicherung-bonus-time.md](009-phase-2-fritzbox-kindersicherung-bonus-time.md)

---

## 1. Problem & Motivation

The Android app currently grew feature-by-feature (turn-off from 002, bonus-time booking from
009) without an explicit grouping/navigation structure. As more capabilities land — direct
channel/deeplink launching (see 010's Tagesschau launcher bug), series/show shortcuts, online
time controls — a flat, ungrouped screen won't scale and will make it harder to add the next
feature without reshuffling the UI each time.

## 2. Technical Specification / Questions to Investigate

- Define logical feature groups up front, e.g.:
  - **TV Controls** (power on/off, volume, input — issue 002/006 line)
  - **Channels / Series** (deeplinks into specific apps/shows — issue 010 line)
  - **Online Time** (FRITZ!Box bonus-time booking, block/unblock — issue 009 line)
- Decide the navigation shape (tabs, sections on one screen, bottom nav) — kept lightweight,
  research-only decision at this stage, not a redesign (see 018 for visual design/mockup work).
- Identify where in the existing app module structure this grouping should live so future
  features (new channel deeplinks, new TV control actions) slot into an existing group instead
  of requiring new top-level screens each time.

## 3. Deliverables & Exit Criteria

- [ ] Documented grouping/navigation structure (can be a short spec note, not necessarily code).
- [ ] If low-risk and small, implement the grouping directly; otherwise split into follow-up
      implementation tickets per group.
- [ ] Exit criteria: a clear, written answer for "which group does a new feature belong in and
      where does its code/UI go" — so the next feature ticket doesn't have to re-decide this.
