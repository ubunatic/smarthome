# 021 — Query the foreground ARD app on the TV for its actual content URL/deeplink

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug / Research
**Related**: [010-fix-tagesschau-launcher-404.md](010-fix-tagesschau-launcher-404.md), [007-research-launching-ard-app-and-playing-tagesschau-streams.md](007-research-launching-ard-app-and-playing-tagesschau-streams.md)

---

## 1. Problem & Motivation

010's investigation session (2026-09-03, §4) hit a hard blind spot: every `ard.mediathek`
deep-link payload variant returned `returnValue: true` over SSAP, but nothing in the current
pairing/permission set can confirm what actually renders on the physical screen — `listLaunchPoints`
only exposes launcher metadata (icon, title, `launchPointId`), not the app's internal content URL,
and `getForegroundAppInfo` requires a permission tier not in the current pairing manifest, which
would force a new on-screen pairing approval.

This ticket picks up 010's own suggested next step (b): with the user manually opening the ARD
app / navigating to Tagesschau content on the TV live (already in progress as of filing this
ticket), query whatever webOS SSAP surfaces are actually available *while that app is in the
foreground* — even without re-pairing for `getForegroundAppInfo` — to see if the correct
content URL, deep-link target, or launch params can be observed directly rather than guessed at
blind, as 010's five guessed payload variants had to be.

## 2. Technical Specification / Questions to Investigate

- With the ARD Mediathek app open and navigated to Tagesschau content on the TV (user-driven,
  live), try any SSAP calls that might reveal in-app state without requiring a new pairing
  permission — e.g. re-check `listLaunchPoints`/`listApps` while the app is foregrounded (in case
  metadata differs from backgrounded state), and any other read-only introspection endpoints
  `SsapProtocol`/`WebOsTvClient` (core) or `internal/webos` (Go) already expose or could send as
  a one-off raw SSAP request (see 010 §4's temporary `raw` debug subcommand pattern — fine to
  reintroduce it as a temporary probe again here, remove afterward if not made permanent).
- If no read-only SSAP surface reveals the content URL, consider whether re-pairing with
  `getForegroundAppInfo`'s required permission tier is worth doing now, since the user is
  actively at the TV and can approve an on-screen pairing prompt live (previously impossible in
  earlier automated sessions with no one at the physical remote) — note in the ticket if this
  path was taken and what new permission scope was granted.
- Alternative/fallback: since SSAP may fundamentally not expose this, consider whether the
  correct Tagesschau deep-link/content ID can instead be found via ARD's own public
  documentation, the ARD Mediathek Android/iOS app's own deep-link scheme (if it uses a shared
  content-ID scheme with the webOS TV app), or by inspecting network traffic from the TV during
  manual navigation (out of scope unless straightforward — note if attempted).

## 3. Deliverables & Exit Criteria

- [ ] Attempt to query the foreground ARD app for its actual content URL/target while the user
      has it open live on the TV.
- [ ] Record findings in this ticket, whatever the outcome (a confirmed content URL/params to
      hand back to 010, or a documented dead end with reasoning).
- [ ] If a working deep-link target is found, hand it back to 010 (append a note there, don't
      duplicate the fix implementation here — 010 owns updating `MainActivity.kt`/
      `WebOsTvClient`).
- **Exit criteria**: either a concrete, confirmed content URL/deeplink target is found and
  handed to 010, or this ticket closes with a clear "not obtainable via SSAP without X" finding
  that saves the next attempt from re-treading the same dead ends.
