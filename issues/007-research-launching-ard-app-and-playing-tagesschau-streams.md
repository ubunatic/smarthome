# 007 — Research launching ARD app and playing Tagesschau streams

**Status**: Resolved
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Architecture
**Related**: [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md), [004-add-play-pause-button-to-pause-device-playback.md](004-add-play-pause-button-to-pause-device-playback.md)

---

## 1. Problem & Motivation

Users want a one-click way to launch German news on Example TV (LG webOS TV) — specifically launching the ARD app (ARD Mediathek / Sportschau / Tagesschau) and initiating playback for:
- "tagesschau 24" livestream
- "tagesschau (aktuelle Sendung / 20:00 Ausgabe)"
- "tagesschau in 100 Sekunden"

We evaluated:
1. How to discover installed apps on Example TV via SSAP (`ssap://com.webos.applicationManager/listLaunchPoints` or `ssap://com.webos.applicationManager/listApps`).
2. The exact `appId` of the installed ARD app and Tagesschau app.
3. Whether webOS `ssap://system.launcher/launch` or `ssap://system.launcher/open` accepts deep-link payload parameters (such as `contentId`, URL, or query) to jump directly into Tagesschau 24 / specific episodes, or if alternative mechanisms are available.

## 2. Technical Findings & Live Canary Verification

### 2.1 SSAP Permissions Manifest
- Manifest was updated in both Go (`internal/webos/ssap.go`) and Kotlin (`core/src/main/kotlin/.../SsapProtocol.kt`) to include:
  - `READ_INSTALLED_APPS`
  - `LAUNCH`
  - `LAUNCH_WEBAPP`
- Verified against live Example TV at `198.51.100.50`: Pairing handshake and token generation succeeded seamlessly with these permissions.

### 2.2 Installed Apps Discovered on Example TV
Live query via `ssap://com.webos.applicationManager/listLaunchPoints` revealed 29 launch points. The German TV / news related apps installed on Example TV are:
- **`ard.mediathek`**: Title "ARD Mediathek" (Version installed, icon `.../AppIcon.png`)
- **`tagesschau`**: Title "Tagesschau" (Standalone dedicated Tagesschau webOS app, icon `.../26147740401561093_1_80x80_webos.png`)
- **`de.zdf.app.zdfm3`**: Title "ZDFmediathek"
- **`de.kika.tvplayer.lge`**: Title "KiKA Player"
- **`com.webos.app.browser`**: Web Browser (has `appLock` badge; direct external launch returns `500 Application error`)
- **`youtube.leanback.v4`**: YouTube (has `appLock` badge; direct external launch returns `500 Application error`)

### 2.3 App Launching Behavior (`ssap://system.launcher/launch`)
- **Native ARD App Launch**:
  - `example-tv launch ard.mediathek` -> `{"returnValue":true,"id":"ard.mediathek","sessionId":"YXJkLm1lZGlhdGhlaw=="}`
  - TV immediately displays the ARD Mediathek home dashboard.
- **Native Tagesschau App Launch**:
  - `example-tv launch tagesschau` -> `{"returnValue":true,"id":"tagesschau","sessionId":"dGFnZXNzY2hhdQ=="}`
  - TV immediately launches the dedicated Tagesschau TV app.

### 2.4 Deep Linking & Parameter Inspection
1. **App Parameter Handling**:
   - Testing `ssap://system.launcher/launch` with `{"id": "tagesschau", "params": {"target": "..."}}` or `contentId` launches the app successfully, but neither `ard.mediathek` nor `tagesschau` webOS apps process arbitrary external content deep links (they start at the app's standard TV UI entry point).
   - `ssap://system.launcher/open` with URLs returns `500 Application error` because web browser launching is locked by webOS security / parental controls (`appLock` badge on `com.webos.app.browser`).
2. **Tagesschau Public API & Direct Stream Endpoints**:
   - The Tagesschau public API (`https://www.tagesschau.de/api2u/channels`) provides live, up-to-date HLS and MP4 URLs for all major Tagesschau broadcasts without authentication:
     - **tagesschau24 Livestream**:
       - `https://tagesschau-live.ard-mcdn.de/tagesschau/live/hls/de/master.m3u8`
     - **tagesschau in 100 Sekunden**:
       - HLS: `https://adaptive.tagesschau.de/i/video/2026/0902/.../master.m3u8`
       - MP4: `https://tagesschau-progressive.ard-mcdn.de/video/2026/0902/...webxl.h264.mp4`
     - **tagesschau (Aktuelle 20:00 Sendung)**:
       - HLS: `https://adaptive.tagesschau.de/i/video/2026/0902/.../master.m3u8`
       - MP4: `https://tagesschau-progressive.ard-mcdn.de/video/2026/0902/...webxl.h264.mp4`
     - **tagesthemen**:
       - HLS: `https://adaptive.tagesschau.de/i/video/2026/0902/.../master.m3u8`

### 2.5 Architecture Recommendations for Smarthome Client
1. **One-Click News App Launch**:
   - Add a dedicated button/action in the smarthome UI to launch either `tagesschau` or `ard.mediathek` directly via `ssap://system.launcher/launch`. This is 100% reliable, requires no app unlock PIN, and takes the user straight to the big-screen TV app.
2. **Direct Stream Media Player Fallback**:
   - For direct, zero-click playback of Tagesschau in 100s or Tagesschau 24 stream (bypassing TV app navigation), `ssap://media.viewer/open` or DIAL/DLNA casting the Akamai/MCDN HLS stream can be evaluated in a follow-up ticket.

## 3. Implementation & Verification Plan

- [x] Query Example TV live via Go probe for installed apps (`listLaunchPoints`) and find ARD / Tagesschau app IDs.
- [x] Test launching the ARD app via `ssap://system.launcher/launch`.
- [x] Test deep linking or passing content IDs / stream URLs into the launcher for Tagesschau 24, aktuelle Ausgabe, and 100 Sekunden.
- [x] Document findings, feasibility, and required SSAP permissions in this ticket.
