# 066 — Separate debug signing from release signing so make install works without the release keystore

**Status**: Closed — make install works without release keystore: debug APK com.ubunatic.smarthome.app.debug (Android Debug signer, label Smarthome (dev)) installed side by side with release app on MUN5T19509000138; make release and assembleRelease fail clearly without keystore; throwaway-keystore release build v1+v2 signed; make test green. Real-key release check pending on release machine.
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

## 4. Decision

- **Debug label**: `app_name` already exists in `app/src/main/res/values/strings.xml`, so the label is a
  debug source-set override (`app/src/debug/res/values/strings.xml`), not a `resValue`.
- **Release guard**: `doFirst` on `packageRelease`/`bundleRelease` (task action, configuration-cache
  safe). `gradle.taskGraph.whenReady` was not needed; the repo does not enable configuration cache.
- **`smarthome://` scheme**: debug keeps the shared scheme. The Go CLI and app QR codecs generate and
  parse `smarthome://` URIs independently of the package name, so a distinct scheme would break
  generated QR links. Android may show a chooser when both apps are installed. Accepted for dev.
- **Data carry-over**: the `.debug` app has a new appId, so existing debug-app data (pairing keys,
  encrypted credentials) does not carry over. One-time; release app unaffected.
- **Hardcoded package names**: none found beyond `namespace`/`applicationId`; `BuildConfig` is used
  only for version fields.
- **JDK**: `make install` needs JDK 17. This machine's default is JDK 27, which `jlink` rejects in the
  Android JDK image transform. Installed JDK 17 in user space with `make setup-java`.

## 5. Verification (this machine)

- `make install`: passes. Debug APK `com.ubunatic.smarthome.app.debug`, label "Smarthome (dev)",
  signed by "Android Debug" (v2). Installed on `MUN5T19509000138`, which is now authorized; both
  `com.ubunatic.smarthome.app` and `.debug` are on the device. Log: `/tmp/066-install.log`.
- `make release` without keystore: fails with `ERROR: Keystore file not found` from `release-canary`.
  Direct `./gradlew :app:assembleRelease` fails in `:app:packageRelease` with the Gradle guard message.
- Release signing with a throwaway keystore (deleted afterwards): `assembleRelease` produces
  `com.ubunatic.smarthome.app`, v2 verified, v1 verified with `apksigner --min-sdk-version 21`
  (default `apksigner` omits v1 for minSdk 26).
- `make test`: exit 0 on the second run. The first run had one failure,
  `TerminalQrScanIntegrationTest` QUADRANTS `NotFoundException`, which did not reproduce in two full
  `:core:test --rerun-tasks` runs or in the second `make test`. Clean HEAD export also passes the full
  core suite. Root cause not established; recorded as flaky, not caused by this change.
- Logs: `/tmp/066-*`.

**Open**: acceptance item "with the keystore present, `make release` produces a release-signed APK" needs
the real keystore and minisign key, which this machine does not have. Host to run `make release` on the
release machine, then close.

/goal Make `make install` work without the release keystore via a separate `.debug` app signed
with the debug key, keep `make release` release-signed and failing clearly without the key; verify
on this machine, or stop and report when blocked on a user decision or denied permission.
