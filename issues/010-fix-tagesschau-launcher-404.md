# 010 — Fix Tagesschau launcher button (returns 404 in ARD app)

**Status**: Open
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

- [ ] Inspect webOS `tagesschau` app metadata/manifest on the TV to see what URL it attempts to load.
- [ ] Test launching `ard.mediathek` with query parameters pointing directly to Tagesschau / Tagesschau 24.
- [ ] Test direct media player launch (`ssap://media.viewer/open`) with the MCDN Tagesschau stream.
- [ ] Update `MainActivity.kt` and `WebOsTvClient` once the working mechanism is confirmed.
- [ ] Verify on-device by pressing the Tagesschau button.
