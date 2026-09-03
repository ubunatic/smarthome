# 021 — Query the foreground ARD app on the TV for its actual content URL/deeplink

**Status**: Closed — dead end, confirmed live with human eyes on the TV. `getForegroundAppInfo`
now works (added `READ_RUNNING_APPS` to the pairing manifest — the TV granted it silently, no
new on-screen prompt needed) but only returns `{"appId":"ard.mediathek","windowId":"","processId":""}`,
no content/URL info. Combined with live confirmation that `system.launcher/launch` params are
ignored on both warm (app already foregrounded) and cold (app freshly closed then relaunched)
launches, every known SSAP avenue for discovering or driving the deep-link target is exhausted.
See §4.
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

- [x] Attempt to query the foreground ARD app for its actual content URL/target while the user
      has it open live on the TV.
- [x] Record findings in this ticket — a documented dead end, see §4.
- [x] Handed the negative result back to 010 (see that ticket's updated §4.5).
- **Exit criteria met**: `getForegroundAppInfo` was reached (permission gap closed) and confirmed
  to expose no content-level info; no working deep-link target exists to hand back. This is now a
  clear, saved-for-the-record "not obtainable via SSAP" finding.

## 4. Live investigation (2026-09-03, user at the TV)

With the user physically at the TV and able to both observe the screen and approve any pairing
prompt, this session re-ran 010 §4's blind SSAP probes with real visual confirmation for the
first time, plus one new capability:

1. **User manually opened ARD Mediathek and navigated to live Tagesschau content** (confirmed
   on-screen — this is the ground truth the rest of the session was checked against).
2. **Warm relaunch test**: with Tagesschau content already showing, `go run ./cmd/example-tv ard`
   (plain `ard.mediathek` launch, no params) was sent. **Result: stayed on the Tagesschau stream**
   — i.e. launching an already-foregrounded app is just a no-op foreground-bring, not a
   navigation command. This alone doesn't confirm or rule out param-driven deep-linking.
3. **Close + cold-launch test, no params**: `ssap://system.launcher/close {"id":"ard.mediathek"}`
   confirmed on-screen to actually close the app (TV went to its home screen). Then
   `ssap://system.launcher/launch {"id":"ard.mediathek"}` (no params) was sent.
   **Result: landed on the ARD Mediathek home screen**, not Tagesschau — expected baseline.
4. **Close + cold-launch test, `params.target = "tagesschau24"`**: same close/relaunch cycle,
   this time with `{"id":"ard.mediathek","params":{"target":"tagesschau24"}}`.
   **Result: landed on ARD home screen — identical to the no-params case.** This is the first
   *human-confirmed* (not just blind-`returnValue:true`) evidence that `ard.mediathek` ignores
   this launch param entirely, upgrading 010 §4.2's inconclusive finding to a confirmed one.
5. **Close + cold-launch test, `params.target` = full URL**
   (`https://www.ardmediathek.de/live/tagesschau24`): same cycle. **Result: also landed on ARD
   home**, not the stream. Confirms the app does not treat a full mediathek.de URL as a content
   target via this launch param either.
6. **`getForegroundAppInfo` permission gap closed**: 010 §4.1 found this SSAP call fails with
   `401 insufficient permissions` under the existing pairing manifest. Added `READ_RUNNING_APPS`
   to `internal/webos/ssap.go`'s `permissions` list (an educated guess based on webOS SDK
   permission-group naming, not documentation confirmed in-session) and re-ran the same client —
   **it worked immediately, no new on-screen pairing prompt appeared** (the TV silently extended
   the existing trusted client-key's grant rather than requiring re-approval, at least on this
   firmware). Response, captured while the user had manually navigated back to live Tagesschau
   content: `{"appId":"ard.mediathek","returnValue":true,"windowId":"","processId":""}` — **no
   content ID, URL, or any sub-app-level state**, only confirms which app is foregrounded. This
   permission is being kept in the codebase (real, working, harmless capability gain for future
   use) even though it didn't solve this ticket's actual question.

**Conclusion**: every SSAP surface this project has access to — `listLaunchPoints`, `listApps`,
`system.launcher/launch` params (multiple variants, now human-confirmed ignored), and
`getForegroundAppInfo` (newly reachable) — has been tried, and none exposes or lets us drive the
specific Tagesschau content within `ard.mediathek`. The temporary `raw` SSAP debug subcommand and
`Client.Request` helper added for this live session were removed again afterward (matching 010
§4's investigation-only pattern); the `READ_RUNNING_APPS` permission addition was kept.

**Recommendation for 010**: this SSAP-only line of investigation is exhausted. Remaining options
are non-SSAP: (a) inspect ARD Mediathek's own mobile-app deep-link scheme / public API for a
content ID scheme that might coincidentally work on webOS too (unconfirmed, would need separate
research), (b) accept the Tagesschau button cannot deep-link and either retire it or repoint it
at plain `ard.mediathek` (lands on home screen, user navigates manually from there — strictly
better than the current 404), or (c) inspect actual network traffic from the TV during manual
navigation (packet capture) to observe what request the app itself makes — a materially different
investigation approach than anything tried so far.
