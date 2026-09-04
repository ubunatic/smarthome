# 036 — Fix QR scanner camera autofocus and recognition stability

**Status**: Closed
**Priority**: P1 (High)
**Severity**: Major
**Category**: Bug
**Related**: [025-keep-qr-scanner-orientation-stable-during-account-import.md](025-keep-qr-scanner-orientation-stable-during-account-import.md), [035-compact-qr-payload-and-sextant-rendering.md](035-compact-qr-payload-and-sextant-rendering.md)

---

## 1. Problem & Motivation

When scanning QR codes (such as FRITZ!Box pairing codes from screens and terminal outputs), autofocus has stopped working or is unreliable in the in-app scanner. The camera preview remains blurry or fails to continuously refocus on close-up screens, preventing fast and reliable barcode recognition.

## 2. Technical Specification / Findings

1. `zxing-android-embedded` camera settings:
   - Configure `FritzQrCaptureActivity` in `onCreate()` to set `CameraSettings` with `isAutoFocusEnabled = true`, `isContinuousFocusEnabled = true`, `focusMode = CameraSettings.FocusMode.CONTINUOUS`, `isExposureEnabled = true`, `isMeteringEnabled = true`, and `isBarcodeSceneModeEnabled = true`.
   - Configure `DefaultDecoderFactory` with `DecodeHintType.TRY_HARDER` and `Intents.Scan.MIXED_SCAN` (supporting regular and inverted QR codes).
   - In `MainActivity.kt`, pass `Intents.Scan.SCAN_TYPE = MIXED_SCAN` and `TRY_HARDER = true` in `ScanOptions`.
   - In `AndroidManifest.xml`, declare `<uses-feature android:name="android.hardware.camera.autofocus" android:required="false" />`.

## 3. Implementation & Verification Plan

- [x] Inspect and configure `CameraSettings` (continuous autofocus, exposure, decode hints) in `FritzQrCaptureActivity` / `MainActivity`.
- [x] Ensure autofocus is enabled and functioning in the scanner camera lifecycle.
- [x] Build and verify with `./gradlew assembleDebug` and `make check`.
- [x] Deploy with `make install` to connected device `SP81B253A001353` and verify autofocus operation.

