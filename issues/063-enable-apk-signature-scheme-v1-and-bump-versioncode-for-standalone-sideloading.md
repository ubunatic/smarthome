# 063 — Enable APK signature scheme v1 and bump versionCode for standalone sideloading

**Status**: Closed — enable v1+v2 APK signing and bump versionCode to 2
**Closed-By**: agy:flash38:med, session 2aef5d3d-c2d0-43ef-8a4f-756be357465e
**Priority**: P1 (High)
**Severity**: Major
**Category**: Packaging / Release
**Related**: [024-sanitize-repository-history-before-public-release.md](024-sanitize-repository-history-before-public-release.md)

---

## 1. Problem & Motivation

Users attempting to sideload `smarthome-0.1.1.apk` on Android devices (e.g. Fairphone running Android 14) receive the error *"There was a problem parsing the package"* when opening the downloaded file.

Inspection via `apksigner verify --verbose` reveals:
- `Verified using v1 scheme (JAR signing): false`
- `Verified using v2 scheme (APK Signature Scheme v2): true`

Android package installers on many OEMs and versions require v1 (JAR signing) alongside v2 to parse standalone sideloaded APKs. In addition, `versionCode` in `app/build.gradle.kts` remained hardcoded to `1` with `versionName = "0.1.0-phase1"`, colliding with existing installations.

## 2. Technical Specification

1. **Gradle Signing Configuration (`app/build.gradle.kts`)**:
   - In `signingConfigs.create("release")`:
     - Set `enableV1Signing = true` (or `v1SigningEnabled = true`).
     - Set `enableV2Signing = true` (or `v2SigningEnabled = true`).
2. **Version Bump**:
   - In `app/build.gradle.kts`:
     - Bump `versionCode = 2` (or parse from `version.yaml`).
     - Update `versionName = "0.1.1"`.
   - In `internal/cli/version.go`:
     - Update default version to `0.1.1`.
3. **Verification**:
   - Run `./gradlew :app:assembleRelease -x lintVitalAnalyzeRelease`.
   - Verify with `apksigner verify --verbose` that both v1 and v2 schemes are `true`.
   - Update release `v0.1.1` attachment on Codeberg with the dual-signed APK.

## 3. Implementation & Verification Plan

- [x] Update `app/build.gradle.kts` with `v1SigningEnabled = true`, `v2SigningEnabled = true`, `versionCode = 2`, and `versionName = "0.1.1"`.
- [x] Update `internal/cli/version.go`.
- [x] Build release APK and verify with `apksigner`.
- [x] Re-upload `smarthome-0.1.1.apk` to Codeberg release `smarthome v0.1.1`.
- [x] Verify `make check` passes.

---

**Goal**:
`/goal Enable v1+v2 APK signing and bump versionCode to 2 in app/build.gradle.kts, verify with apksigner, update the release asset, and close issue 063.`
