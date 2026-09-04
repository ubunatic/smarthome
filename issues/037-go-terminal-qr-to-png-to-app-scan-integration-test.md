# 037 — Go QR -> pty/terminal -> PNG -> App code QR scan integration test

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Quality
**Related**: [035-compact-qr-payload-and-sextant-rendering.md](035-compact-qr-payload-and-sextant-rendering.md), [036-fix-qr-scanner-autofocus-and-recognition.md](036-fix-qr-scanner-autofocus-and-recognition.md)

---

## 1. Problem & Motivation

We need an automated end-to-end integration test pipeline that proves the entire QR workflow:
Go CLI renders terminal QR codes (Half-block, Quadrant, Sextant) -> rendered text in terminal / pty / bitmap -> rasterized / rendered to PNG/image -> fed into ZXing / Android scanner decoder -> payload successfully extracted and decrypted.

## 2. Technical Specification / Findings

1. Go or Kotlin test / CLI tool that:
   - Encodes a test payload (e.g., `sh1:...` FRITZ!Box pairing or TV config).
   - Renders it using `termqr` (Half-blocks, Quadrants, Sextants, inverted and non-inverted).
   - Rasterizes the terminal character grid into an image (or renders via font rasterizer / pixel canvas).
   - Feeds the image into ZXing MultiFormatReader / QRCodeReader (in Kotlin/JVM test in `core` or `app`, or Go QR reader).
   - Verifies the decoded text matches the original payload and decrypts successfully with PIN.

## 3. Implementation & Verification Plan

- [x] Implement end-to-end QR scan test in Kotlin `core` (`TerminalQrRasterizer.kt` and `TerminalQrScanIntegrationTest.kt`) testing rendered terminal QR characters rasterized to image and decoded by ZXing.
- [x] Test Half-blocks, Quadrants, Sextants, and 1x1 Blocks (both normal and inverted polarities).
- [x] Run `make check` / `./gradlew :core:test` to ensure it passes reliably in CI/offline.

## 4. Verification & Results

- Created [`TerminalQrRasterizer.kt`](../core/src/test/kotlin/com/ubunatic/smarthome/core/TerminalQrRasterizer.kt) with lookup tables for Unicode sextants (`U+1FB00..U+1FB3B`), quadrants, and half-blocks, matrix rendering, terminal line rasterization, and ZXing image scanning.
- Created [`TerminalQrScanIntegrationTest.kt`](../core/src/test/kotlin/com/ubunatic/smarthome/core/TerminalQrScanIntegrationTest.kt) parameterizing over all 4 terminal block formats (`HALF_BLOCKS`, `QUADRANTS`, `SEXTANTS`, `BLOCKS`) in both normal and inverted polarities, scanning TV config and encrypted FRITZ!Box credentials (`sh1:...`), decoding via ZXing `QRCodeReader` / `MultiFormatReader` (`HybridBinarizer` and `GlobalHistogramBinarizer`), and asserting successful decryption with `FritzCredentialsQrCodec.decrypt`.
- Verified 10/10 test executions pass cleanly under `make check` / `./gradlew :core:test`.

