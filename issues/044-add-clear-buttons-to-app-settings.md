# 044 — Add clear buttons to app settings

**Status**: Closed
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Feature
**Related**: [020-add-settings-gear-dialog-for-account-management-show-password-toggle.md](020-add-settings-gear-dialog-for-account-management-show-password-toggle.md), [042-fix-tv-qr-mac-overwrite-and-prefer-hostname.md](042-fix-tv-qr-mac-overwrite-and-prefer-hostname.md)

---

## 1. Problem & Motivation

Users configuring or resetting TV settings (host, MAC address) or FRITZ!Box credentials in the Settings dialog currently have to manually backspace long strings (like MAC addresses, URLs, passwords). Adding clear buttons makes resetting and editing individual fields or sections fast and effortless.

## 2. Technical Specification / Findings

1. **Text Field End Icons / Clear Buttons**:
   - Enable Material Design `app:endIconMode="clear_text"` on `TextInputLayout` fields in `dialog_settings.xml`:
     - `tvHostLayout`
     - `tvMacLayout`
     - `fritzHostLayout`
     - `fritzUsernameLayout`
   - For `fritzPasswordLayout`: Keep password visibility toggle or allow clear when focused.
2. **Clear Section Actions (Optional / Convenient)**:
   - Provide "Clear TV" and/or "Clear FRITZ!Box" action buttons or clean field-level clearing so the user can easily start fresh or remove obsolete device pairings.

## 3. Implementation & Verification Plan

- [x] Add `app:endIconMode="clear_text"` to setting text inputs in `dialog_settings.xml`.
- [x] Add clear action handling or buttons in `MainActivity.kt` settings dialog.
- [x] Verify UI visually and build with `./gradlew assembleDebug`.
- [x] Run `make check` and verify on device.
