# 019 — Remove baked-in dev FRITZ!Box credentials; add real user credential entry UI

**Status**: Open
**Priority**: P1 (High)
**Severity**: Major
**Category**: Security / UX
**Related**: [016-extract-fritz-box-secret-management-into-app-entered-credentials-with-biometric-unlock.md](016-extract-fritz-box-secret-management-into-app-entered-credentials-with-biometric-unlock.md)

---

## 1. Problem & Motivation

Ticket 016 planned "the user types FRITZ!Box username/password once, stored encrypted, unlocked
by biometrics thereafter." The concurrent work on the app (a separate line of development
running alongside 016's Go-side abstraction) already built the encrypted-storage half of this —
`app/src/main/kotlin/com/ubunatic/smarthome/app/EncryptedFritzCredentialsStore.kt` — but there is
**no UI that lets the user actually enter credentials**. Instead, `MainActivity.setupFritzClient()`
falls back to `BuildConfig.DEV_FRITZ_USER`/`DEV_FRITZ_PASS`, which `app/build.gradle.kts`'s
`debug` build type populates by **reading the host machine's `~/.config/smarthome/fritzbox.json`
at build time** and regex-extracting `user`/`pass` straight into `BuildConfig` fields compiled
into the debug APK.

This is exactly the "baked in" pattern the user explicitly does not want: the developer's own
FRITZ!Box password ends up compiled into a debug APK artifact rather than the app ever asking a
real user to type it in. (Release builds correctly hardcode empty strings for these fields, so
this doesn't currently leak into release builds — but the mechanism itself is wrong even for
debug/dev use, and there's still no path for a real user, e.g. testing on a second device, to
enter their own credentials at all.)

## 2. Technical Specification

1. **Remove the build-time credential baking** in `app/build.gradle.kts`: delete the `debug`
   block's `fritzConfigFile`/regex/`buildConfigField("String", "DEV_FRITZ_USER"/"DEV_FRITZ_PASS", ...)`
   logic entirely (and the matching empty-string fields in `release`, if no longer referenced
   anywhere).
2. **Add a real credential-entry UI**: when `EncryptedFritzCredentialsStore.loadCredentials()`
   returns `null` (first run, or after `clearCredentials()`), show a setup dialog/screen with
   username + password fields (password field masked, per Android's standard `inputType`
   password + reveal-toggle convention already present in this module's resources) instead of
   silently falling back to any build-time value. On submit, call
   `EncryptedFritzCredentialsStore.saveCredentials(...)` and proceed with `setupFritzClient()`.
   A plain `AlertDialog` with two `EditText`s (or a small dedicated layout) is enough — this does
   not need to be a polished screen; ticket 018's mockup/token work can inform styling later, but
   is not a blocker.
3. Remove `MainActivity`'s references to `BuildConfig.DEV_FRITZ_USER`/`DEV_FRITZ_PASS` entirely.
4. Out of scope for this ticket (tracked separately, see 016 §4.2's research note): gating the
   encrypted store behind `BiometricPrompt` on every unlock. This ticket only removes the
   bake-in and adds real one-time entry; biometric-gated *re*-unlock on each use can be a
   follow-up if wanted.
5. Verify: a clean `~/.config/smarthome/fritzbox.json`-free build (or simply deleting the app's
   data / running `clearCredentials()`) shows the entry dialog instead of silently working via a
   baked-in credential. `./gradlew :app:assembleDebug` and `:core:test` must still pass.

## 3. Deliverables & Exit Criteria

- [ ] `app/build.gradle.kts`'s host-file-reading `DEV_FRITZ_USER`/`DEV_FRITZ_PASS` bake-in
      removed.
- [ ] `MainActivity` shows a real entry UI when no stored credentials exist, and saves what the
      user enters via `EncryptedFritzCredentialsStore`.
- [ ] No remaining reference to `BuildConfig.DEV_FRITZ_USER`/`DEV_FRITZ_PASS` in the app module.
- [ ] `./gradlew :app:assembleDebug` and `:core:test` pass; manual/described verification that a
      fresh install (no stored credentials) prompts for entry rather than silently working.
- **Exit criteria**: no FRITZ!Box credential of any kind is compiled into the APK at build time;
  the only way credentials reach the app is the user typing them into the entry UI.
