# 023 — Share FRITZ!Box account details via QR code to another app instance

**Status**: In Progress
**Priority**: P3 (Low)
**Severity**: Trivial
**Category**: Feature / UX
**Related**: [016-extract-fritz-box-secret-management-into-app-entered-credentials-with-biometric-unlock.md](016-extract-fritz-box-secret-management-into-app-entered-credentials-with-biometric-unlock.md), [019-remove-baked-in-dev-fritz-box-credentials-add-real-user-credential-entry-ui.md](019-remove-baked-in-dev-fritz-box-credentials-add-real-user-credential-entry-ui.md), [020-add-settings-gear-dialog-for-account-management-show-password-toggle.md](020-add-settings-gear-dialog-for-account-management-show-password-toggle.md)

---

## 1. Problem & Motivation

019/020 built real credential entry (typed once, encrypted at rest via
`EncryptedFritzCredentialsStore`) and a settings gear to re-edit the stored account later. But
every new device/app install still requires typing the FRITZ!Box username and password in by
hand via that dialog — tedious and error-prone on a TV-adjacent household device, and there's
currently no way to move an already-configured account from one phone/tablet running the app to
another (e.g. a second household member's device, or after a phone swap).

A QR code is a natural fit here: scan-to-share is a well-understood pattern (Wi-Fi credential
sharing, 2FA app setup, etc.) and avoids retyping a password on a second device's on-screen
keyboard.

## 2. Technical Specification / Questions to Investigate

### Decision (2026-09-03)

- Use a versioned JSON payload (`type`, `version`, `host`, `port`, `username`, `password`) so
  scanners can reject unrelated, malformed, or future incompatible QR codes.
- Keep the payload plaintext. End-to-end encryption would require communicating a second secret
  and would defeat the ticket's scan-only setup goal; transport encryption also cannot protect a
  QR code already visible to a camera. Treat the displayed QR as equivalent to showing the
  password: require an explicit warning/confirmation and remove it automatically after a short
  timeout.
- Generate QR codes locally and scan them on-device. Do not send credentials to a network service.
- Use ZXing's Apache-2.0 licensed Android libraries for generation and embedded camera scanning;
  validate the dependency and Android integration with a minimal build/test canary before wiring
  the feature into the UI.

- **Generation**: from the settings gear (020's entry point, or a new "Share account" action
  alongside it), render a QR code encoding the current stored `FritzCredentials`
  (host/port/username/password) in some serialized form.
- **Consumption**: on a second app instance, a "Scan to set up" option (likely offered as an
  alternative to typing credentials in 019's first-run dialog) that opens the camera, decodes the
  QR code, and calls `EncryptedFritzCredentialsStore.saveCredentials(...)` directly — skipping
  manual entry entirely.
- **Security**: a QR code encoding a plaintext password is itself a sensitive artifact — displayed
  on screen it could be shoulder-surfed or accidentally screenshotted/shared. Consider: a short
  display timeout, an explicit warning before showing it, and/or whether the encoded payload
  should itself be encrypted with a short-lived pairing code (scanned or typed on the second
  device) rather than carrying the raw password in the QR content directly. Needs a decision
  before implementation, not just before shipping.
- **Library**: a QR generation + scanning library will be needed (e.g. ZXing or a Jetpack/CameraX
  + ML Kit barcode-scanning combination) — not yet vetted for this project; check licensing and
  APK size impact before committing to one.
- Out of scope for this ticket as filed: this is backlog/"for later" per the user's own framing —
  no urgency, no immediate implementation expected. Revisit scope/priority when picked up.

## 3. Deliverables & Exit Criteria

- [ ] Decide the QR payload format and whether/how it's protected beyond the raw credential JSON
      (see security note above) before writing any code.
- [ ] Generate + display a QR code for the current account from the settings flow.
- [ ] Scan-and-import path on a second app instance/device, verified to produce working
      credentials without manual typing.
- **Exit criteria**: a second device can be set up by scanning a QR code shown on a first,
  already-configured device, with no password ever typed on the second device's keyboard.
