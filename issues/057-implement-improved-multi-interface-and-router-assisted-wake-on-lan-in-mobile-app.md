# 057 — Implement improved multi-interface and router-assisted Wake-on-LAN in mobile app

**Status**: Closed
**Priority**: P1 (High)
**Severity**: Major
**Category**: Feature
**Related**: [006-research-feasibility-turn-on-example-tv-wake-on-lan.md](006-research-feasibility-turn-on-example-tv-wake-on-lan.md), [054-research-waking-webos-tv-from-cold-off-deep-standby-state.md](054-research-waking-webos-tv-from-cold-off-deep-standby-state.md)

---

## 1. Problem & Motivation

When the LG webOS TV is in deep standby or cold off, waking the TV from the mobile app can fail if the app only sends a single UDP Magic Packet to the Wi-Fi MAC address (`02:00:00:00:00:02`), because the TV cuts power to its Wi-Fi card during deep sleep.
However, our live testing in ticket 054 proved that:
1. The TV's wired Ethernet interface (`02:00:00:00:00:01`) maintains link power and wakes reliably from deep sleep.
2. Sending a router-level Wake-on-LAN request via FRITZ!Box TR-064 (`X_AVM-DE_WakeOnLANByMACAddress`) directly from the router switch wakes the TV even when wireless broadcast packets are dropped.

The Android mobile app needs these improvements so "Turn on TV" works reliably in all power states.

## 2. Technical Findings & Implementation Strategy

1. **Dual-Target MAC Broadcasting (`core/`)**:
   - In `WakeOnLan.kt` and `WebOsTvClient.kt`: Ensure Magic Packets are constructed and transmitted for all candidate MAC addresses (configured MAC, discovered Wi-Fi MAC `02:00:00:00:00:02`, and wired MAC `02:00:00:00:00:01`).
   - Send packet bursts to ports 9 and 7 across local broadcast addresses.
2. **Router-Assisted WoL Fallback via FRITZ!Box TR-064 (`app/` & `core/`)**:
   - Add `wakeOnLANByMACAddress(mac: String)` to `FritzboxClient.kt` in Kotlin `core/` using TR-064 `Hosts:1` (`X_AVM-DE_WakeOnLANByMACAddress`).
   - In `MainActivity.kt`: When the user taps "Turn on TV", send local UDP Magic Packets and simultaneously issue FRITZ!Box TR-064 Wake-on-LAN if router credentials are configured.
3. **TV Settings & Discovered Devices MAC Persistence**:
   - Store both `wifiMac` and `wiredMac` in `TvSettings` so discovery preserves both physical hardware addresses.

## 3. Implementation & Verification Plan

- [x] Implement `wakeOnLANByMACAddress(mac: String)` in `FritzboxClient.kt` (`core/src/main/kotlin/.../FritzboxClient.kt`). *(Implemented in `FritzBoxTr064Client.kt` in commit `58d20b8`; file name differs from the plan.)*
- [x] Update `TvSettings` and `TvSettingsStore` to retain dual MACs (`wifiMac`, `wiredMac`). *(`TvSettings.kt` plus `TvSettingsStoreImpl.kt`, commit `58d20b8`.)*
- [x] Update `MainActivity.kt` `onTurnOnClicked()` to broadcast dual-target Magic Packets and trigger FRITZ!Box router-level WoL. *(Commit `58d20b8`.)*
- [x] Add unit tests for TR-064 WoL request framing and multi-MAC WoL in `FritzboxClientTest.kt` and `WakeOnLanTest.kt`. *(Framing test in `FritzBoxTr064ClientTest.kt`; constants and multi-MAC smoke test in `WakeOnLanTest.kt`, commit `58d20b8`.)*
- [ ] Verify build with `make check` and deploy to connected Android test device `SP81B253A001353` with `make install`.

**Reconciliation note (issue 059)**: The first four items are verified against commit `58d20b8`. The last item has no recorded evidence: no `make check` or device install result is in the ticket or the commit history. It stays unchecked until someone records a build and install result.
