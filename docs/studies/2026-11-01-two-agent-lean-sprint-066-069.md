---
kind: sprint
date: 2026-11-01
tickets: [066, 067, 068, 064, 069]
---

# Lean sprints 066-069: debug builds, icons, MAC removal, crash fix

Host: Opus 5.5 as non-coding PM. Developer for every ticket: Haiku 5.5 at
medium effort (owner's choice), one fresh session per ticket, plan-only first
turn, no Searcher (each plan turn did the discovery).

| Ticket | Result | Commits | Dev rating |
|---|---|---|---|
| 066 debug/release signing split | `make install` works without release keystore; `.debug` app side by side | 54013be | 5 |
| 067 DEV badge on debug icon | amber badge, debug-only resources | 904811b | 5 |
| 068 editable SVG icons + `make icons` | Go converter `internal/iconsvg`, release + badge composition, deterministic | 4516348..dc63362 | 4 |
| 064 remove household MACs | no identifiers in tracked files; no-MAC hint; QR shares both MACs | 41128c6..ea29f9f | 4 |
| 069 crash on Android 10 | `exceptionallyCompose` replaced; lint `NewApi` + core Java 8 guard | 5a42cbd, 5e64da7 | 5 |

## What worked

- A plan-only first turn found the real risks before any edit. For 064 it
  showed that TV wake worked only through the hardcoded MACs and that the
  secret scan also checks git history.
- The host checked the evidence itself: path data in the icon diffs, `tv on`
  run with an empty config, the phone's crash log, screenshots.
- Haiku at medium effort finished each ticket in 4-10 minutes.

## What went wrong

- 064 removed the fallback MACs, and the owner's next real use hit a crash from
  061 (069). It had not shown before because the debug app never had FRITZ!Box
  credentials. Lint was able to catch it, but nothing ran lint. Fixed by putting
  lint in `make check`.
- 024 was closed as "history sanitized", yet the history scan still fails
  (filed as 070). A closed ticket's claim is not proof; re-run its check.
- "It doesn't work" turned out to be the phone on a different Wi-Fi subnet.
  Recorded in [Android.md](../Android.md).
- Icon geometry was copied 1:1 into SVG, including a wave outside the launcher
  safe zone. The owner fixed it by hand in Inkscape; a warning is filed as 073.

## Follow-ups

070 (history scan, needs owner decision), 071 (flaky QR test), 072 (PC device
config), 073 (icon safe-zone warning).
