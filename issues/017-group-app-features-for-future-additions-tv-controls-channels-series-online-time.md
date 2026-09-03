# 017 — Group app features for future additions (TV controls, channels/series, online time)

**Status**: Closed — spec landed + grouping implemented (see §4)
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

- [x] Documented grouping/navigation structure (can be a short spec note, not necessarily code).
- [x] If low-risk and small, implement the grouping directly; otherwise split into follow-up
      implementation tickets per group.
- [x] Exit criteria: a clear, written answer for "which group does a new feature belong in and
      where does its code/UI go" — so the next feature ticket doesn't have to re-decide this.

## 4. Grouping & Navigation Spec (resolved 2026-09-03)

### Navigation shape

The app is a single Activity (`MainActivity`) with one scrollable-height `ConstraintLayout`
screen, no Fragments, no bottom nav, no Compose. At this scale (three groups, ~10 controls
total) a stacked-cards layout is the right amount of navigation, not tabs or a bottom nav —
those would be over-engineering for a screen this small and are explicitly deferred to ticket
018 (visual design) if/when the control count grows enough to justify it. Each feature group is
one `MaterialCardView` on the home screen, stacked vertically in this order: **TV Controls** →
**Channels / Series** → **Online Time**. This was implemented directly (see below) since the
existing code was small enough (single 323-line Activity, single layout XML, no UI tests) to
restructure at low risk — no follow-up implementation tickets were needed.

### The three groups, and where new code/UI goes

- **TV Controls** — power on/off, media transport (play/pause), and future volume/input
  actions. WebOS/TV-protocol calls only (`core/.../WebOsTvClient.kt`, `SsapProtocol.kt`,
  `TvSocket.kt`, `WakeOnLan.kt`).
  - UI: `app/src/main/res/layout/activity_main.xml`, card `@+id/tvControlsCard`.
  - Activity code: `MainActivity.kt` — `onTurnOnClicked`/`onTurnOffClicked`/`onPlayClicked`/
    `onPauseClicked` and any new `on<Action>Clicked` following the same pattern.
  - **Rule for new features**: a new TV Controls action (e.g. volume up/down, input switch)
    adds a `Button` inside `tvControlsCard`'s `powerControlsRow`-style `LinearLayout` (or a new
    row if the existing rows are full) plus a handler method in `MainActivity.kt`, and any new
    device-protocol call goes in `core/.../WebOsTvClient.kt` (or a sibling core client if it's a
    different device/protocol).

- **Channels / Series** — deeplinks into specific apps/shows (Tagesschau, ARD Mediathek today;
  see issue 010's Tagesschau launcher bug). Relates to issue 010.
  - UI: `app/src/main/res/layout/activity_main.xml`, card `@+id/channelsCard`
    (`launcherControlsRow`).
  - Activity code: `MainActivity.kt` — `onTagesschauClicked`/`onArdClicked`, both routed through
    the shared `launchApp(appName, action)` helper.
  - **Rule for new features**: a new channel/show deeplink adds a `Button` to
    `channelsCard`'s `launcherControlsRow` (or a new row once it's full), a `launch<X>()` method
    on `WebOsTvClient` (or the relevant TV client) that returns a
    `CompletableFuture<Unit>`, and an `on<X>Clicked()` handler in `MainActivity.kt` that calls
    `launchApp(name) { tvClient.launch<X>() }` — this reuses the existing status/enable-disable
    plumbing instead of duplicating it.

- **Online Time** — FRITZ!Box bonus-time booking, WAN block/unblock, budget status. Relates to
  issue 009.
  - UI: `app/src/main/res/layout/activity_main.xml`, card `@+id/fritzCard`.
  - Activity code: `MainActivity.kt` — `onAddBonusTimeClicked`/`onBlockInternetClicked`/
    `onUnblockInternetClicked`/`refreshFritzStatus`.
  - Core: `core/.../FritzBoxTr064Client.kt`, `FritzCredentialsStore.kt`.
  - **Rule for new features**: a new FRITZ!Box/parental-control action (e.g. per-device time
    budgets, schedule editing) adds a button/row inside `fritzCard`, a handler in
    `MainActivity.kt` following the existing `setControlsEnabled` + status-text pattern, and any
    new TR-064 call in `FritzBoxTr064Client.kt`.

### What changed in this ticket

Split the former single `tvCard` (which mixed TV power controls with the Tagesschau/ARD
launcher buttons) into two cards — `tvControlsCard` (power, play/pause) and `channelsCard`
(Tagesschau, ARD) — added a `channels_series_title` string, and reordered the screen to
TV Controls → Channels/Series → Online Time (`fritzCard`, unchanged). No `MainActivity.kt`
control-ID references needed to change since only container/card IDs moved; only the
`activity_main.xml` structure and `strings.xml` changed. Verified with
`./gradlew :app:assembleDebug`, `./gradlew :core:test`, `go build ./...` / `go test ./...`
(all green), and `make install` (installed to attached device).
