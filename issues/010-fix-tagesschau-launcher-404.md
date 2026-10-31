# 010 — Fix Tagesschau launcher button (returns 404 in ARD app)

**Status**: Closed — decided against a deep-link fix (SSAP-based approaches exhausted per §4.5;
remaining options were separate, unconfirmed research or a materially different investigation).
Removed the "Tagesschau" button from the app instead, per §4.5 option (b). See §5.
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**: [007-research-launching-ard-app-and-playing-tagesschau-streams.md](007-research-launching-ard-app-and-playing-tagesschau-streams.md), [008-add-tagesschau-and-ard-launcher-buttons.md](008-add-tagesschau-and-ard-launcher-buttons.md)

---

## 1. Problem & Motivation

In issue 008, two launcher buttons were added to the Android dashboard and Go CLI: "ARD Mediathek" (`ard.mediathek`) and "Tagesschau" (`tagesschau`).

During on-device testing:
- **"ARD MEDIATHEK" button works**: launches the ARD Mediathek app cleanly on Example TV.
- **"TAGESSCHAU" button fails**: the TV opens an ARD/web view showing a **404 Not Found** error
  page. Confirmed (2026-09-03) this is an **ARD-branded 404**, not a generic webOS/system error —
  i.e. the request does reach an ARD-operated endpoint/app shell, which then reports the specific
  route/content as not found. This supports the root-cause theory below (legacy `tagesschau`
  webOS app hitting a deprecated ARD-hosted endpoint) over an alternative theory of the app
  failing to launch or resolve any ARD host at all.

## 2. Technical Specification / Findings

- **Root Cause Analysis**:
  - The installed `tagesschau` launch point on this webOS TV appears to be an older legacy web-app wrapper whose hosted web endpoint was deprecated or moved by ARD/Tagesschau (producing an internal 404 HTTP error when loaded by webOS).
  - ARD has consolidated most standalone TV apps into the central `ard.mediathek` portal.
- **Potential Fixes**:
  1. **Direct ARD Deep Link / Query**: Investigate how `ard.mediathek` handles direct routing to the Tagesschau channel or Tagesschau 24 stream within the ARD Mediathek app (e.g. `{"id": "ard.mediathek", "params": {"contentId": "...", "target": "..."}}`).
  2. **Direct HLS Media Playback**: Use `ssap://media.viewer/open` with the confirmed Tagesschau 24 live stream URL (`https://tagesschau-live.ard-mcdn.de/tagesschau/live/hls/de/master.m3u8`), bypassing the legacy `tagesschau` webOS app completely.
  3. **App Update Check**: Check if the TV's LG Content Store has an updated version of the Tagesschau app or if ARD officially discontinued it in favor of ARD Mediathek.

## 3. Implementation & Verification Plan

- [x] Inspect webOS `tagesschau` app metadata/manifest on the TV to see what URL it attempts to load.
- [x] Test launching `ard.mediathek` with query parameters pointing directly to Tagesschau / Tagesschau 24.
- [x] Test direct media player launch (`ssap://media.viewer/open`) with the MCDN Tagesschau stream.
- [ ] Update `MainActivity.kt` and `WebOsTvClient` once the working mechanism is confirmed. — **not done, no working mechanism confirmed yet.**
- [ ] Verify on-device by pressing the Tagesschau button.

**Reconciliation note (issue 059)**: Both open items are superseded by the §5 decision. The Tagesschau button was removed instead of fixed. Verified: `git grep -i tagesschau -- app/src` returns no matches. No work is left, so the boxes stay unchecked.

## 4. Investigation Session (2026-09-03, continued)

**Environment**: Example TV was reachable this session (`198.51.100.50`, existing paired
client-key reused, no on-screen pairing prompt needed). Probed live via the Go CLI
(`cmd/example-tv`), temporarily adding a `raw <ssap-uri> [params-json]` debug subcommand plus
a matching `Client.Request` helper in `internal/webos/client.go` to send arbitrary SSAP requests
for investigation; both were removed again afterward (`git checkout`) since they were only useful
for this one-off probing session — no permanent CLI changes were made or are needed for this
ticket's current state.

