# 031 — Add an app icon

**Status**: Closed — launcher and adaptive icons implemented and verified on device.
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md), [018-create-a-mockup-for-a-better-app-design-style.md](018-create-a-mockup-for-a-better-app-design-style.md), [027-create-project-website-for-apk-distribution.md](027-create-project-website-for-apk-distribution.md)

---

## 1. Problem & Motivation

The Smarthome Android app currently has no custom launcher icon configured in `AndroidManifest.xml` (falling back to Android's default generic robot icon). 

A custom app icon is needed so users can easily recognize the app on their home screen / app drawer, and for consistent branding across the APK, notifications, and website distribution.

---

## 2. Technical Specification & Design

### 2.1 Design Language
- Modern smarthome visual language matching the app's dark teal/cyan/indigo palette (`#0F172A`, `#06B6D4`, `#3B82F6`):
  - A clean stylized home / smart hub silhouette combined with a media/remote or connected signal accent.
  - Distinctive contrast and clarity at small icon sizes (48dp, 72dp, 96dp, 144dp, 192dp).

### 2.2 Android Adaptive Icon Specification
- **Foreground Vector (`drawable/ic_launcher_foreground.xml`)**: Vector drawable (108x108dp with 72x72dp safe area).
- **Background (`drawable/ic_launcher_background.xml` or color value)**: Solid or gradient background matching app palette.
- **Adaptive Icon XMLs**:
  - `res/mipmap-anydpi-v26/ic_launcher.xml`
  - `res/mipmap-anydpi-v26/ic_launcher_round.xml`
- **Legacy Fallbacks**:
  - PNG / XML drawables in `mipmap-mdpi`, `mipmap-hdpi`, `mipmap-xhdpi`, `mipmap-xxhdpi`, `mipmap-xxxhdpi`.
- **Manifest Registration**:
  - Update `app/src/main/AndroidManifest.xml` `<application>` tag with `android:icon="@mipmap/ic_launcher"` and `android:roundIcon="@mipmap/ic_launcher_round"`.

---

## 3. Implementation & Verification Plan

- [x] Design SVG / vector asset for the smarthome launcher icon (foreground and background layers).
- [x] Create adaptive icon XML resources in `app/src/main/res/mipmap-anydpi-v26/` and `app/src/main/res/drawable/`.
- [x] Generate standard density mipmap drawables for legacy Android compatibility (`mdpi`, `hdpi`, `xhdpi`, `xxhdpi`, `xxxhdpi`).
- [x] Update `AndroidManifest.xml` with `android:icon` and `android:roundIcon`.
- [x] Verify build and rendering with `./gradlew assembleDebug` and `make check`.
- [x] Verify on connected device with `make install` that the app displays the new icon on the home screen / launcher.
