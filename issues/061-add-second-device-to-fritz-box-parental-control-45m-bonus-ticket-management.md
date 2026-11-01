# 061 — Add second device to FRITZ!Box parental control +45m bonus ticket management

**Status**: Closed — Add second device example-pc to parental control management in companion CLI and Android app
**Closed-By**: agy:flash38:med, session 8f624ac0-6a6a-4623-abfb-ad524d1391f1
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Feature / UX
**Related**: [009-phase-2-fritzbox-kindersicherung-bonus-time.md](009-phase-2-fritzbox-kindersicherung-bonus-time.md), [017-group-app-features-for-future-additions-tv-controls-channels-series-online-time.md](017-group-app-features-for-future-additions-tv-controls-channels-series-online-time.md)

---

## 1. Problem & Motivation

The companion CLI and Android mobile app currently manage FRITZ!Box parental controls (TR-064 bonus ticket allocation of +45m and WAN blocking/unblocking) solely for the configured TV.

The second household device (`https://fritz.box/#/network/device/3630/homenet`) has been identified:
- **Hostname**: `example-pc`
- **MAC**: `02:00:00:00:00:04`
- **Resolved IP**: `192.0.2.148`
- **FRITZ!Box Profile**: `filtprof8471` (Time Shared: `true`)

We need to support managing online time / booking +45m bonus tickets for this second device in both:
1. Companion CLI (`smarthome fritzbox extend --mac 02:00:00:00:00:04` or via configured named devices in `config.json`).
2. Android mobile app in the "Online Time" card (selecting between TV and `example-pc` or toggling targets for status and +45m bonus).

## 2. Technical Specification

1. **Companion CLI (`internal/cli/fritzbox.go`, `internal/fritzbox/config.go`, `internal/webos/config.go`)**:
   - Ensure `fritzbox extend` supports `--mac` in addition to `--ip` (resolving IP automatically via TR-064 `GetSpecificHostEntry` by MAC).
   - Support named secondary devices in `~/.config/smarthome/config.json` (e.g. `devices: {"example-pc": {"mac": "02:00:00:00:00:04"}}` or `--device example-pc`).
2. **Android App (`FritzBoxTr064Client.kt`, `MainActivity.kt`, `activity_main.xml`)**:
   - Update `FritzBoxTr064Client.kt` if needed to allow querying status and booking tickets by MAC (resolving host dynamically).
   - In `activity_main.xml` under `onlineTimeCard`, add a device selector (e.g. Material Button Toggle Group or Chips for "TV" vs "PC / example-pc").
   - In `MainActivity.kt`, query status and dispatch +45m ticket requests for the currently selected device.
   - Persist the selected device preference or secondary device config in SharedPreferences.

## 3. Implementation & Verification Plan

- [x] Support `--mac` on `smarthome fritzbox extend` (resolving IP automatically via MAC lookup).
- [x] Add device configuration / alias support in companion CLI.
- [x] Extend Android app `onlineTimeCard` with multi-device selector (TV / example-pc).
- [x] Implement multi-device status polling and +45m ticket booking in `MainActivity.kt`.
- [x] Verify with Go test suite (`go test ./...`), Gradle build (`./gradlew :app:assembleDebug :core:test`), and `make check`.

---

**Goal**:
`/goal Implement multi-device parental control bonus time management (+45m) for example-pc in companion CLI and mobile app, verify with automated checks and Go canary, and close issue 061.`
