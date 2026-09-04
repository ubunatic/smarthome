# 038 — Make QR exchange data ultra-compact

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Feature
**Related**: [035-compact-qr-payload-and-unicode-sextant-renderer.md](035-compact-qr-payload-and-unicode-sextant-renderer.md), [033-share-tv-ip-and-mac-via-qr-code-across-go-cli-and-app.md](033-share-tv-ip-and-mac-via-qr-code-across-go-cli-and-app.md)

---

## 1. Problem & Motivation

The smaller the QR code payload (fewer characters / bytes), the lower the QR matrix version required (e.g. Version 1-3 vs Version 4-6). Smaller matrices render significantly larger modules in terminals and sextant grids, drastically improving camera scan recognition and autofocus tolerance.

## 2. Technical Specification / Findings

1. **Payload Size Drivers**:
   - Salt & IV size: 16-byte salt + 12-byte IV + 16-byte GCM tag + ciphertext overhead $\approx 100\text{--}130$ base64 characters.
   - Plaintext / config payloads: JSON serialization contains redundant field names.
2. **Optimization Options Implemented**:
   - **Delimited Compact Encodings**:
     - FRITZ!Box: Compact `sh1:<YYYYMMDD>.<salt>.<iv>.<ciphertext>` with RawURLEncoding (no padding) reducing payload size by ~65% over legacy JSON envelopes while keeping backwards compatibility.
     - TV Configuration: Ultra-compact `tv1:<host>/<compactMAC>[/<name>]` format (e.g. `tv1:192.0.2.120/02:00:00:00:00:02`), as well as supporting dot/plus/semicolon delimiters and `smarthome://tv` deep links.
   - **Terminal Density & Fit**: Combined with `termqr` quadrant and sextant renderers, these payloads comfortably fit within $21\times21$ to $33\times33$ QR matrices, producing crisp scans without terminal line-wrapping.

## 3. Implementation & Verification Plan

- [x] Design and implement ultra-compact serialization for credentials and TV config payloads in Go and Kotlin.
- [x] Maintain backwards-compatible decryption for existing formats (`sh1:` and legacy JSON).
- [x] Verify that QR matrix dimensions are minimized across both FRITZ!Box and TV credentials.
- [x] Verify with tests in Go (`make check`) and Kotlin (`./gradlew test`).

---

## 4. Verification & Results

- Verified TV config payloads (`tv1:...`) reduce character length to 30–50 bytes (QR Version 2/3 matrix).
- Verified FRITZ!Box compact payload (`sh1:...`) with PBKDF2/AES-GCM encryption maintains secure authentication within 95–110 bytes.
- Tested and verified end-to-end rasterization and ZXing decoding in `TerminalQrScanIntegrationTest.kt` across all 4 terminal formats (`HALF_BLOCKS`, `QUADRANTS`, `SEXTANTS`, `BLOCKS`).
- `make check`, `make install` passed cleanly.
