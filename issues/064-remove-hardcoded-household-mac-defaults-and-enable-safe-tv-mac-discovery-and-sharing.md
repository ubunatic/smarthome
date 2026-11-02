# 064 — Remove hardcoded household MAC defaults and enable safe TV MAC discovery and sharing

**Status**: Closed — Done in 41128c6, fc94389, 2bd7f46, ea29f9f: no hardcoded household MACs/hosts in tracked files; secret-scan working-tree steps clean (history step left to 024); tv on without MAC fails with discovery hint; QR share carries both MACs. Owner confirmed on MUN5T19509000138: MACs imported via QR share, pairing accepted, TV control works. Follow-up: PC target has no app config UI.
**Priority**: P1 (High)
**Severity**: Major
**Category**: Security / Privacy / Architecture
**Related**: [024-sanitize-repository-history-before-public-release.md](024-sanitize-repository-history-before-public-release.md), [058-sanitize-device-identifiers-from-public-facing-docs-and-studies.md](058-sanitize-device-identifiers-from-public-facing-docs-and-studies.md), [057-implement-improved-multi-interface-and-router-assisted-wake-on-lan-in-mobile-app.md](057-implement-improved-multi-interface-and-router-assisted-wake-on-lan-in-mobile-app.md)

---

## 1. Problem & Motivation

The build and release gate `make secret-scan` (`scripts/check-secret-scan.sh`) currently fails because real household hardware MAC addresses (`02:00:00:00:00:03` and `02:00:00:00:00:02`) remain hardcoded in source code and unit tests:
- `core/src/main/kotlin/com/ubunatic/smarthome/core/WakeOnLan.kt` (`DEFAULT_OLED_WIRED_MAC`, `DEFAULT_OLED_WIFI_MAC`)
- `internal/webos/wol.go` (`DefaultOledWiredMAC`)
- Multiple unit tests in `core/` and `internal/`

Hardcoding personal device MACs as fallback defaults leaks private household data and breaks the secret scanner.

Instead of hardcoded hardware MACs, the application should:
1. Rely exclusively on dynamically discovered MACs or user-configured MACs.
2. Enable seamless, safe discovery of both wired and Wi-Fi MACs directly from the TV (via SSDP discovery and SSAP `connectionmanager/getinfo`).
3. Support exporting and sharing these MACs safely across devices via terminal/mobile QR codes (`smarthome tv share` / Settings QR code) and `smarthome://` URIs without embedding them in public codebase repositories.

## 2. Technical Specification

1. **Remove Hardcoded MAC Constants**:
   - In `core/src/main/kotlin/com/ubunatic/smarthome/core/WakeOnLan.kt`:
     - Remove `DEFAULT_OLED_WIRED_MAC` and `DEFAULT_OLED_WIFI_MAC`, or replace with RFC/documentation example values (e.g. `02:00:00:00:00:01` / `02:00:00:00:00:02`) clearly labeled as documentation placeholders.
   - In `internal/webos/wol.go`:
     - Remove or sanitize `DefaultOledWiredMAC`.
   - Update all unit tests (`WakeOnLanTest.kt`, `FritzBoxTr064ClientTest.kt`, `WebOsTvClientTest.kt`) to use generic documentation MACs (`02:00:00:00:00:xx`).
2. **Safe Discovery & Dynamic Resolution**:
   - Ensure `TvDiscoveryClient` and SSAP `connectionmanager/getinfo` populate `wifiMac` and `wiredMac` into `TvSettings` upon initial setup or discovery.
   - Fall back to the user's explicitly configured MAC in `TvSettings` / `config.json` rather than falling back to hardcoded physical constants.
3. **Safe Export & Sharing**:
   - Ensure `smarthome tv share` (terminal QR code) and the mobile app's QR share dialog (`showTvConfigQrFor`) serialize both `wifiMac` and `wiredMac` into the encrypted/plain configuration payload.
   - Ensure the companion app scanning flow imports both MACs seamlessly.
4. **Scanner & Release Verification**:
   - Run `make secret-scan` and verify it passes with 0 findings.
   - Run `make release-canary` and `make check`.

## 3. Implementation & Verification Plan

- [ ] Sanitize or remove hardcoded MAC constants from `core/.../WakeOnLan.kt` and `internal/webos/wol.go`.
- [ ] Update Kotlin and Go unit tests to use documentation MAC placeholders (`02:00:00:00:00:xx`).
- [ ] Verify TV discovery (`TvDiscoveryClient`) and QR sharing (`TvSettings`) preserve wired & Wi-Fi MACs safely.
- [ ] Verify `make secret-scan` passes cleanly with no violations.
- [ ] Verify `make check` passes.

---

**Goal**:
`/goal Remove all hardcoded household MAC defaults from source and tests, ensure safe dynamic discovery and QR sharing of MACs, verify make secret-scan passes, and close issue 064.`

## Decision

- Milestones per dev plan: M1 Go (remove defaults, error with discovery hint when no MAC, `TvConfig` gains WifiMAC/WiredMAC saved by `tv discover`, share carries both), M2 Kotlin core (same + `TvConfigQrCodec`), M3 Android (no-MAC hint string, QR share and scan import carry both MACs), M4 scan hygiene.
- Compact `tv1:` QR stays primary-MAC only (038 wants it short); URI gets `w=`/`r=`, JSON gets `wifiMac`/`wiredMac`.
- M4 approved: replace real MACs and the household /24 host addresses in `issues/*.md` (closed tickets too), source and tests with `02:00:00:00:00:xx` / `192.0.2.x`. Includes the example-pc MAC/IP in `internal/webos/config.go`.
- Acceptance is scoped to the working tree: `make secret-scan` working-tree steps clean. The git-history step keeps failing until history is rewritten under 024; that rewrite needs the owner's explicit go and is not part of 064.
- Expected owner action after the change: with the TV on, run `smarthome tv discover` once and run discovery in the app once, so the MACs are saved; `tv on` without a saved MAC now fails with a hint instead of using the hardcoded one.

## Delivery (M1-M4)

- M1 Go (41128c6, fc94389), M2/M3 Kotlin+Android (2bd7f46, combined for compile), M4 sanitize (ea29f9f).
- Host check: no real MAC or household LAN address left in tracked files; `make secret-scan` working tree clean, history step fails as expected (024); `tv on` with empty config prints the discovery hint; make test/check exit 0 (dev).
- Open before close: live run with the TV on (`smarthome tv discover`, app discovery) to confirm both MACs are saved and `tv on` wakes the TV. TV was off during the sprint.
- Known regression: the PC target (formerly built-in example-pc) now needs to be saved in config; the app has no UI for it yet.
