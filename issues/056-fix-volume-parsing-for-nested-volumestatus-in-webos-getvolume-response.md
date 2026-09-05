# 056 — Fix volume parsing for nested volumeStatus in webOS getVolume response

**Status**: In Progress
**Priority**: P1 (High)
**Severity**: Major
**Category**: Bug
**Related**: [048-add-volume-controls-to-tv.md](048-add-volume-controls-to-tv.md), [051-fix-tv-volume-control-permissions-and-verify-across-go-cli-and-mobile-app.md](051-fix-tv-volume-control-permissions-and-verify-across-go-cli-and-mobile-app.md), [052-add-volume-slider-and-volume-status-sync-to-tv-controls.md](052-add-volume-slider-and-volume-status-sync-to-tv-controls.md)

---

## 1. Problem & Motivation

When the user taps the discrete `Vol +` or `Vol -` buttons in the app (or when volume status is refreshed), the volume slider jumps to **0%**.
Similarly, running `smarthome tv get-volume` returns `0% (unmuted)`.

## 2. Technical Findings & Root Cause

1. **Wire Format of `ssap://audio/getVolume`**:
   LG webOS returns the volume integer and mute flag nested inside a `volumeStatus` object within the SSAP payload:
   ```json
   {
     "returnValue": true,
     "scenario": "mastervolume_tv_speaker",
     "volumeStatus": {
       "activeStatus": true,
       "adjustVolume": true,
       "maxVolume": 100,
       "mute": false,
       "soundOutput": "tv_speaker",
       "volume": 25
     }
   }
   ```
2. **Parsing Defect**:
   - In Go (`internal/webos/client.go`): `VolumeStatus` unmarshaled `Volume` and `Muted` directly from the top-level payload, where those fields do not exist, resulting in the default Go zero-value (`0`).
   - In Kotlin (`WebOsTvClient.kt`): `payload.optInt("volume", 0)` checked top-level keys only, returning default `0`.
   - In `MainActivity.kt`: When discrete volume adjustments complete, `refreshVolumeStatus()` reads `0` and resets `slider.value = 0f`.

## 3. Implementation & Verification Plan

- [ ] Support both nested `volumeStatus` and top-level fields in Go `VolumeStatus` unmarshaling (`internal/webos/client.go`).
- [ ] Support both nested `volumeStatus` (`volume`, `mute`/`muted`) and top-level fields in Kotlin `WebOsTvClient.getVolume()`.
- [ ] Update unit test assertions in Go (`client_test.go`) and Kotlin (`WebOsTvClientTest.kt`) with real webOS nested payload shapes.
- [ ] Verify live reading with `smarthome tv get-volume` on TV `192.0.2.120`.
- [ ] Verify slider behavior in Android companion app on device `SP81B253A001353`.
