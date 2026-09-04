# 036 — Fix QR scanner camera autofocus and recognition stability

**Status**: Open
**Priority**: P1 (High)
**Severity**: Major
**Category**: Bug
**Related**: [025-keep-qr-scanner-orientation-stable-during-account-import.md](025-keep-qr-scanner-orientation-stable-during-account-import.md), [035-compact-qr-payload-and-sextant-rendering.md](035-compact-qr-payload-and-sextant-rendering.md)

---

## 1. Problem & Motivation

When scanning QR codes (such as FRITZ!Box pairing codes from screens and terminal outputs), autofocus has stopped working or is unreliable in the in-app scanner. The camera preview remains blurry or fails to continuously refocus on close-up screens, preventing fast and reliable barcode recognition.

## 2. Technical Specification / Findings

1. `zxing-android-embedded` camera settings:
   - Verify camera continuous autofocus mode (`CameraSettings.isAutoFocusEnabled`, `CameraSettings.isContinuousFocusEnabled`, `CameraSettings.setAutoFocusMode`).
   - Configure ZXing `DecoratedBarcodeView` / `CameraSettings` in custom `FritzQrCaptureActivity` or `CaptureManager` to ensure continuous picture/video focus mode is active and camera preview parameters are optimized.
   - Configure decode hints if applicable (`DecodeHintType.TRY_HARDER`, inverted barcode support).
2. Layout & Capture Activity:
   - Enhance `FritzQrCaptureActivity` to customize the `CompoundBarcodeView` / `DecoratedBarcodeView` camera configuration and ensure autofocus is explicitly requested and active.

## 3. Implementation & Verification Plan

- [ ] Inspect and configure `CameraSettings` (continuous autofocus, exposure, decode hints) in `FritzQrCaptureActivity` / `MainActivity`.
- [ ] Ensure autofocus is enabled and functioning in the scanner camera lifecycle.
- [ ] Build and verify with `./gradlew assembleDebug` and `make check`.
- [ ] Deploy with `make install` to connected device `SP81B253A001353` and verify autofocus operation.
