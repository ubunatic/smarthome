# 012 — Add manual refresh button and periodic auto-refresh for FRITZ!Box budget

**Status**: In Progress
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md), [009-phase-2-fritzbox-kindersicherung-bonus-time.md](009-phase-2-fritzbox-kindersicherung-bonus-time.md), [011-go-fritzbox-tr064-bonus-time-client.md](011-go-fritzbox-tr064-bonus-time-client.md)

---

## 1. Problem & Motivation

The FRITZ!Box Kindersicherung status display in the Android app only queries on `onCreate()` (or immediately after adding bonus time). Users need:
1. A manual **Refresh** button on the "TV Online Budget" card to query the latest minutes anytime without restarting the app.
2. An **onStart() / onResume()** refresh trigger whenever the user returns to the app.
3. Periodic polling / auto-refresh (e.g. every 60s while the activity is in the foreground) so the remaining time and active ticket duration stay accurate without manual intervention.

## 2. Technical Specification

- **UI Update**:
  - Add a refresh icon/button (or small "Refresh" button) in `activity_main.xml` within the `fritzCard` header next to `TV Online Budget`.
- **Lifecycle & Periodic Handler**:
  - In `MainActivity.kt`:
    - Refresh in `onResume()` when the app enters the foreground.
    - Set up a lifecycle-safe `Handler` / runnable (or coroutine flow / timer) that ticks every 60 seconds while the activity is resumed, calling `refreshFritzStatus()`.
    - Stop the handler in `onPause()` to prevent battery drain or background network calls.
- **Visual Feedback**:
  - Disable refresh button while querying, show a subtle indication that a refresh is in progress.

## 3. Implementation & Verification Plan

- [ ] Add refresh button in `activity_main.xml` inside `fritzCard`.
- [ ] Add strings in `strings.xml` (`refresh_budget`, `refreshing_budget`).
- [ ] Wire manual refresh click listener in `MainActivity.kt`.
- [ ] Add `onResume()` and `onPause()` lifecycle hooks for automatic 60s periodic polling.
- [ ] Test headless suite (`make test`).
- [ ] Deploy APK via `make install` for user verification on phone.
