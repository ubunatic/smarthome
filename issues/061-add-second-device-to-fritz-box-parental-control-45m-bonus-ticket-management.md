# 061 — Add second device to FRITZ!Box parental control +45m bonus ticket management

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Feature / UX
**Related**: [009-phase-2-fritzbox-kindersicherung-bonus-time.md](009-phase-2-fritzbox-kindersicherung-bonus-time.md), [017-group-app-features-for-future-additions-tv-controls-channels-series-online-time.md](017-group-app-features-for-future-additions-tv-controls-channels-series-online-time.md)

---

## 1. Problem & Motivation

The companion CLI and Android mobile app currently support managing FRITZ!Box parental controls (TR-064 bonus ticket allocation of +45m and WAN blocking/unblocking) for a single primary device (the configured TV).

The user has a second household device (referenced in FRITZ!Box web interface as `https://fritz.box/#/network/device/3630/homenet`) that also requires parental control online time management (+45m bonus time booking) alongside the primary TV.

Currently:
- The Android app's "Online Time" card hardcodes status display and bonus ticket actions for the primary TV.
- The companion CLI defaults to the TV IP/MAC from `config.json` unless overridden by `--ip` or `--mac` on every invocation.
- There is no configured second device profile or multi-device selector in the mobile UI or CLI configuration.

## 2. Technical Specification

1. **Device Identification**:
   - Resolve the target device corresponding to FRITZ!Box device node 3630 (determine its IP, MAC, and friendly name via FRITZ!Box TR-064 or user configuration).
2. **Configuration Support**:
   - Allow configuring secondary devices in `~/.config/smarthome/config.json` (or app-local `TvSettings`/`FritzSettings`) so multiple devices can be managed by alias or selection.
3. **Companion CLI**:
   - Support managing tickets for configured devices by alias/name (e.g. `smarthome fritzbox extend --device <name>` or `smarthome fritzbox bonus <device>`).
4. **Mobile App UI**:
   - Extend the "Online Time" card (or provide a device selector / toggle) to display status and book +45m bonus tickets for the second device as well as the primary TV.

## 3. Implementation & Verification Plan

- [ ] Identify network properties (IP/MAC/name) of device 3630 from FRITZ!Box or user input.
- [ ] Add companion CLI support for multi-device parental control targets in `config.json` and `cmd/fritzbox`.
- [ ] Extend Android app data model and UI in the Online Time section to support booking +45m bonus time for the second device.
- [ ] Verify TR-064 ticket booking and status query with headless unit tests and live device canary.

---

**Goal**:
`/goal Implement multi-device parental control bonus time management (+45m) for device 3630 in companion CLI and mobile app, or stop and report when blocked on device identification or permissions.`
