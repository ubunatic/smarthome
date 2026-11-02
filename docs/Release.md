---
title: Android Release
weight: 71
---

# Android Release

## Public application metadata

- Developer: Ubunatic
- Website and support: <https://ubunatic.com/smarthome/>
- Privacy policy: <https://ubunatic.com/smarthome/privacy/>
- Source repository: <https://codeberg.org/ubunatic/smarthome>
- Android application ID: `com.ubunatic.smarthome.app`

Store-specific contact email, website, phone number, descriptions, screenshots, privacy-policy
URL, and Data Safety answers belong in the store console. They are not embedded into signing
configuration or committed as private account data.

## Release signing

Never commit a signing keystore or its passwords. Keep the keystore outside the repository and
provide these environment variables when building:

```sh
export SMARTHOME_RELEASE_STORE_FILE=/absolute/path/to/smarthome-release.jks
export SMARTHOME_RELEASE_STORE_PASSWORD='...'
export SMARTHOME_RELEASE_KEY_ALIAS='...'
export SMARTHOME_RELEASE_KEY_PASSWORD='...'
```

Create the key once, store it in a backed-up password manager or secure offline location, and do
not regenerate it for later updates:

```sh
keytool -genkeypair \
  -keystore /absolute/path/to/smarthome-release.jks \
  -alias smarthome \
  -keyalg RSA -keysize 4096 -validity 10000
```

### Debug and release builds

Debug and release builds use different keys and different application IDs, so they never conflict:

- **Debug** (`make install`, `:app:assembleDebug`): signed with Gradle's local
  `~/.android/debug.keystore` (auto-created). It never uses the release keystore, so `make install`
  works on a machine without `smarthome-release.jks`. The appId is `com.ubunatic.smarthome.app.debug`
  and the launcher label is "Smarthome (dev)", so it installs side by side with the release app.
  Debug data (pairing keys, encrypted credentials) does not carry over from older debug installs,
  which used the release appId.
- **Release** (`make release`, `:app:assembleRelease`, `:app:bundleRelease`): requires the keystore
  variables above and the keystore file. Without them, `make release` fails with an explicit error;
  the Gradle build also refuses to package an unsigned release.
- Both builds accept the `smarthome://` deep-link scheme. If both apps are installed, Android may
  show a chooser when a `smarthome://` link is opened.

### Signature Schemes (v1 JAR + v2 APK Scheme)
For standalone distribution and sideloading on Android devices, release APKs must be signed using
both **v1 (JAR signing)** and **v2 (APK Signature Scheme v2)**. If only v2 is enabled, Android's
package installer on various OEM devices (e.g. Fairphone, Pixel) will fail during download installation
with *"There was a problem parsing the package"*. Both are configured in `app/build.gradle.kts`:
```kotlin
enableV1Signing = true
enableV2Signing = true
```

## Build

Use JDK 17 for Android release builds. Android Gradle Plugin 8.7.3's lint worker crashes under the
Java 25 runtime currently installed on the development host; release lint remains enabled and must
pass on the supported runtime before publication.

The release workflow follows the same staged pattern as mature sibling projects:

```text
release-canary -> release-preflight -> release-build -> release-sign -> release
```

`release-canary` checks JDK 17, Android `apksigner`, Minisign, the Android signing variables, and
both key files. `release-preflight` additionally requires a clean worktree and runs the complete
test suite, Android lint, and the ZXing dependency canary. `release-build` creates and verifies the
signed APK, copies it to a versioned `dist/` filename, and creates `SHA256SUMS`. `release-sign`
signs that manifest with Minisign. No release target pushes Git or publishes website content.

Set the Minisign key path if it differs from the default:

```sh
export MINISIGN_KEY_FILE=/absolute/path/to/smarthome-minisign.key
```

Inspect the version, paths, working tree, and commits since the last tag before building:

```sh
make release-info
make release-diff
```

For direct distribution, build a signed and checksummed release APK:

```sh
make release
```

The distributable outputs are:

```text
dist/smarthome-<version>.apk
dist/SHA256SUMS
dist/SHA256SUMS.minisig
```

The target fails rather than silently producing an unsigned artifact when signing configuration,
verification tooling, tests, lint, or the clean-tree check is missing.

For Google Play, prefer an Android App Bundle:

```sh
make release-bundle
```

The output is `dist/smarthome-<version>.aab`, with `dist/SHA256SUMS.aab`. Google Play app signing
can then manage the distribution signing key while the local key remains the upload key.

Publication remains a separate, explicit operation. Once the project website exists and issue 024
is closed, copy the versioned APK, checksum manifest, and Minisign signature into the website's
download assets, verify relative links in a local preview, then run `uman website sync smarthome`
only after explicit confirmation. Source/tag publication to Codeberg is independent of website
publication.

Before publishing, increment `versionCode` and update `versionName` in `app/build.gradle.kts`, run
`make test`, build the intended artifact, and retain its checksum with the release notes.

Do not publish the Git history until its historical baked-in credentials, household MAC address,
and device-specific LAN address have been removed. The Codeberg remote must remain empty until
that sanitization and a post-rewrite secret scan are complete.
