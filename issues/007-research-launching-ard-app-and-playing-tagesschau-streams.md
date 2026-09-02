# 007 — Research launching ARD app and playing Tagesschau streams

**Status**: In Progress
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

We need to evaluate:
1. How to discover installed apps on Example TV via SSAP (`ssap://com.webos.applicationManager/listLaunchPoints` or `ssap://com.webos.applicationManager/listApps`).
2. The exact `appId` of the installed ARD app (e.g. `de.ard.mediathek`, `com.ard.mediathek`, or similar).
3. Whether webOS `ssap://system.launcher/launch` or `ssap://system.launcher/open` accepts deep-link payload parameters (such as `contentId`, URL, or query) to jump directly into Tagesschau 24 / specific episodes, or if HbbTV / YouTube / browser video stream links are cleaner alternatives.

## 2. Technical Specification / Findings

### 2.1 LG webOS Launcher & App APIs
- **Listing Apps**:
  - `ssap://com.webos.applicationManager/listLaunchPoints` returns an array of installed launch points with `id`, `title`, and `icon`.
  - Requires permission: `READ_INSTALLED_APPS` or `LAUNCH`.
- **Launching Apps**:
  - `ssap://system.launcher/launch` takes `{"id": "<appId>", "params": { ... }}`.
  - Requires permission: `LAUNCH` (and `LAUNCH_WEBAPP` if launching web apps).
- **Deep Linking / Content Playback**:
  - `ssap://system.launcher/open` takes `{"target": "<url>"}` (e.g. `https://...` or custom app scheme).
  - ARD Mediathek webOS app may support deep link parameters or URL scheme `ardmediathek://...`.
  - Alternative: YouTube app (`youtube.leanback.v4`) launching Tagesschau live stream video ID.
  - Alternative: Direct media playback `ssap://media.viewer/open` or browser launch with direct HLS / HbbTV stream.

## 3. Implementation & Verification Plan

- [ ] Query Example TV live via Go probe for installed apps (`listLaunchPoints`) and find ARD / Tagesschau app IDs.
- [ ] Test launching the ARD app via `ssap://system.launcher/launch`.
- [ ] Test deep linking or passing content IDs / stream URLs into the launcher for Tagesschau 24, aktuelle Ausgabe, and 100 Sekunden.
- [ ] Document findings, feasibility, and required SSAP permissions in this ticket.
