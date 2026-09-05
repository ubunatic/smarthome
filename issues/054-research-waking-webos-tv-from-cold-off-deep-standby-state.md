# 054 — Research waking webOS TV from cold off/deep standby state

**Status**: In Progress
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Research
**Related**: [006-research-feasibility-turn-on-example-tv-wake-on-lan.md](006-research-feasibility-turn-on-example-tv-wake-on-lan.md), [030-discover-tv-ip-and-mac-directly-via-app.md](030-discover-tv-ip-and-mac-directly-via-app.md)

---

## 1. Problem & Motivation

The user observed that when the TV is in a full/cold off state, pressing the physical power button triggers a cold boot (displaying the webOS splash/boot screen). In this deep sleep mode, standard Wake-on-WLAN (Wi-Fi magic packets) may fail because the Wi-Fi network interface loses power or disconnects from the access point.

We need to research whether and how the TV can still be powered on remotely from this cold off/deep sleep state.

## 2. Research Questions & Hypotheses

1. **Wired Ethernet vs. Wi-Fi Wake-on-LAN**:
   - In deep sleep, does the wired Ethernet PHY remain active and listen for Magic Packets on MAC `02:00:00:00:00:01` even when the Wi-Fi chip (`02:00:00:00:00:02`) is powered down?
   - Can sending dual-target Magic Packets (broadcasting to both Wi-Fi MAC and Wired MAC) wake the TV?
2. **webOS Power Management Settings**:
   - **Quick Start+** (`Settings -> General -> Devices -> TV Management -> Quick Start+`): If disabled, the TV shuts down completely rather than remaining in warm standby.
   - **TV On With Mobile** (`Settings -> General -> Devices -> External Devices -> TV On With Mobile`):
     - *Turn on via Wi-Fi* (WoWLAN)
     - *Turn on via Bluetooth* (BLE beacon/advertising)
   - **Eco / Energy Saving Modes**: EU eco standby rules power off the Wi-Fi subsystem after prolonged standby (e.g., >2-4 hours).
3. **Bluetooth Low Energy (BLE) Wake**:
   - Does the LG webOS TV support BLE wake via Android companion or host Bluetooth adapter when Wi-Fi is unpowered?
4. **HDMI-CEC / Router TR-064 / Smart Plug fallback**:
   - Can router-side wake or companion methods assist when the TV is in cold state?

## 3. Investigation Plan & Canary Probes

- [ ] Probe Wake-on-LAN across both Wired MAC (`02:00:00:00:00:01`) and Wi-Fi MAC (`02:00:00:00:00:02`) after prolonged power-off.
- [ ] Inspect webOS settings on Example TV (`Quick Start+`, `TV On With Mobile`).
- [ ] Test BLE advertisement detection while TV is cold-off.
- [ ] Document findings, recommendations, and update WakeOnLan logic (e.g. broadcasting to both MAC addresses).
