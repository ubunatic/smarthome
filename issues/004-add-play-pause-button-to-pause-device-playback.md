# 004 — Add play/pause button to pause device playback

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md), [002-phase-1-turn-off-example-tv-lg-webos-tv.md](002-phase-1-turn-off-example-tv-lg-webos-tv.md), [003-standalone-host-side-cli-to-turn-off-example-tv.md](003-standalone-host-side-cli-to-turn-off-example-tv.md)

---

## 1. Problem & Motivation

Now that basic pairing and power-off control for Example TV (LG webOS TV) are functional, users need active media control from the app and CLI while watching content. A common daily use case is quickly pausing or resuming playback (e.g. streaming videos, live TV, music, or media apps) without having to reach for the physical remote.

Furthermore, **Play/Pause significantly improves the development and verification loop**:
- Once the TV is powered off, it cannot be reached over WebSocket (turning it back on requires Wake-on-LAN / Magic Packet or physically pressing the TV remote/power button).
- Verifying the app's connectivity and commands via `turnOff` forces manual intervention to power the TV back on each cycle.
- Testing against Play/Pause (or playback commands) allows non-destructive, rapid end-to-end iteration while keeping the TV online.

## 2. Technical Specification / Findings

- **LG webOS SSAP Media Controls**:
  - SSAP provides dedicated media control endpoints:
    - Play: `ssap://media.controls/play`
    - Pause: `ssap://media.controls/pause`
    - (Optionally Stop: `ssap://media.controls/stop`)
  - Permissions required: `READ_RUNNING_APPS` or standard media playback permissions (`CONTROL_INPUT_MEDIA_PLAYBACK` / default app permissions). Need to verify if `permissions` list in manifest requires `CONTROL_INPUT_MEDIA_PLAYBACK` or `CONTROL_TV_MEDIA`.
  - Alternatively, key simulation via input socket or `ssap://media.controls/*`.
- **Core / Shared Layer**:
  - Expose `play()` and `pause()` (or a toggle `playPause()` if playback status can be queried via `ssap://media.controls/getPlaybackStatus` or subscription) on `WebOsTvClient` in Kotlin (`core/`) and Go (`internal/webos`).
- **Android App UI**:
  - Add Play/Pause button controls to the Example TV card on the Home dashboard (`MainActivity`).
  - Update UI state to reflect sent command and handle errors gracefully.
- **Go CLI**:
  - Add `play` and `pause` subcommands to `cmd/example-tv` (e.g., `example-tv play`, `example-tv pause`).

## 3. Implementation & Verification Plan

- [x] Verify necessary SSAP permissions and command shape for media play/pause (`ssap://media.controls/play` and `ssap://media.controls/pause`).
- [x] Implement `play()` and `pause()` methods in Go `internal/webos` and CLI commands in `cmd/example-tv`.
- [x] Implement `play()` and `pause()` in Kotlin `core/` (`WebOsTvClient.kt`) and add unit tests (`WebOsTvClientTest.kt`).
- [x] Add Play/Pause button UI in `app/src/main/res/layout/activity_main.xml` and wire up click handlers in `MainActivity.kt`.
- [x] Verify functionality against live TV device (playing media on YouTube / Netflix / media player on Example TV, verifying pause/play).
- [x] Run headless test suite (`make test`) and ensure all checks pass.

### Verification (2026-09-02)

- **Permissions Discovery**:
  - Probing `ssap://media.controls/pause` with only power permissions returned `401 insufficient permissions`.
  - Added `"CONTROL_INPUT_MEDIA_PLAYBACK"` to `permissions` array in the registration manifest (`SsapProtocol.kt` and `internal/webos/ssap.go`).
  - TV accepted the updated manifest cleanly without requiring physical re-pairing.
- **Go Implementation & CLI**:
  - Implemented `Play()` and `Pause()` in `internal/webos/client.go`.
  - Added CLI subcommands `go run ./cmd/example-tv play` and `pause`.
  - Tested live against Example TV (`198.51.100.50`): returned `{"returnValue": true}` immediately.
- **Android App & Core**:
  - Implemented `play()` and `pause()` in `WebOsTvClient.kt`. Added unit tests in `WebOsTvClientTest.kt` (11/11 passing).
  - Added `android:usesCleartextTraffic="true"` to `AndroidManifest.xml` and `connectTimeout(5s)` in `OkHttpTvSocket.kt`.
  - Added `PLAY` and `PAUSE` buttons side-by-side in `activity_main.xml` and wired click listeners in `MainActivity.kt`.
  - Installed debug APK onto connected physical phone (`SP81B253A001353`).
  - Tapped `PAUSE` and `PLAY`: commands executed successfully, updating status indicator to `ON` and clearing status cleanly.
- **Test Suite**:
  - `make test` executes both `:core:test` (11 tests) and `test-go` (6 tests) — all passing green.

