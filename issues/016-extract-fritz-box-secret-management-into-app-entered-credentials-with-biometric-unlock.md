# 016 — Extract FRITZ!Box secret management into app-entered credentials with biometric unlock

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Security / UX
**Related**: [014-research-least-privilege-fritzbox-user-permissions.md](014-research-least-privilege-fritzbox-user-permissions.md), [015-research-editing-combining-permissions-on-an-existing-fritz-box-user.md](015-research-editing-combining-permissions-on-an-existing-fritz-box-user.md)

---

## 1. Problem & Motivation

Right now FRITZ!Box credentials for the `fritzbox`/`example-tv` CLIs live in a plain JSON
file at `~/.config/smarthome/fritzbox.json` (flat or multi-role schema, see `internal/fritzbox/config.go`).
014/015 confirmed this account must stay full-admin — there's no least-privilege escape hatch on
FRITZ!OS 8.25 — so the credential itself is high-value: a leak grants full router control, not
just parental-control scope.

For the Android app (issue 002+ line of work) this file-on-disk pattern doesn't translate at
all — there's no `~/.config` on the device, and hardcoding or bundling the secret is worse, not
better. We want the app's user to type the FRITZ!Box username/password once, have it stored
encrypted in app-private storage, and unlocked afterward via device fingerprint/biometric auth
rather than re-entering it every session.

## 2. Technical Specification / Questions to Investigate

- Extract the current ad-hoc `~/.config/smarthome/fritzbox.json` loading (`internal/fritzbox/config.go`)
  into a clearly separated "credential source" concept so the CLI (file-based) and the future app
  (biometric-unlocked keystore) can share the TR-064 client without sharing the storage mechanism.
- For the Android side: research the standard approach (Android Keystore-backed
  `EncryptedSharedPreferences` or Jetpack Security, gated by `BiometricPrompt`) for "enter once,
  unlock with fingerprint thereafter."
- Define the one-time entry UX: a settings/setup screen where the user types FRITZ!Box
  user/pass, which is then encrypted and requires biometric (or device PIN fallback) to decrypt
  on each subsequent app use.
- Out of scope for this ticket: the actual FRITZ!Box UI checkbox/least-privilege question — that's
  closed (014/015). This ticket is purely about *where and how* the credential is stored/unlocked,
  not about reducing its privilege.

## 3. Deliverables & Exit Criteria

- [ ] `internal/fritzbox` credential loading abstracted behind an interface/seam so a future
      Android-side implementation isn't forced into the file-based shape.
- [ ] Research note on Android Keystore + BiometricPrompt approach (even if app-side
      implementation itself is a later ticket).
- [ ] Exit criteria: either a working credential abstraction lands, or (if scope turns out larger
      than one ticket) this is split into a research ticket + implementation ticket with a clear
      note here on why.
