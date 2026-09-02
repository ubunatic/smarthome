# 009 — Phase 2: FRITZ!Box Kindersicherung bonus-time booking client & UI

**Status**: In Progress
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

### 2.1 API Selection & Auth Flow
- **TR-064 (SOAP) Limitations**:
  - The standard TR-064 protocol covers device information and WLAN switches, but AVM has never published an official TR-064 action for Kindersicherung bonus time grants.
- **Internal Web-UI Session API (`login_sid.lua` + `data.lua`)**:
  - Auth: PBKDF2 / SHA-256 (or MD5 legacy) challenge-response via `http://<fritzbox-ip>/login_sid.lua` to acquire a temporary `sid`.
  - Query: Fetch profile status and remaining time via `data.lua` (or `filter_profile.lua`).
  - Grant: POST to `http://<fritzbox-ip>/data.lua` with profile identifier, action (`grant_time` / `add_time`), and minutes (e.g. 45).
- **Target Network**:
  - FRITZ!Box is reachable on LAN at `http://fritz.box/` (or `http://fritz.box/`).

### 2.2 Shared Core & Storage
- Implement a pure-JVM Kotlin client in `core/src/main/kotlin/com/ubunatic/smarthome/core/` (`FritzBoxClient`).
- Implement standalone Go client in `internal/fritzbox` and CLI subcommands in `cmd/fritzbox` or `cmd/example-tv`.
- Secure credential storage: On Android, store the FRITZ!Box username/password securely in `EncryptedSharedPreferences` / Keystore (similar to `EncryptedClientKeyStore`).

### 2.3 UI Workflow (Screen 2 Mockup)
- On the Home dashboard, display the "TV" profile card showing remaining time.
- Provide a "Book +45 min" button (or bottom sheet to choose 15 / 30 / 45 / 60 min).
- Show clear success/error states (e.g. login failed, box unreachable, time added).

## 3. Implementation & Verification Plan

- [ ] Canary-probe FRITZ!Box web session API from host (`login_sid.lua` challenge-response) to confirm auth handshake and `data.lua` payload format on FRITZ!OS 8.25.
- [ ] Implement Go client in `internal/fritzbox` and CLI command to test querying and booking bonus time.
- [ ] Implement `FritzBoxClient` in Kotlin `core/` with headless unit tests (mocked HTTP server).
- [ ] Implement `EncryptedFritzCredentialsStore` on Android.
- [ ] Add Bonus Time Card / Dialog to Android dashboard (`MainActivity` / bottom sheet).
- [ ] Verify live bonus-time booking reflects in FRITZ!Box's Kindersicherung web UI.
