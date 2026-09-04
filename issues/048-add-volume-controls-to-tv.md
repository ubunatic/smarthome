# 048 — Add Volume Up / Down / Mute controls to TV

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [002-phase-1-turn-off-example-tv-lg-webos-tv.md](002-phase-1-turn-off-example-tv-lg-webos-tv.md), [041-unify-go-cli-into-smarthome-companion-app-with-cobra.md](041-unify-go-cli-into-smarthome-companion-app-with-cobra.md)

---

## 1. Problem & Motivation

Users controlling their TV from the dashboard card or CLI need to adjust the volume (volume up, volume down, mute/unmute) in addition to power and play/pause media controls.

## 2. Technical Specification / Findings

1. **webOS SSAP Audio URIs & Permissions**:
   - Manifest permissions: Include `"CONTROL_VOLUME"` (or `"READ_VOLUME_STATUS"`).
   - SSAP endpoints:
     - Volume Up: `ssap://audio/volumeUp`
     - Volume Down: `ssap://audio/volumeDown`
     - Set Volume: `ssap://audio/setVolume` with `{"volume": <0..100>}`
     - Mute: `ssap://audio/setMute` with `{"mute": true/false}`
     - Get Volume: `ssap://audio/getVolume`
2. **Kotlin `core/` & Android App**:
   - Add `volumeUp()`, `volumeDown()`, and `setMute(mute: Boolean)` to `WebOsTvClient.kt` & `SsapProtocol.kt`.
   - Add Volume Up (`Vol +`) and Volume Down (`Vol -`) (and Mute) buttons to the Example TV card in `activity_main.xml` and wire handlers in `MainActivity.kt`.
3. **Go Companion CLI (`smarthome tv`)**:
   - Add `smarthome tv vol-up` (or `volume-up`, `volup`, `vol+`) and `smarthome tv vol-down` (or `volume-down`, `voldown`, `vol-`) in `internal/cli/tv.go` and `internal/webos/client.go`.

## 3. Implementation & Verification Plan

- [x] Add SSAP volume URIs and client methods in `core/` (`WebOsTvClient.kt`) and `internal/webos/client.go`.
- [x] Add Volume Up and Volume Down buttons to the TV card in `activity_main.xml` and wire in `MainActivity.kt`.
- [x] Add `smarthome tv volup` / `voldown` / `mute` subcommands in `cmd/smarthome/` (`internal/cli/tv.go`).
- [x] Add unit tests for volume request shapes in Kotlin (`WebOsTvClientTest.kt`) and Go (`client_test.go`, `cli_test.go`).
- [x] Verify with `make check` and install to connected device `SP81B253A001353` with `make install`.
