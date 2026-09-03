# 019 — Remove baked-in dev FRITZ!Box credentials; add real user credential entry UI

**Status**: Resolved — build-time bake-in removed, AlertDialog credential-entry UI added; see
§4 "What changed" below. Verified via `:app:assembleDebug`, `:core:test`, `go build`/`go test`,
and an on-device `make install`; the fresh-state dialog itself could not be visually confirmed
because the attached device's lock screen is secured (PIN/pattern/biometric) and was not
bypassed.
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

- [x] `app/build.gradle.kts`'s host-file-reading `DEV_FRITZ_USER`/`DEV_FRITZ_PASS` bake-in
      removed.
- [x] `MainActivity` shows a real entry UI when no stored credentials exist, and saves what the
      user enters via `EncryptedFritzCredentialsStore`.
- [x] No remaining reference to `BuildConfig.DEV_FRITZ_USER`/`DEV_FRITZ_PASS` in the app module.
- [x] `./gradlew :app:assembleDebug` and `:core:test` pass; manual/described verification
      attempted — a fresh install (`pm clear` + relaunch) was performed on an attached device via
      `make install`, but the device's own lock screen (secured, PIN/pattern/biometric) could not
      be passed to visually confirm the dialog on screen. Build/install success and code review
      stand in for that last visual step; see §4.
- **Exit criteria**: no FRITZ!Box credential of any kind is compiled into the APK at build time;
  the only way credentials reach the app is the user typing them into the entry UI.

## 4. What changed

- `app/build.gradle.kts`: the `debug` build type's `fritzConfigFile` read, `user`/`pass` regex
  extraction, and both `buildConfigField("String", "DEV_FRITZ_USER"/"DEV_FRITZ_PASS", ...)` calls
  are gone from both `debug` and `release` (the `release` empty-string fields were only ever
  needed as counterparts to the `debug` fields, which no longer exist).
- `app/src/main/kotlin/com/ubunatic/smarthome/app/MainActivity.kt`: `setupFritzClient()` no
  longer reads `BuildConfig.DEV_FRITZ_USER`/`DEV_FRITZ_PASS`. It now loads credentials from
  `EncryptedFritzCredentialsStore`; if `loadCredentials()` returns `null` it builds the
  `FritzBoxTr064Client` with empty credentials (so the rest of `onCreate` doesn't crash) and
  shows a new `showFritzCredentialsDialog()` — a plain `AlertDialog` with two `EditText`s
  (username; password with `inputType = TYPE_CLASS_TEXT or TYPE_TEXT_VARIATION_PASSWORD`). On
  "Save" it calls `fritzStore.saveCredentials(...)`, rebuilds `fritzClient` via the new
  `applyFritzCredentials()` helper, and refreshes FRITZ status.
- `app/src/main/res/values/strings.xml`: added `fritz_credentials_title`,
  `fritz_credentials_message`, `fritz_username_hint`, `fritz_password_hint`,
  `fritz_credentials_save`.
- Verification: `./gradlew :app:assembleDebug :core:test` — BUILD SUCCESSFUL. `go build ./...`
  and `go test ./...` at repo root — pass, unaffected (no-op check, as expected). `make install`
  succeeded on an attached device (`adb devices` showed one); `pm clear` + relaunch left the
  device on its own secured lock screen, which was not bypassed, so the dialog's on-screen
  appearance was not visually confirmed this session.
