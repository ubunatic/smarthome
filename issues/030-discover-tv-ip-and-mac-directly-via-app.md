# 030 — Discover TV IP and MAC directly via app

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md), [002-phase-1-turn-off-example-tv-lg-webos-tv.md](002-phase-1-turn-off-example-tv-lg-webos-tv.md), [006-research-feasibility-turn-on-example-tv-wake-on-lan.md](006-research-feasibility-turn-on-example-tv-wake-on-lan.md), [020-add-settings-gear-dialog-for-account-management-show-password-toggle.md](020-add-settings-gear-dialog-for-account-management-show-password-toggle.md)

---

## 1. Problem & Motivation

Currently, configuring TV control and Wake-on-LAN requires the user to manually discover and type the TV's IP address (or hostname) and MAC address into the settings dialog. Finding these values requires either router access (e.g. FRITZ!Box web interface), running CLI network tools (`arp`, `nmap`), or digging through TV system menus.

To make onboarding seamless, the Android app should be able to automatically discover the TV on the local network, resolve its IP and MAC address, and populate or update the settings directly with one tap (e.g., "Scan / Discover TV" button).

---

## 2. Technical Specification / Findings

### 2.1 Discovery Mechanisms for LG webOS TV

1. **SSDP / UPnP Multicast Search (Primary Discovery Protocol)**:
   - LG webOS TVs listen on SSDP multicast `239.255.255.250:1900`.
   - Sending an `M-SEARCH` packet with search target `urn:schemas-upnp-org:device:MediaRenderer:1` or `urn:lge-com:service:webos-second-screen:1` (or `ssdp:all`) yields response headers containing:
     - `LOCATION: http://<tv-ip>:<port>/...` (device description XML)
     - `USN`, `Server`, and often LG-specific device headers.
   - Fetching the device description XML from `LOCATION` reveals the friendly name (e.g., `"LG webOS TV"`, `"[LG] webOS TV OLED..."`), model number, and UDN/UUID.

2. **Resolving MAC Address**:
   - **Method A: SSAP System API Query**:
     Once connected to the TV's SSAP WebSocket (`ws://<ip>:3000/` or `wss://<ip>:3001/`), querying `ssap://com.webos.service.connectionmanager/getinfo` or `ssap://system/getSystemInfo` returns network interface details including the wired / wireless MAC address (`macAddress` / `wiredMac` / `wifiMac`).
   - **Method B: FRITZ!Box TR-064 Host Query**:
     If the user has configured FRITZ!Box credentials, calling `GetHostEntryByIP` or `X_AVM-DE_GetHostListPath` directly returns the device's MAC address and hostname recorded by the router.
   - **Method C: Device Description XML / SSDP Headers**:
     Some UPnP/DLNA profiles expose hardware MAC addresses or interface UUIDs in the device descriptor XML.

3. **Fallback: Subnet Port Probe**:
   - If UDP multicast is blocked by Wi-Fi AP isolation or IGMP snooping, scan the local `/24` subnet for open ports `3000`/`3001` (webOS SSAP handshake).

### 2.2 User Experience & UI Integration

- In `SettingsDialog` (or an initial setup / onboarding prompt), add a **"Discover TV"** / **"Scan Network"** action next to the TV Host and MAC input fields.
- Tapping the button launches a background discovery routine:
  1. Broadcasts SSDP M-SEARCH on the local Wi-Fi interface.
  2. Lists found webOS devices in a picker dialog if multiple TVs are found, or automatically selects the TV if only one is present.
  3. Resolves MAC address via SSAP / FRITZ!Box / UPnP and pre-fills both TV IP/Host and MAC address fields.
  4. Saves configuration to `TvSettingsStore`.

---

## 3. Implementation & Verification Plan

### Phase 1: Core Discovery Engine (`core/`)
- [ ] Implement SSDP M-SEARCH multicast discovery client in `core/` (pure Kotlin/JVM with UDP socket).
- [ ] Implement XML parser for UPnP device description to extract friendly name, model, and service URLs.
- [ ] Implement MAC address extraction via SSAP connection manager API / FRITZ!Box TR-064 client integration.
- [ ] Add unit tests with mock SSDP responses and XML device descriptions.

### Phase 2: Android App Integration (`app/`)
- [ ] Ensure necessary network permissions (`ACCESS_WIFI_STATE`, `CHANGE_WIFI_MULTICAST_STATE` / `MulticastLock`) in `AndroidManifest.xml`.
- [ ] Add "Discover TV" button in `DialogSettingsBinding` / `SettingsDialogFragment`.
- [ ] Show progress indicator / device selection dialog when scanning.
- [ ] Populate `editTvHost` and `editTvMac` upon selection and persist via `TvSettingsStore`.

### Phase 3: Verification
- [ ] Run unit tests: `./gradlew test` and `make check`.
- [ ] Test SSDP discovery on local network against real LG webOS TV.
- [ ] Verify discovery when TV is on, and verify proper error handling / hint when TV is offline or unreachable.
