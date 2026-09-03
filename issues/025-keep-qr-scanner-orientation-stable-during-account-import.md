# 025 — Keep QR scanner orientation stable during account import

**Status**: In Progress
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Bug
**Related**: [023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md](023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md)

---

## 1. Problem & Motivation

The embedded QR scanner was allowed to change orientation. Returning from the scanner could
recreate the activity and interfere with the first-run pairing-code/login dialog, leaving account
setup unable to continue normally.

## 2. Technical Specification / Findings

Keep ZXing's capture activity locked to the orientation in which scanning starts. The account
import result must return to the existing activity flow without an orientation-triggered dialog
lifecycle interruption.

## 3. Implementation & Verification Plan

- [x] Set `ScanOptions.setOrientationLocked(true)` for FRITZ!Box account scans.
- [ ] Build and run the Android tests.
- [ ] Verify on-device that completing/cancelling a scan returns to the expected account dialog.
