# 008 — Add Tagesschau and ARD launcher buttons to Android app and Go CLI

**Status**: In Progress
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md), [004-add-play-pause-button-to-pause-device-playback.md](004-add-play-pause-button-to-pause-device-playback.md), [007-research-launching-ard-app-and-playing-tagesschau-streams.md](007-research-launching-ard-app-and-playing-tagesschau-streams.md)

---

## 1. Problem & Motivation

Following the research in issue 007, Example TV has both `tagesschau` (dedicated Tagesschau TV app) and `ard.mediathek` (ARD Mediathek) installed. Users want a quick, one-tap launcher in the Android app and a convenient CLI command to launch Tagesschau or ARD directly on the TV without needing the physical remote control.

## 2. Technical Specification / Findings

- **Discovered App IDs (Issue 007)**:
  - Tagesschau: `tagesschau`
  - ARD Mediathek: `ard.mediathek`
- **SSAP Protocol**:
  - Request: `ssap://system.launcher/launch` with payload `{"id": "<appId>"}`.
  - Manifest permissions (`LAUNCH`, `LAUNCH_WEBAPP`) are already wired into `SsapProtocol.kt` and `internal/webos/ssap.go`.
- **Go CLI**:
  - Expose `LaunchApp(id string)` on `webos.Client`.
  - Add CLI subcommands `example-tv tagesschau` and `example-tv ard` (or `example-tv launch <appId>`).
  - Add Makefile targets `make example-tv-tagesschau` and `make example-tv-ard`.
- **Kotlin `core/`**:
  - Expose `launchApp(appId: String)` on `WebOsTvClient`, plus convenience methods `launchTagesschau()` and `launchArd()`.
  - Add unit tests in `WebOsTvClientTest.kt`.
- **Android App**:
  - Add launcher row to `activity_main.xml` with "Tagesschau" and "ARD" buttons.
  - Wire click handlers in `MainActivity.kt` to launch the selected app and update the status line cleanly.
  - Disable controls while request is in flight.

## 3. Implementation & Verification Plan

- [ ] Implement `LaunchApp(ctx, appId)` in Go `internal/webos/client.go` with unit tests.
- [ ] Add CLI commands in `cmd/example-tv/main.go` and Makefile shortcuts.
- [ ] Implement `launchApp(appId)` in Kotlin `core/` (`WebOsTvClient.kt`) with unit tests.
- [ ] Add Tagesschau and ARD buttons to `activity_main.xml` and wire in `MainActivity.kt`.
- [ ] Build and verify tests (`make test`).
- [ ] Deploy APK via `make install`. User tests buttons directly on phone.
