# 042 — Fix TV QR MAC overwrite and prefer hostname over raw IP

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**: [033-share-tv-ip-and-mac-via-qr-code-across-go-cli-and-app.md](033-share-tv-ip-and-mac-via-qr-code-across-go-cli-and-app.md), [030-discover-tv-ip-and-mac-directly-via-app.md](030-discover-tv-ip-and-mac-directly-via-app.md)

---

## 1. Problem & Motivation

1. **MAC address overwrite bug**: When importing TV configuration from a QR scan or manual discovery, if the user or store already has an invalid or placeholder MAC address (e.g. `12345` or non-empty string), importing from QR or saving should cleanly overwrite the existing MAC address with the scanned valid MAC address. Also, ensure MAC validation strips invalid formatting or non-canonical formats.
2. **Hostname preference**: In discovery and QR sharing (and settings display), prefer saving the human-friendly hostname or mDNS name (e.g. `tv.local`, `LGwebOSTV.local`, `Example TV.fritz.box`) rather than raw volatile IPv4 addresses when available, so IP changes via DHCP don't break TV connectivity.

## 2. Technical Specification / Findings

1. **App & Codec Import Handling**:
   - In `MainActivity.kt` (`showImportTvConfigDialog`), ensure the imported `tvSettings.mac` and `tvSettings.host` directly overwrite any existing settings in `tvSettingsStore`.
   - In `TvConfigQrCodec.kt`, ensure `canonicalMac` handles invalid or short MAC gracefully and formats valid 12-hex MACs cleanly.
   - When generating or scanning TV configs, preserve hostnames (`host` field accepts hostnames as well as IPs).
2. **SSDP Discovery & Hostname Resolution**:
   - In `TvDiscovery.kt`, SSDP returns device location / hostname and provides hostname (or fallback to IP).
   - In `example-tv share` / `smarthome tv share`, support `--host` as hostname (e.g. `tv.local`) and preserve it in `tv1:<host>/<mac>`.

## 3. Implementation & Verification Plan

- [x] Fix MAC address overwrite in `MainActivity.kt` so scanning a TV QR code replaces any prior MAC value.
- [x] Ensure `TvConfigQrCodec` and `TvSettingsStore` accept and persist hostnames cleanly alongside canonical MACs.
- [x] Add unit tests in `TvConfigQrCodecTest` and `config_test.go` verifying overwrite behavior with arbitrary existing states and hostname resolution.
- [x] Run `make check` and verify deployment on device `SP81B253A001353` with `make install`.

