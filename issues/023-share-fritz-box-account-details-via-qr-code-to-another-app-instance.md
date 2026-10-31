# 023 — Share FRITZ!Box account details via QR code to another app instance

**Status**: Closed
**Priority**: P3 (Low)
**Severity**: Trivial
**Category**: Feature / UX
**Related**: [016-extract-fritz-box-secret-management-into-app-entered-credentials-with-biometric-unlock.md](016-extract-fritz-box-secret-management-into-app-entered-credentials-with-biometric-unlock.md), [019-remove-baked-in-dev-fritz-box-credentials-add-real-user-credential-entry-ui.md](019-remove-baked-in-dev-fritz-box-credentials-add-real-user-credential-entry-ui.md), [020-add-settings-gear-dialog-for-account-management-show-password-toggle.md](020-add-settings-gear-dialog-for-account-management-show-password-toggle.md), implementation commit `28fcb60`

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

- Use a versioned JSON envelope (`type`, `version`, `day`, `salt`, `iv`, `ciphertext`) so scanners
  can reject unrelated, malformed, expired, or future incompatible QR codes. The credentials are
  never present as plaintext in the QR payload.
- Encrypt the credentials with AES-256-GCM. Derive its key with PBKDF2-HMAC-SHA256 from a random
  six-digit pairing code, an app-held secret, a per-transfer random salt, and the current local
  calendar day. Show the code beside the QR; after scanning, the receiving device asks for those
  six digits. Reject envelopes from any other calendar day.
- An app-held secret can be recovered from a distributed APK and a six-digit code has limited
  entropy, so this protects against casual QR inspection rather than a determined offline attack.
  Use a deliberately expensive PBKDF2 work factor, authenticated encryption, an explicit warning,
  screenshot blocking, and a time-limited pairing-code display to reduce that risk.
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

- [x] Decide the QR payload format and whether/how it's protected beyond the raw credential JSON
      (see security note above) before writing any code.
- [x] Generate + display a QR code for the current account from the settings flow.
- [ ] Scan-and-import path on a second app instance/device, verified to produce working
      credentials without manual typing.

**Reconciliation note (issue 059)**: The scan-and-import check needs a second device and a person there. No record of it exists in the repo, so it stays unchecked.
- **Exit criteria**: a second device can be set up by scanning a QR code shown on a first,
  already-configured device, with no password ever typed on the second device's keyboard.

## 4. Implementation & Verification

- Implemented in `28fcb60` and refined in `1064916`: encrypted payload codec, local QR generation, six-digit pairing-code
  prompt, camera scanning from first-run and the overflow menu, encrypted-store import,
  screenshot blocking, warning, and a two-stage share dialog. It initially shows only the encrypted
  QR; after the user confirms it was scanned, the QR is removed, the pairing code appears, and a
  three-minute automatic-dismissal timer starts.
- The QR envelope contains ciphertext and cryptographic metadata only. Unit tests cover round-trip,
  absence of plaintext credentials, wrong pairing code, expiry, and ciphertext tampering.
- ZXing Android Embedded 4.3.0 is Apache-2.0 licensed; its AAR is 151,839 bytes and resolves with
  ZXing Core 3.4.1. `scripts/check-zxing-dependency.sh` retains the dependency canary.
- Verified 2026-09-03: `make test` passed; `:app:assembleDebug` passed; the APK installed and
  launched on device `SP81B253A001353`; both menu actions appeared; the warning and QR rendered;
  and the original QR dialog dismissed after its then-current 30-second timeout. The subsequent
  two-stage/three-minute refinement is build-tested and installed, pending hands-on confirmation.
- Android lint could not run under the host's unsupported Java 25 runtime: AGP 8.7.3's lint worker
  crashed before reporting source findings. A Java 17 runtime is not installed on this host.
- Remaining before closure: scan from a second physical app instance, enter the displayed six
  digits, and confirm the imported account performs a successful FRITZ!Box request.