### 4.1 Launch point metadata (`listLaunchPoints`)
- `tagesschau`: `installTime: 1639261555` (2021-12-11) — an old install, consistent with the
  "legacy/deprecated app" theory.
- `ard.mediathek`: `installTime: 1697393260` (2023-10-15) — installed ~2 years later.
- Neither launch point entry exposes the underlying web endpoint/URL the app loads — webOS SSAP's
  `listLaunchPoints`/`listApps` only return launcher metadata (icons, title, `launchPointId`,
  `params: {}`), not the app's internal content URL. No `getAppInfo`-equivalent SSAP call was
  found that would reveal this without deeper (unavailable) access to the TV filesystem/manifest.
  `ssap://com.webos.applicationManager/getForegroundAppInfo` exists but requires a permission
  (`CONTROL_MOUSE_AND_KEYBOARD`-tier or similar) not in our current pairing manifest — adding it
  would force a *new* on-screen pairing prompt requiring a human to press "Allow" on the physical
  remote, which is not available in this environment.

### 4.2 `ard.mediathek` with Tagesschau-targeted params
Tried several plausible payload shapes via `ssap://system.launcher/launch`:
`{"contentId":"tagesschau"}`, `{"target":"tagesschau24"}`, `{"channel":"tagesschau24"}`,
`{"params":{"target":"live/tagesschau24"}}`, `{"target":"https://www.ardmediathek.de/live/tagesschau24"}`.
All returned `{"returnValue":true,"id":"ard.mediathek",...}` — **identical to a plain, param-less
launch**, matching issue 007 §2.4's finding that `ard.mediathek` ignores unrecognized launch
params and just opens its default home screen. SSAP gives no way to distinguish "deep-linked
successfully" from "ignored the params and opened the home screen" — **this could not be
confirmed or ruled out visually**, since this environment has no screenshot/foreground-content
introspection capability and no camera/eyes on the physical TV screen.

### 4.3 Direct HLS playback (`ssap://media.viewer/open`)
- Confirmed the stream URL from the ticket is still live: `curl` from this machine returned
  `HTTP 200`, `content-type: application/vnd.apple.mpegurl` for
  `https://tagesschau-live.ard-mcdn.de/tagesschau/live/hls/de/master.m3u8`.
- `ssap://media.viewer/open` with just `{"target": "<HLS URL>"}` (no `mimeType`) failed with
  `1 Invalid appId specified OR Unsupported Application Type: com.webos.app.photovideo` — the
  media viewer routes to a photo/video app not equipped (or not installed) for remote live HLS.
- Adding `"mimeType":"application/vnd.apple.mpegurl"` or `"video/mp4"` changed the error to a
  generic `500 Application error` — the same failure mode issue 007 §2.4 saw for
  `com.webos.app.browser`/`youtube.leanback.v4`, both of which carry an `appLock` badge. This
  suggests the media viewer's handling of arbitrary remote streaming URLs is locked by the same
  parental-control mechanism on this TV.
- Conclusion: **direct HLS playback via `ssap://media.viewer/open` does not appear viable** on
  this TV as configured — every payload shape tried either hit an app-type mismatch or the
  generic 500 lock error. `ssap://system.launcher/open` with the same URL separately timed out
  waiting for a response (consistent with 007's browser-lock finding, just surfacing as a hang
  instead of an immediate 500).

### 4.4 What remains unknown / genuinely unresolved
- **No mechanism was confirmed to work.** All `returnValue:true` responses only confirm the SSAP
  request was accepted, not what actually renders — the original bug report itself notes the
  broken `tagesschau` launch *also* returns success at the SSAP level and only shows the 404 once
  a human looks at the screen. The same blind spot applies to every probe in §4.2/§4.3 this
  session: nothing here can be treated as "fixed" without a human confirming on the physical
  screen.
