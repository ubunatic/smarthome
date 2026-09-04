# 039 — Allow using system QR scanner and open QR link with Smarthome app

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Feature
**Related**: [023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md](023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md), [035-compact-qr-payload-and-sextant-rendering.md](035-compact-qr-payload-and-sextant-rendering.md)

---

## 1. Problem & Motivation

Users scanning QR codes often use their built-in system camera or Google Lens / system QR scanner. Currently, custom payload schemes (like `sh1:...` or raw JSON) might not be recognized as clickable links by generic system camera apps, or if encoded as a URL / custom scheme (`smarthome://...` or `https://smarthome.app/...`), the app needs to register intent-filters to open directly into the account import flow.

## 2. Technical Specification / Findings

1. **Deep Link / URI Schemes**:
   - Register deep link intent filter in `AndroidManifest.xml` on `MainActivity` for custom URI scheme (`smarthome://import?...` or `smarthome://pair?...`).
   - Format QR payload with URL/URI wrapper support (`smarthome://pair?p=sh1:...` or `smarthome://import?payload=...`) so system scanners offer an "Open with Smarthome" prompt.
2. **Intent Handling in `MainActivity`**:
   - In `onCreate` / `onNewIntent`, parse incoming deep link data URI.
   - Extract the payload and directly trigger `showPairingCodeDialog(...)`.
3. **Payload Codec Compatibility**:
   - Update `FritzCredentialsQrCodec` and `internal/fritzbox` to parse both direct `sh1:...` payloads and `smarthome://...` deep links.
   - Update `cmd/fritzbox share` with `-uri` flag to optionally output QR codes prefixed with `smarthome://pair?p=`.

## 3. Implementation & Verification Plan

- [x] Add intent-filter for custom URI scheme in `AndroidManifest.xml`.
- [x] Add intent data handler in `MainActivity.kt` to process deep links from system QR scanner.
- [x] Update `FritzCredentialsQrCodec` and Go `termqr`/`cmd/fritzbox` share command to support URI prefixing.
- [x] Add unit and integration tests in Kotlin and Go.
- [x] Verify build and install to connected device with `make install`.
