# 025 — Keep QR scanner orientation stable during account import

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Bug
**Related**: [023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md](023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md), commits `bfc2bef`, `73fdbfe`

---

## 1. Problem & Motivation

The embedded QR scanner was allowed to change orientation. Returning from the scanner could
recreate the activity and interfere with the first-run pairing-code/login dialog, leaving account
setup unable to continue normally.

## 2. Technical Specification / Findings

Keep ZXing's capture activity locked to the orientation in which scanning starts. The account
import result must return to the existing activity flow without an orientation-triggered dialog
lifecycle interruption.

ZXing's bundled capture activity declares `sensorLandscape`, which can still put the camera
permission dialog in a different orientation from the app. Use a project-owned capture activity
declared with `screenOrientation="behind"`, then retain ZXing's orientation lock once scanning has
started.

## 3. Implementation & Verification Plan

- [x] Set `ScanOptions.setOrientationLocked(true)` for FRITZ!Box account scans.
- [x] Route scans through `FritzQrCaptureActivity`, which inherits the launching app orientation.
- [x] Build and run the Android tests.
- [x] Verify on-device that completing a scan returns to the expected account dialog (confirmed by
      the user before the custom capture-activity follow-up).
- [ ] Verify on-device that the camera permission dialog now follows the app orientation. The APK
      is built, but no device was connected for this final follow-up check.

**Reconciliation note (issue 059)**: This is still an open on-device check. Nothing in the repo shows it was run, so it stays unchecked.
