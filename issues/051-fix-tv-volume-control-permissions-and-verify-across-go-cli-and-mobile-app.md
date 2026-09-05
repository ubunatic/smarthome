# 051 — Fix TV volume control permissions and verify across Go CLI and mobile app

**Status**: Closed
**Priority**: P1 (High)
**Severity**: Major
**Category**: Bug
**Related**: [048-add-volume-controls-to-tv.md](048-add-volume-controls-to-tv.md), [002-phase-1-turn-off-example-tv-lg-webos-tv.md](002-phase-1-turn-off-example-tv-lg-webos-tv.md)

---

## 1. Problem & Motivation

When adjusting volume (Volume Up, Volume Down, Mute) from either the Go CLI (`smarthome tv volume-up` / `volume-down`) or the Android mobile companion app, the LG webOS TV rejects the SSAP request with:
```
401 insufficient permissions
```
Users cannot adjust the TV volume from either client.

## 2. Technical Findings & Root Cause

1. **Missing `CONTROL_AUDIO` in Manifest**:
   In both Go (`internal/webos/ssap.go`) and Kotlin (`core/.../SsapProtocol.kt`), the registration manifest requested `CONTROL_VOLUME` instead of the canonical webOS SSAP permission `CONTROL_AUDIO` (as documented in `hobbyquaker/lgtv2` and `aiowebostv`).
2. **Client Key Permission Caching**:
   webOS binds granted permissions to the `client-key` created during the initial pairing prompt. When permissions are added or fixed in the manifest, clients paired with an older permission set continue to be restricted until re-paired with the updated manifest.

## 3. Implementation & Verification Plan

- [x] Add `CONTROL_AUDIO` and related standard audio permissions to the registration manifest in Go (`internal/webos/ssap.go`) and Kotlin (`core/.../SsapProtocol.kt`).
- [x] Add automatic stale key invalidation on `401 insufficient permissions` in `internal/webos/client.go` and `core/.../WebOsTvClient.kt`.
- [x] Verify pairing handshake and re-pair Go CLI with the live TV (`192.0.2.120`).
- [x] Test volume up, volume down, and mute commands on live TV with Go CLI.
- [x] Verify Kotlin `core/` and Android `app/` unit tests and build.
- [x] Run `make check` and install/verify on connected mobile device `SP81B253A001353`.
