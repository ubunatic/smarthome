# 043 — Clear consumed deep-link intent to prevent re-prompt on activity restart

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**: [039-allow-system-qr-scanner-and-deep-link-import.md](039-allow-system-qr-scanner-and-deep-link-import.md), [025-keep-qr-scanner-orientation-stable-during-account-import.md](025-keep-qr-scanner-orientation-stable-during-account-import.md)

---

## 1. Problem & Motivation

When the user opens a deep link URI (`smarthome://pair?...` or `smarthome://tv?...`) from a system QR scanner, `MainActivity.onCreate()` handles `intent.data` and shows the PIN / Import dialog. After the import succeeds or the dialog is dismissed, if the activity restarts (e.g. tapping the app icon, task switching, rotating device, or recreating activity), `onCreate()` re-reads the un-cleared `intent.data` from the launching intent and re-prompts the user with the pairing PIN dialog.

## 2. Technical Specification / Findings

1. **Clear Consumed Intent**:
   - In `MainActivity.kt`: Once `handleIntent()` processes the deep link URI data, clear `intent?.data = null` (or set a dummy action / replace with clean intent via `intent = Intent(this, MainActivity::class.java)`).
   - Alternatively, keep an in-memory flag or processed URI tracker for the activity lifecycle so the same intent instance is never processed twice.
2. **Handle `onNewIntent` cleanly**:
   - Ensure `onNewIntent(intent)` processes new incoming URIs and then resets the intent data so subsequent lifecycle restarts don't re-trigger dialogs.

## 3. Implementation & Verification Plan

- [x] Clear `intent.data = null` / update `intent` in `MainActivity.kt` after processing incoming deep link.
- [x] Verify that importing via deep link followed by rotating screen or activity reload does not re-open the dialog.
- [x] Run `make check` and verify on device.
