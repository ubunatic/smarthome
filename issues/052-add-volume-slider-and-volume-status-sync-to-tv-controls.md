# 052 — Add volume slider and volume status sync to TV controls

**Status**: In Progress
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [048-add-volume-controls-to-tv.md](048-add-volume-controls-to-tv.md), [051-fix-tv-volume-control-permissions-and-verify-across-go-cli-and-mobile-app.md](051-fix-tv-volume-control-permissions-and-verify-across-go-cli-and-mobile-app.md)

---

## 1. Problem & Motivation

Currently, the TV control card only offers discrete `Vol +` and `Vol -` buttons. Users adjusting the volume across larger ranges or wanting immediate visual feedback of the current audio level need:
1. A continuous Material volume slider (0–100%).
2. Real-time query or synchronization of the TV's current volume and mute status via webOS SSAP.
3. Debounced/throttled volume update requests during slider drag to prevent flooding the TV's WebSocket interface.

## 2. Technical Findings & Wire Protocol

1. **webOS SSAP Endpoints**:
   - **Set Volume**: `ssap://audio/setVolume` with payload `{"volume": <int 0..100>}`.
   - **Get Volume**: `ssap://audio/getVolume` returning `{"volume": <int 0..100>, "muted": <bool>, "scenario": "mastervolume_tv_speaker", ...}`.
   - **Set Mute**: `ssap://audio/setMute` with payload `{"mute": <bool>}`.
2. **Kotlin `core/` & Android App**:
   - Add `getVolume(): CompletableFuture<VolumeStatus>` and `setVolume(volume: Int): CompletableFuture<Unit>` to `WebOsTvClient.kt` and `SsapProtocol.kt`.
   - In `activity_main.xml`, add a Material Slider (or SeekBar) with volume percentage label and speaker/mute icon inside the Example TV card.
   - In `MainActivity.kt`, fetch current volume on card expansion/connection and wire slider drag listeners with debounce.
3. **Go CLI (`smarthome tv`)**:
   - Add `smarthome tv volume <0-100>` (and `smarthome tv get-volume` / `volume-get`) subcommands in `internal/cli/tv.go` and `internal/webos/client.go`.

## 3. Implementation & Verification Plan

- [ ] Add `setVolume` and `getVolume` SSAP URIs and client methods in Go (`internal/webos/client.go`) and Kotlin `core/` (`WebOsTvClient.kt`).
- [ ] Add `smarthome tv volume [level]` subcommands in `internal/cli/tv.go`.
- [ ] Add Material Slider UI component to `activity_main.xml` and wire handlers/state sync in `MainActivity.kt`.
- [ ] Add unit tests for `getVolume` and `setVolume` in Go (`client_test.go`) and Kotlin (`WebOsTvClientTest.kt`).
- [ ] Verify volume slider control on live TV (`192.0.2.120`) and install to Android test device (`SP81B253A001353`).
