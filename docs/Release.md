---
title: Android Release
weight: 71
---

# Android Release

## Public application metadata

- Developer: Ubunatic
- Website and support: <https://ubunatic.com/smarthome/>
- Privacy policy: <https://ubunatic.com/smarthome/privacy/>
- Future source repository: <https://codeberg.org/ubunatic/smarthome>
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

## Build

Use JDK 17 for Android release builds. Android Gradle Plugin 8.7.3's lint worker crashes under the
Java 25 runtime currently installed on the development host; release lint remains enabled and must
pass on the supported runtime before publication.

For direct distribution, build a signed release APK:

```sh
make release
```

The output is `app/build/outputs/apk/release/app-release.apk`. The target fails rather than
silently producing an unsigned artifact when signing variables are missing.

For Google Play, prefer an Android App Bundle:

```sh
make release-bundle
```

The output is `app/build/outputs/bundle/release/app-release.aab`. Google Play app signing can then
manage the distribution signing key while the local key remains the upload key.

Before publishing, increment `versionCode` and update `versionName` in `app/build.gradle.kts`, run
`make test`, build the intended artifact, and retain its checksum with the release notes.

Do not publish the Git history until its historical baked-in credentials, household MAC address,
and device-specific LAN address have been removed. The Codeberg remote must remain empty until
that sanitization and a post-rewrite secret scan are complete.
