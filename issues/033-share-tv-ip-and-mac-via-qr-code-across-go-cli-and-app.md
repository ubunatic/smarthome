# 033 — Share TV IP and MAC via QR code across Go CLI and App

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [020-add-settings-gear-dialog-for-account-management-show-password-toggle.md](020-add-settings-gear-dialog-for-account-management-show-password-toggle.md), [023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md](023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md), [030-discover-tv-ip-and-mac-directly-via-app.md](030-discover-tv-ip-and-mac-directly-via-app.md), [032-print-qr-codes-in-terminal-using-unicode-quadrant-blocks.md](032-print-qr-codes-in-terminal-using-unicode-quadrant-blocks.md)

---

## 1. Problem & Motivation

Once a TV's IP and MAC address have been discovered or configured on one client (e.g. host PC via `example-tv discover` / config, or on a primary phone), sharing those settings to another phone or client should not require re-running network scans or retyping 12-character hexadecimal MAC addresses.

We need a unified TV settings QR payload format and configuration management:
1. **PC / Host-side settings persistence**: Go CLI tools should read and persist TV settings (IP, MAC, friendly name) in a user configuration file (`~/.config/smarthome/config.json` or platform config directory) rather than relying solely on hardcoded fallbacks or environment variables.
2. **Host-to-Phone QR Sharing**: `example-tv share` (or `example-tv qr`) prints a compact Unicode quadrant QR code in the terminal with the configured TV IP, MAC, and name.
3. **App-to-App & Scanner Import**: The Android app can display a TV Settings QR code and scan TV QR codes via the built-in scanner to instantly apply TV host and MAC address settings.

---

## 2. Technical Specification

### 2.1 TV Settings QR Format
A lightweight, extensible JSON payload:
```json
{
  "type": "smarthome_tv_config",
  "version": 1,
  "host": "192.0.2.120",
  "mac": "02:00:00:00:00:02",
  "name": "Example TV 55"
}
```

### 2.2 Host PC Configuration (`internal/config` in Go)
- Path: `~/.config/smarthome/config.json` (respecting `XDG_CONFIG_HOME`).
- Structure stores both `tv` (`host`, `mac`, `name`) and `fritzbox` (`host`, `user`, etc.).
- Commands:
  - `example-tv config` / `example-tv config set -host <ip> -mac <mac>`
  - `example-tv share` (renders QR code in terminal using `termqr`)

### 2.3 Android App Integration (`app/` and `core/`)
- `core/`: `TvConfigQrCodec` to encode/decode TV config payloads with validation.
- `app/`:
  - "Share TV" action in `DialogSettingsBinding` / `MainActivity.kt` displaying a generated QR code dialog.
  - "Import / Scan QR" action in settings to scan either FRITZ!Box credentials or TV configuration and route to the appropriate handler.

---

## 3. Implementation & Verification Plan

- [ ] Implement Go host configuration file manager (`internal/config`) to persist TV host and MAC.
- [ ] Implement `example-tv share` command to output TV QR code via terminal quadrant blocks.
- [ ] Implement Kotlin `TvConfigQrCodec` in `core/` with unit tests.
- [ ] Add TV QR generation and scanner import support in Android app `MainActivity.kt` / `DialogSettingsBinding`.
- [ ] Verify round-trip: Generate QR on PC terminal -> scan with phone camera -> settings updated.
- [ ] Run `make check` and update issue tracker.
