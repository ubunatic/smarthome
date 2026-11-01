# 066 — Separate debug signing from release signing so make install works without the release keystore

**Status**: Open
**Priority**: P1 (High)
**Severity**: Major
**Category**: Build / Developer Experience
**Related**: [060-add-robust-development-machine-bootstrap-and-android-sdk-setup-recipes.md](060-add-robust-development-machine-bootstrap-and-android-sdk-setup-recipes.md), [063 (v1+v2 signing)](README.md)

---

## 1. Problem & Motivation

The owner uses two machines: a dev machine that only runs `make install`, and a release machine
that also runs `make release`. On the dev machine (no `~/.android/smarthome-release.jks`),
`make install` fails:

```
Execution failed for task ':app:validateSigningDebug'
> Keystore file '/home/alfiz/.android/smarthome-release.jks' not found for signing config 'release'.
```

`app/build.gradle.kts` signs the **debug** build type with the release config whenever
`hasReleaseSigning` is true. `hasReleaseSigning` only checks the values are non-blank, not that the
store file exists, so a configured but absent keystore breaks every debug build.

## 2. Technical Specification

- **Debug**: always the standard `~/.android/debug.keystore` (Gradle auto-creates it),
  `applicationIdSuffix = ".debug"`, app label "Smarthome (dev)", so it installs side by side with
  the release app (different key + different appId → no signature conflict, no data wipe).
- **Release**: keep the `smarthome-release.jks` config; required only by `make release`. If the
  keystore is missing, `make release` must fail with a clear message (not silently produce an
  unsigned or debug-signed APK).
- `make install` installs the debug APK (`com.ubunatic.smarthome.app.debug`).
- Check the `smarthome://` deep-link / QR import scheme: with both apps installed Android may show a
  chooser. Accept it, or give debug a distinct scheme/host; record the decision.
- Check for code that hardcodes the package name (`BuildConfig.APPLICATION_ID`, providers,
  intents) and would break under the suffix.

## 3. Acceptance

- On a machine without `smarthome-release.jks`: `make install` builds and installs the debug APK.
- With the keystore present: `make release` produces a release-signed APK (v1+v2) as before.
- Without the keystore: `make release` fails with an explicit error.
- Release docs (signing section) mention the debug/release split.

/goal Make `make install` work without the release keystore via a separate `.debug` app signed
with the debug key, keep `make release` release-signed and failing clearly without the key; verify
on this machine, or stop and report when blocked on a user decision or denied permission.
