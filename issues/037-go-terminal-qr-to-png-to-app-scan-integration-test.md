# 037 — Go QR -> pty/terminal -> PNG -> App code QR scan integration test

**Status**: Open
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

- [ ] Implement end-to-end QR scan test in Kotlin `core` / `app` (or Go integration test) testing rendered terminal QR characters rasterized to image and decoded by ZXing.
- [ ] Test Half-blocks, Quadrants, and Sextants (both normal and inverted).
- [ ] Run `make check` / `./gradlew test` to ensure it passes reliably in CI/offline.
