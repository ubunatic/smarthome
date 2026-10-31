# 006 — Research feasibility of turning on Example TV (Wake-on-LAN / WoL)

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Architecture
**Related**: [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md), [002-phase-1-turn-off-example-tv-lg-webos-tv.md](002-phase-1-turn-off-example-tv-lg-webos-tv.md), [004-add-play-pause-button-to-pause-device-playback.md](004-add-play-pause-button-to-pause-device-playback.md)

---

## 1. Problem & Motivation

The app currently supports turning off Example TV over the SSAP WebSocket protocol (`ssap://system/turnOff`). However, once powered off (or in standby), the TV closes its WebSocket server (ports 3000 and 3001), meaning `ssap://` commands cannot power the TV back on.

To turn the TV on remotely from the phone or CLI without reaching for the physical remote, we need to evaluate whether Wake-on-LAN (WoL) or Bluetooth Low Energy (BLE) / LG Connect standby can power on this specific webOS TV.

## 2. Technical Specification / Findings

### 2.1 Technical Mechanism: Wake-on-LAN (WoL / WoWLAN)
- **SSAP Limitations**:
  - The SSAP protocol itself requires an active TCP WebSocket connection. When webOS enters standby / off mode, the SSAP server shuts down.
  - Therefore, powering on **cannot** be achieved via standard WebSocket messages alone.
- **Magic Packet (Wake-on-LAN / WoWLAN)**:
  - LG webOS TVs standardly support Wake-on-LAN (via Ethernet) and Wake-on-WLAN (WoWLAN via Wi-Fi) if "Mobile TV On" / "Turn on via Wi-Fi" is enabled in TV settings:
    - *Settings -> General -> Devices -> External Devices -> TV On With Mobile -> Turn on via Wi-Fi*.
  - A standard Wake-on-LAN "Magic Packet" consists of 6 bytes of `0xFF` followed by 16 repetitions of the target device's 48-bit MAC address, sent as a UDP broadcast to port 9 (or port 7) on the local subnet (`255.255.255.255:9`).
- **Known Target Parameters**:
  - Host IP: `198.51.100.50` (`tv.local`)
  - Target MAC Address: `00:11:22:33:44:55` (confirmed from host ARP table)
  - Subnet Broadcast: `255.255.255.255:9`

### 2.2 Feasibility on Android & Go
- **Go CLI**:
  - Standard Go socket implementation using `net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4bcast, Port: 9})`.
  - Can be tested immediately from the host.
- **Android App**:
  - Requires standard `android.permission.INTERNET` and `ACCESS_WIFI_STATE` / multicast lock (`WifiManager.createMulticastLock`) or sending directed broadcast to `255.255.255.255:9`.
  - Android apps on the same Wi-Fi subnet can send UDP broadcast packets without special system permissions.

## 3. Implementation & Verification Plan

- [x] Probe Wake-on-LAN live from host using Go / UDP script against MAC `00:11:22:33:44:55` while the TV is turned off.
- [x] Determine if Example TV settings currently have "Turn on via Wi-Fi" / "Mobile TV On" enabled.
      **Confirmed**: TV powered on immediately upon receiving the UDP Magic Packet!
- [x] Implement `WakeOnLan(mac, broadcast)` and `TurnOn(mac)` in Go `internal/webos` and CLI command `example-tv on` with `make example-tv-on`.
- [x] Implement `WakeOnLan` utility and `WebOsTvClient.turnOn(mac)` in Kotlin `core/`.
- [x] Add "Turn on TV" button in Android dashboard `MainActivity` layout (`activity_main.xml`) wired to `tvClient.turnOn()`.
- [x] Unit test packet framing in Go (`TestBuildMagicPacket`) and Kotlin (`WakeOnLanTest`).
- [x] Build and install APK on phone (`make install`).
- [ ] User verifies end-to-end on phone by pressing "Turn on TV".

**Reconciliation note (issue 059)**: This is a user check on a phone. Nothing in the repo records it, so it stays unchecked.

### Live Canary Probe Result (2026-09-02)
- Sent 102-byte Wake-on-LAN Magic Packet to `255.255.255.255:9` targeting MAC `00:11:22:33:44:55`.
- Example TV responded immediately and powered on.
- Conclusion: Wake-on-LAN / WoWLAN is active and fully functional on Example TV.


