# 045 — Discover FRITZ!Box profile dynamically for target IP/MAC instead of hardcoding

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Feature
**Related**: [002-phase-1-turn-off-example-tv-lg-webos-tv.md](002-phase-1-turn-off-example-tv-lg-webos-tv.md), [033-share-tv-ip-and-mac-via-qr-code-across-go-cli-and-app.md](033-share-tv-ip-and-mac-via-qr-code-across-go-cli-and-app.md), [042-fix-tv-qr-mac-overwrite-and-prefer-hostname.md](042-fix-tv-qr-mac-overwrite-and-prefer-hostname.md)

---

## 1. Problem & Motivation

Currently, the app and CLI interact with FRITZ!Box TR-064 by querying `GetHostEntryByIP` and applying ticket extensions (`AddTicketTimeToHostEntryByIP`) or WAN blocks (`DisallowWANAccessByIP`) directly on an IP.
However, devices on the home network may change IPs via DHCP or possess specific MAC addresses mapped to FRITZ!Box parental control profiles (`FilterProfileID` like `Standard`, `Unbeschränkt`, `Kindersicherung`, or custom profile names).
Instead of assuming a static profile or hardcoding device references, the client should query and discover the target host's dynamic filter profile and status using the configured/discovered IP or MAC address via TR-064 / Hosts service (`urn:dslforum-org:service:Hosts:1` or `X_AVM-DE_HostFilter`).

## 2. Technical Specification / Findings

1. **Host & Profile Discovery via TR-064**:
   - `Hosts:1` (`GetSpecificHostEntry` by MAC address or IP) returns current IP, HostName, Active status, and InterfaceType.
   - `X_AVM-DE_HostFilter:1` (`GetHostEntryByIP` and `GetHostList`) returns `FilterProfileID`, `WANAccess`, `TimeUsed`, `TimeMax`, `TicketValid`, `TicketsInAdvance`.
2. **Dynamic Host Resolution**:
   - If a TV MAC address is configured or discovered (e.g. `02:00:00:00:00:02`), allow resolving its current active IP and filter profile dynamically from the FRITZ!Box Hosts service if the IP is unknown or changed.
   - Display the active `FilterProfileID` and human-friendly profile name in the budget card and UI rather than assuming a generic profile.
3. **App & CLI Integration**:
   - In `FritzBoxTr064Client` (Kotlin) and `internal/fritzbox` (Go), provide helper methods to resolve host entries by MAC/IP and expose the active profile metadata.

## 3. Implementation & Verification Plan

- [x] Implement host entry and profile discovery by IP/MAC in Go TR-064 client (`internal/fritzbox/tr064.go`).
- [x] Implement host entry and profile discovery in Kotlin `FritzBoxTr064Client.kt`.
- [x] Display discovered profile name / ID in dashboard budget card and CLI status.
- [x] Add unit tests for response parsing and dynamic profile handling.
- [x] Run `make check` and verify on device.