- Next steps for whoever picks this up: (a) have a human on-site watch the TV while running the
  `ard.mediathek` param variants in §4.2 to see whether any of them actually deep-link vs. just
  open the home screen; (b) consider re-pairing with `READ_INSTALLED_APPS`+foreground-app-info
  permissions (requires physical remote access to approve the new pairing prompt) to get a
  post-launch signal; (c) if no ARD-side deep link exists, treat "Tagesschau" as effectively
  non-functional and consider retiring the button / pointing it at plain `ard.mediathek` instead,
  pending product decision.

**Status stays Open** — no code changes were made to `MainActivity.kt`/`WebOsTvClient.kt`/
`SsapProtocol.kt` this session, since no working replacement mechanism could be confirmed.
`./gradlew :app:assembleDebug :core:test` and `go build ./...`/`go test ./...` were run and pass
(no functional changes, nothing to regress).

## 4.5 Live, human-confirmed follow-up (2026-09-03, issue 021)

021 picked this up with the user physically at the TV — able to both watch the screen and
approve any pairing prompt, closing the blind spot §4.4 identified. Findings (full detail in
021):

- Every `ard.mediathek` launch-param variant tried (`target: "tagesschau24"`, full
  `https://www.ardmediathek.de/live/tagesschau24` URL) landed on the **ARD Mediathek home
  screen**, confirmed on-screen — **not** the Tagesschau stream. This upgrades §4.2's
  `returnValue:true`-only finding to a real, human-confirmed negative result: the app ignores
  these launch params entirely, on both warm and cold launch.
- `getForegroundAppInfo`'s permission gap was closed (added `READ_RUNNING_APPS` to
  `internal/webos/ssap.go`, kept in the codebase) and confirmed reachable, but it only returns
  `{"appId": "ard.mediathek", "windowId": "", "processId": ""}` — no content ID or URL, even
  while the app was genuinely showing live Tagesschau content the user had navigated to
  manually.

**This closes off every known SSAP avenue.** 021 is closed as a confirmed dead end. Remaining
options for this ticket, in rough order of effort: (a) research ARD Mediathek's own mobile-app
deep-link/content-ID scheme for something that might coincidentally work on webOS too — separate,
unconfirmed research; (b) give up on deep-linking and either retire the Tagesschau button or
repoint it at plain `ard.mediathek` (lands on its home screen rather than a 404 — a strict
improvement even without a real fix, letting the user navigate manually from there); (c) capture
actual network traffic from the TV during manual navigation to observe what request the app
itself makes internally — a materially different investigation approach not yet tried. This
ticket stays **Open**, now with SSAP-based approaches exhausted rather than merely unconfirmed.

## 5. Resolution (2026-09-03): removed the Tagesschau button

Decided against pursuing options (a) or (c) from §4.5 (both separate, open-ended investigations
with no confirmed payoff) and took option (b): removed the "Tagesschau" launcher button from the
app entirely rather than keep shipping a broken 404. The ARD Mediathek button remains and now
takes the full width of what was previously a two-button row, since it's the only entry left in
that "Channels & Series" group.

**Changed**:
- `app/src/main/res/layout/activity_main.xml` — removed the `tagesschauButton` `Button`; the
  remaining `ardButton` now uses `layout_width="match_parent"` instead of sharing a weighted row.
- `app/src/main/kotlin/com/ubunatic/smarthome/app/MainActivity.kt` — removed the
  `tagesschauButton` click-listener wiring, its `setControlsEnabled` reference, and the
  `onTagesschauClicked()` handler.
- `app/src/main/res/values/strings.xml` — removed the now-unused `launch_tagesschau` string.
- Left `WebOsTvClient.launchTagesschau()` (core), `internal/webos.Client.LaunchTagesschau` (Go),
  and the `example-tv tagesschau` CLI subcommand in place — these are lower-level capabilities
  not exposed through the broken UI button; removing them wasn't asked for and would be
  broader scope than "remove the button from the app."

**Verified**: `./gradlew :app:assembleDebug :core:test` — BUILD SUCCESSFUL. Installed to the
attached device via `make install` — succeeded.
