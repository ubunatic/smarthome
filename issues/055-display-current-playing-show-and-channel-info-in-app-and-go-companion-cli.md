# 055 — Display current playing show and channel info in app and Go companion CLI

**Status**: Closed — resolved in 1a91eff
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [004-add-play-pause-button-to-pause-device-playback.md](004-add-play-pause-button-to-pause-device-playback.md), [048-add-volume-controls-to-tv.md](048-add-volume-controls-to-tv.md), [052-add-volume-slider-and-volume-status-sync-to-tv-controls.md](052-add-volume-slider-and-volume-status-sync-to-tv-controls.md)

---

## 1. Problem & Motivation

Users looking at the Example TV dashboard or CLI want to know what is currently playing on the TV (e.g. current TV show/program name, channel name, or active streaming media title).
Currently, the app only indicates whether the TV is On/Off, without providing program or channel context.

## 2. Technical Findings & Wire Protocol

1. **webOS SSAP Endpoints**:
   - **Current Channel & Program**: `ssap://tv/getCurrentChannel`
     - Response: `{"channelName": "Das Erste HD", "channelNumber": "1", "programName": "Tagesschau", ...}`
   - **Current Program Info / EPG**: `ssap://tv/getChannelCurrentProgramInfo`
     - Response: Detailed current program name, start time, end time, and description.
   - **Foreground App Info**: `ssap://com.webos.applicationManager/getForegroundAppInfo`
     - Response: `{"appId": "ard.mediathek", "windowId": "...", ...}`
   - **Media Playback Status**: `ssap://media.controls/getPlaybackStatus`
2. **Go Companion CLI (`smarthome tv`)**:
   - Add `smarthome tv now` (or `smarthome tv current`, `smarthome tv show`, `smarthome tv channel`) subcommand to fetch and display the current foreground app, channel, and program title.
3. **Android App (`MainActivity`)**:
   - Query current channel/program/app info when TV status is refreshed (or on card expand).
   - Display current show title (e.g. "Now: *Tagesschau* (Das Erste HD)" or "App: ARD Mediathek") in the TV control card.

## 3. Implementation & Verification Plan

- [x] Probe `ssap://tv/getCurrentChannel`, `ssap://tv/getChannelCurrentProgramInfo`, and `ssap://com.webos.applicationManager/getForegroundAppInfo` live with Go companion.
- [x] Implement `GetCurrentChannel()` / `GetForegroundApp()` client methods in Go (`internal/webos/client.go`) and Kotlin `core/` (`WebOsTvClient.kt`).
- [x] Add `smarthome tv now` subcommand to `internal/cli/tv.go`.
- [x] Add currently playing text indicator to `activity_main.xml` and wire in `MainActivity.kt`.
- [x] Add unit tests for payload parsing in Go and Kotlin.
- [x] Run `make check` and verify on live TV (`192.0.2.120`) and device `SP81B253A001353`.
