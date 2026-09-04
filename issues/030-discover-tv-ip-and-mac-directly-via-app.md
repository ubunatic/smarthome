# 030 — Discover TV IP and MAC directly via app

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md), [002-phase-1-turn-off-example-tv-lg-webos-tv.md](002-phase-1-turn-off-example-tv-lg-webos-tv.md), [006-research-feasibility-turn-on-example-tv-wake-on-lan.md](006-research-feasibility-turn-on-example-tv-wake-on-lan.md), [020-add-settings-gear-dialog-for-account-management-show-password-toggle.md](020-add-settings-gear-dialog-for-account-management-show-password-toggle.md)

---

## 1. Problem & Motivation

Currently, configuring TV control and Wake-on-LAN requires the user to manually discover and type the TV's IP address (or hostname) and MAC address into the settings dialog. Finding these values requires either router access (e.g. FRITZ!Box web interface), running CLI network tools (`arp`, `nmap`), or digging through TV system menus.

To make onboarding seamless, the Android app should be able to automatically discover the TV on the local network, resolve its IP and MAC address, and populate or update the settings directly with one tap (e.g., "Scan / Discover TV" button).

---

## 2. Technical Specification & Canary Findings

### 2.1 Canary Discovery Probe Findings
- Probed SSDP multicast on `239.255.255.250:1900` with targets `urn:schemas-upnp-org:device:MediaRenderer:1` and `urn:lge-com:service:webos-second-screen:1`.
- Responded with `LOCATION` (HTTP device descriptor XML) and `DLNADeviceName.lge.com: Example TV%2055`.
- UPnP device descriptor XML parsed friendly name (`Example TV 55`), model (`LG Smart TV` / `OLED55C16LA`), and manufacturer (`LG Electronics.`).
- Querying SSAP endpoint `ssap://com.webos.service.connectionmanager/getinfo` returned network interface details containing `wifiInfo.macAddress` (`02:00:00:00:00:02`) and `wiredInfo.macAddress` (`02:00:00:00:00:01`). Note: SSAP registration manifest required permission `READ_NETWORK_STATE`.

---

## 3. Implementation & Verification Summary

### Phase 1: Core Discovery Engine (`core/` & Go CLI)
- [x] Implemented Go canary probe (`scripts/canary_discover/main.go`) and Go discovery library / CLI (`internal/webos/discovery.go`, `cmd/example-tv discover`).
- [x] Implemented SSDP M-SEARCH multicast discovery client in pure Kotlin/JVM (`TvDiscoveryClient` in `core/src/main/kotlin/com/ubunatic/smarthome/core/TvDiscovery.kt`).
- [x] Implemented XML parser for UPnP device description (`UpnpDeviceDescriptionParser`).
- [x] Implemented SSAP network info and MAC address extraction in `WebOsTvClient` (`resolveMacAddresses()`, `getConnectionInfo()`).
- [x] Added unit tests for `SsdpPacket`, `UpnpDeviceDescriptionParser`, `TvDiscoveryClient`, and `WebOsTvClient` MAC resolution.

### Phase 2: Android App Integration (`app/`)
- [x] Added `CHANGE_WIFI_MULTICAST_STATE` permission in `AndroidManifest.xml` and acquired `MulticastLock` during network discovery.
- [x] Added "Scan / Discover TV" button and scan progress indicator in `DialogSettingsBinding` / `dialog_settings.xml`.
- [x] Wired discovery in `MainActivity.kt` `showSettingsDialog`: auto-fills TV IP/Host and MAC address when single TV is found, or presents a picker dialog if multiple TVs are detected.

### Phase 3: Verification
- [x] Verified headless unit tests with `./gradlew :core:test`.
- [x] Verified full build and check suite with `make check` (`go test -v ./...`, `./gradlew :core:test`, `reuse lint`, legal compliance checks).
- [x] Tested live SSDP discovery against real TV on the local network (`example-tv discover`).
