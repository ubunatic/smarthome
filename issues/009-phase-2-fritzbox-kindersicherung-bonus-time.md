# 009 — Phase 2: FRITZ!Box Kindersicherung bonus-time booking client & UI

**Status**: Closed
**Priority**: P1 (High)
**Severity**: Minor
**Category**: Feature
**Related**: [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md)

---

## 1. Problem & Motivation

Example TV's internet access is regulated by the household FRITZ!Box (6690 Cable, FRITZ!OS 8.25) under a parental control profile ("Kindersicherung"). When the profile's daily budget is exhausted, internet access to streaming services is cut off.

Parents currently have to open a browser, log into the FRITZ!Box admin interface, navigate to *Internet -> Filter -> Kindersicherung*, find the TV profile, and manually add bonus time (Zusatzzeit) or ticket codes.

We want a one-tap action in the smarthome app (and Go CLI) to:
1. Query remaining profile time for the TV.
2. Book bonus time directly (e.g. `+45 min` default).

## 2. Technical Specification / Findings

### 2.1 API Selection & Breakthrough Finding
- **Breakthrough in TR-064 (`X_AVM-DE_HostFilter`)**:
  - Contrary to initial assumptions from older community forum posts, **AVM's TR-064 interface on FRITZ!OS 8.25 explicitly exposes official actions for this exact feature**!
  - Service: `urn:dslforum-org:service:X_AVM-DE_HostFilter:1` at `/upnp/control/x_hostfilter`
  - Target Action: **`AddTicketTimeToHostEntryByIP`**:
    - Input: `NewIPv4Address` (`198.51.100.50`)
    - Output: `NewTimeUsed`, `NewTimeMax`, `NewTicketsInAdvance`, `NewTicketValid`
    - Description: Directly adds ticket time (default `TicketTime`: 45 minutes) to the device identified by its IP!
  - Additional Actions available:
    - `GetHostEntryByIP`: Returns `NewHostName`, `NewFilterProfileID`, `NewTimeUsed`, `NewTimeMax`, `NewTicketValid`, `NewWANAccess` (`denied` / `granted`).
    - `DisallowWANAccessByIP`: Allows locking/unlocking WAN access.
- **Why TR-064 `AddTicketTimeToHostEntryByIP` is superior to `data.lua` scraping**:
  - Official, strongly-typed XML SOAP protocol supported across FRITZ!OS versions.
  - Exactly matches what MyFRITZ!App does when clicking the 3 dots on a device and selecting "Extend online time by 45 minutes".
  - Requires only standard HTTP Digest authentication or session authentication with the FRITZ!Box user credentials.
  - Operates directly by device IP (`198.51.100.50`), eliminating the need to manually parse ticket codes or HTML scraping.

### 2.2 Shared Core & Storage
- Implement a pure-JVM Kotlin client in `core/src/main/kotlin/com/ubunatic/smarthome/core/` (`FritzBoxClient`).
- Implement standalone Go client in `internal/fritzbox` and CLI subcommands in `cmd/fritzbox` or `cmd/example-tv`.
- Secure credential storage: On Android, store the FRITZ!Box username/password securely in `EncryptedSharedPreferences` / Keystore (similar to `EncryptedClientKeyStore`).

### 2.3 UI Workflow (Screen 2 Mockup)
- On the Home dashboard, display the "TV" profile card showing remaining time.
- Provide a "Book +45 min" button (or bottom sheet to choose 15 / 30 / 45 / 60 min).
- Show clear success/error states (e.g. login failed, box unreachable, time added).

## 3. Implementation & Verification Plan

- [x] Canary-probe FRITZ!Box web session API from host (`login_sid.lua` challenge-response) to confirm auth handshake and `data.lua` payload format on FRITZ!OS 8.25 (superseded by official TR-064 finding).
- [x] Implement Go client in `internal/fritzbox` and CLI command to test querying and booking bonus time.
- [x] Implement `FritzBoxClient` in Kotlin `core/` with headless unit tests (mocked HTTP server).
- [x] Implement `EncryptedFritzCredentialsStore` on Android.
- [x] Add Bonus Time Card / Dialog to Android dashboard (`MainActivity` / bottom sheet).
- [ ] Verify live bonus-time booking reflects in FRITZ!Box's Kindersicherung web UI.

**Reconciliation note (issue 059)**: This is a live check in the FRITZ!Box web UI. Nothing in the repo records it, so it stays unchecked.
