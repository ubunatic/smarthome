# 033 — Share TV IP and MAC via QR code across Go CLI and App

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [020-add-settings-gear-dialog-for-account-management-show-password-toggle.md](020-add-settings-gear-dialog-for-account-management-show-password-toggle.md), [023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md](023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md), [030-discover-tv-ip-and-mac-directly-via-app.md](030-discover-tv-ip-and-mac-directly-via-app.md), [032-print-qr-codes-in-terminal-using-unicode-quadrant-blocks.md](032-print-qr-codes-in-terminal-using-unicode-quadrant-blocks.md), [038-make-qr-exchange-payload-ultra-compact.md](038-make-qr-exchange-payload-ultra-compact.md)

---

## 1. Problem & Motivation

Once a TV's IP and MAC address have been discovered or configured on one client (e.g. host PC via `example-tv discover` / config, or on a primary phone), sharing those settings to another phone or client should not require re-running network scans or retyping 12-character hexadecimal MAC addresses.

We need a unified TV settings QR payload format and configuration management:
1. **PC / Host-side settings persistence**: Go CLI tools should read and persist TV settings (IP, MAC, friendly name) in a user configuration file (`~/.config/smarthome/config.json` respecting `XDG_CONFIG_HOME`) rather than relying solely on hardcoded fallbacks or environment variables.
2. **Host-to-Phone QR Sharing**: `example-tv share` (or `example-tv qr`) prints a compact Unicode QR code in the terminal with the configured TV IP, MAC, and name.
3. **App-to-App & Scanner Import**: The Android app can display a TV Settings QR code and scan TV QR codes via the built-in scanner to instantly apply TV host and MAC address settings.

---

## 2. Technical Specification

### 2.1 TV Settings QR Format
Supports three interchangeable representations:
1. **Compact URI / payload**: `tv1:<host>/<rawMac>[/<name>]` (e.g. `tv1:192.0.2.120/02:00:00:00:00:02/Living Room TV`)
2. **Deep Link URI**: `smarthome://tv?h=<host>&m=<mac>&n=<name>`
3. **Extensible JSON Envelope**:
```json
{
  "type": "smarthome_tv_config",
  "version": 1,
  "host": "192.0.2.120",
  "mac": "02:00:00:00:00:02",
  "name": "Example TV 55"
}
```

### 2.2 Host PC Configuration (`internal/webos` in Go)
- Path: `~/.config/smarthome/config.json` (respecting `XDG_CONFIG_HOME`).
- Commands:
  - `example-tv config` / `example-tv config -host <ip> -mac <mac> [-name <name>]`
  - `example-tv share` (renders QR code in terminal using `termqr`)

### 2.3 Android App Integration (`app/` and `core/`)
- `core/`: `TvConfigQrCodec` with `encodeCompact`, `encodeUri`, `encodeJson`, and `decode`.
- `app/`:
  - "Share TV" action in `DialogSettingsBinding` and overflow menu displaying a generated QR code dialog.
  - "Scan QR" / camera scanner in `MainActivity.kt` routes TV payloads (`tv1:...`, `smarthome://tv...`, or JSON) to a confirmation import dialog that updates `TvSettingsStore`.

---

## 3. Implementation & Verification Plan

- [x] Implement Go host configuration file manager (`internal/webos/config.go`) to persist TV host, MAC, and name.
- [x] Implement `example-tv config` and `example-tv share` command to output TV QR code via terminal block renderers.
- [x] Implement Kotlin `TvConfigQrCodec` in `core/` with unit tests covering compact, URI, and JSON formats.
- [x] Add TV QR generation (`DialogTvQrBinding`) and scanner import support in Android app `MainActivity.kt` and `DialogSettingsBinding`.
- [x] Add end-to-end QR scan integration tests (`TerminalQrScanIntegrationTest.kt`) verifying terminal rasterization -> ZXing decoder -> TvConfigQrCodec.
- [x] Verify with `make check`, `./gradlew assembleDebug`, and install to connected device with `make install`.

---

## 4. Verification & Results

- **Go CLI Config & Share**: Verified `example-tv config` and `example-tv share` (with `-both`, `-quad`, `-sextant`, `-raw`, `-uri` flags) correctly format payloads and render quadrant/half-block/sextant QR codes.
- **Kotlin `TvConfigQrCodec`**: Verified 100% roundtrip test coverage in `TvConfigQrCodecTest.kt` and `TerminalQrScanIntegrationTest.kt`.
- **Android App & Integration**: Successfully built debug APK and installed onto attached device `SP81B253A001353` with `make install`.
