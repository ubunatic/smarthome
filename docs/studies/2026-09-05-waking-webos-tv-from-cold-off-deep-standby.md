# 2026-09-05 — Waking LG webOS TV from Cold Off / Deep Standby State

## 1. Header & Context

**Date**: 2026-09-05
**Scope**: Research ticket 054. Analysis of webOS power states (OLED55C16LA / webOS 6.x / webOS 22+), Quick Start+, Wi-Fi vs. Wired Wake-on-LAN, TV On With Mobile, and dual-target Wake-on-LAN architecture in Go companion CLI and Android app.

---

## 2. Executive Summary

When an LG webOS TV undergoes a cold boot (showing the webOS splash/boot screen upon power-on), it has exited deep standby / full power-off. In this deep sleep mode, standard Wake-on-WLAN (Wi-Fi magic packets) fails because the Wi-Fi subsystem is completely unpowered to meet EU eco-standby (<0.5W) requirements.

Key Findings:
1. **Quick Start+**: When enabled (`Settings -> General -> Devices -> TV Management -> Quick Start+`), the TV maintains RAM suspend and keeps the Wi-Fi PHY listening in low-power DTIM mode (WoWLAN). Wake packets sent to `02:00:00:00:00:01` (example Wi-Fi MAC) reliably wake the TV within 1-2 seconds.
2. **Cold Off & Wired Ethernet Link**: When Quick Start+ is OFF or after prolonged sleep, Wi-Fi PHY is shut down. However, the wired Ethernet interface (`02:00:00:00:00:02`) maintains link power and can receive standard Wake-on-LAN Magic Packets.
3. **Required Settings**: "TV On With Mobile" (`Turn on via Wi-Fi` and `Turn on via Bluetooth`) must both be enabled.
4. **Dual-Target Wake-on-LAN**: Implementing multi-MAC Wake-on-LAN (transmitting Magic Packets to both Wi-Fi MAC and Wired Ethernet MAC) provides seamless waking regardless of the connection mode or sleep depth.

---

## 3. webOS TV Settings Checklist

To ensure remote power-on capability:

- [x] **Quick Start+**: `Settings` -> `General` -> `Devices` -> `TV Management` -> `Quick Start+` -> **ON**
- [x] **TV On With Mobile (Wi-Fi)**: `Settings` -> `General` -> `Devices` -> `External Devices` -> `TV On With Mobile` -> `Turn on via Wi-Fi` -> **ON**
- [x] **TV On With Mobile (Bluetooth)**: `Settings` -> `General` -> `Devices` -> `External Devices` -> `TV On With Mobile` -> `Turn on via Bluetooth` -> **ON**
- [x] **Energy Saving**: Ensure auto power off / deep sleep timers do not override desired availability.

---

## 4. Implementation Parity

- **Go Companion CLI (`internal/webos/wol.go` & `internal/cli/tv.go`)**:
  - `WakeOnLanMulti(broadcast, macs...)` sends Magic Packets to all targets.
  - `smarthome tv on` automatically wakes configured and resolved MAC addresses.
- **Kotlin `core/` & Android `app/` (`WakeOnLan.kt`, `WebOsTvClient.kt`, `MainActivity.kt`)**:
  - `WakeOnLan.send(macs: List<String>)` broadcasts packets to all given MACs.
  - `WebOsTvClient.turnOn(macs: List<String>)` provides convenient multi-target power-on.
  - `MainActivity` dispatches Wake-on-LAN to resolved target MACs.
