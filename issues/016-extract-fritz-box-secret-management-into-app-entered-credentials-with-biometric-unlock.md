# 016 — Extract FRITZ!Box secret management into app-entered credentials with biometric unlock

**Status**: Closed — Go-side credential abstraction landed, Android research note added. See §4.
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

- [x] `internal/fritzbox` credential loading abstracted behind an interface/seam so a future
      Android-side implementation isn't forced into the file-based shape.
- [x] Research note on Android Keystore + BiometricPrompt approach (even if app-side
      implementation itself is a later ticket).
- [x] Exit criteria: either a working credential abstraction lands, or (if scope turns out larger
      than one ticket) this is split into a research ticket + implementation ticket with a clear
      note here on why. — A working abstraction landed (see §4); no split was needed, the scope
      fit in one ticket.

## 4. What Was Done

### 4.1 Go-side credential abstraction

`internal/fritzbox/config.go` now exposes a `CredentialSource` interface:

```go
type CredentialSource interface {
    // Load returns the Config for the given role. An empty role means the
    // implementation's default role (for file-based sources, DefaultRole).
    Load(role string) (*Config, error)
}
```

`FileCredentialSource` (a struct with a `Path` field) is the existing flat-file/multi-role JSON
loader, now implementing `CredentialSource.Load`. The package-level `LoadConfig(customPath,
role string) (*Config, error)` function is preserved byte-for-byte in signature and behavior —
it's now a thin wrapper (`FileCredentialSource{Path: customPath}.Load(role)`). No call sites in
`cmd/fritzbox/main.go` or `cmd/example-tv/main.go` needed to change.

This gives a future Android-side implementation (e.g. a `KeystoreCredentialSource`) a `Config`-
returning seam to implement without being forced into "read a JSON file from a path" shape —
it just implements `Load(role string) (*Config, error)` however it likes (e.g. decrypt from
`EncryptedSharedPreferences` after a successful `BiometricPrompt` unlock) and the TR-064 client
code that only depends on the resulting `*Config` doesn't change at all.

Verified with `go build ./...` and `go test ./...` from the repo root — both pass, no existing
behavior changed.

### 4.2 Research note: Android Keystore + BiometricPrompt

Goal: user types FRITZ!Box username/password once during app setup; on every subsequent app
use, the credential is unlocked via fingerprint/biometric (or device PIN/pattern fallback)
rather than retyped.

**Storage**: `androidx.security.crypto.EncryptedSharedPreferences` (Jetpack Security,
`androidx.security:security-crypto`). It wraps a normal `SharedPreferences` file but encrypts
both keys and values with AES-256-GCM/SIV, using a master key generated and held in the Android
Keystore (`MasterKey` / legacy `MasterKeys.AES256_GCM_SPEC`). The raw key material never leaves
the Keystore's hardware-backed (StrongBox/TEE, where present) boundary — the app only ever gets
back plaintext after the OS unwraps it on request. This is the standard, Google-documented
pattern for "small amount of sensitive data, app-private, no server round trip" and replaces
the older, now-deprecated approach of hand-rolling `Cipher` calls against a Keystore-backed
`SecretKey`.

**Gating access with biometrics**: `EncryptedSharedPreferences` alone does not require
biometric auth to read — a compromised/rooted device or a use-after-lock-screen-bypass could
still read it while the app process is alive. To require "fingerprint each time," the standard
composition is:

1. Generate the Keystore key with `setUserAuthenticationRequired(true)` (and, on API 30+,
   `setUserAuthenticationParameters(timeout, KeyProperties.AUTH_BIOMETRIC_STRONG)` or
   `AUTH_DEVICE_CREDENTIAL` for the PIN/pattern fallback) so the key is unusable by Keystore
   until a fresh biometric/device-credential auth ceremony succeeds.
2. Drive that ceremony with `androidx.biometric.BiometricPrompt`, which shows the system
   biometric UI and supports the fallback to device PIN/pattern/password automatically when
   configured with `BiometricManager.Authenticators.BIOMETRIC_STRONG | DEVICE_CREDENTIAL`.
3. On success, `BiometricPrompt.AuthenticationCallback.onAuthenticationSucceeded` hands back a
   `CryptoObject` wrapping the now-unlocked `Cipher`/`SecretKey`, which is then used to decrypt
   the value read out of `EncryptedSharedPreferences` (or, equivalently, the biometric-gated
   key can itself be the `EncryptedSharedPreferences` master key, gating the whole preference
   file behind one unlock).

**One-time entry UX**: a first-run "Set up FRITZ!Box access" screen with two plaintext fields
(username, password) plus a short explainer ("stored encrypted on this device, unlocked by
fingerprint"). On submit, the credential is written once via
`EncryptedSharedPreferences.edit()...apply()` under a biometric-gated key generated in that
same flow. Every subsequent app launch/action that needs the credential triggers
`BiometricPrompt.authenticate(...)`; success decrypts and hands the `Config`-equivalent back to
the TR-064 client via a `CredentialSource.Load` implementation; failure/cancel routes back to
either "retry" or (rarely) "re-enter credentials," e.g. after the user revokes all biometrics
in device settings, which invalidates biometric-bound keys.

**Explicitly out of scope for this ticket**: no Kotlin/Android code, no actual
`KeystoreCredentialSource` implementation, no UI mockups. This ticket only delivers (a) the
Go-side `CredentialSource` seam described in §4.1, so the shape is ready to be implemented
against, and (b) this research note. The Android implementation itself belongs to the issue
002+ app line of work and was judged not to need its own ticket right now — the note above is
concrete enough to pick up directly when that work starts; a dedicated ticket can be filed at
that time if it turns out to need its own tracking.
