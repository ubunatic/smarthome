# 034 — Allow setting color theme of app

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [018-create-a-mockup-for-a-better-app-design-style.md](018-create-a-mockup-for-a-better-app-design-style.md), [020-add-settings-gear-dialog-for-account-management-show-password-toggle.md](020-add-settings-gear-dialog-for-account-management-show-password-toggle.md)

---

## 1. Problem & Motivation

The Android app currently uses default styling with hardcoded background and card colors in layout XMLs, following system DayNight mode with no user-controllable theme preference.

Users should be able to select their preferred appearance:
1. **Night / Display Mode**: System Default, Force Dark (OLED-friendly dark slate), or Force Light.
2. **Color Palette / Accent Theme**: Allow choosing accent colors (e.g., Default Cyan/Teal, Ocean Blue, Emerald Green, Sunset Amber, or Purple) so users can customize the UI according to personal preference.

---

## 2. Technical Specification

### 2.1 Theme Preferences & Storage
- Create a `ThemeSettingsStore` (or add to settings preferences):
  - `night_mode`: `MODE_NIGHT_FOLLOW_SYSTEM`, `MODE_NIGHT_YES`, `MODE_NIGHT_NO`.
  - `accent_theme`: Identifier enum (`CYAN`, `BLUE`, `EMERALD`, `AMBER`, `PURPLE`).
- Apply night mode via `AppCompatDelegate.setDefaultNightMode(...)` at app startup (`onCreate`).

### 2.2 Color Resources & Dynamic Theming
- Define color tokens / theme styles in `res/values/themes.xml` (e.g. `Theme.Smarthome.Cyan`, `Theme.Smarthome.Blue`, etc.) setting `colorPrimary`, `colorSecondary`, and surface backgrounds.
- Refactor hardcoded layout hex colors in `activity_main.xml` and dialog layouts to reference semantic theme attributes (`?attr/colorPrimary`, `?attr/colorSurface`, etc.).

### 2.3 Settings UI
- Add a "Theme & Appearance" section in the Settings Dialog:
  - Display mode selector: Segmented button or radio buttons (*System* / *Dark* / *Light*).
  - Accent palette selector: Clickable color chips/swatches.
- Instantly apply theme changes or recreate activity smoothly upon selection.

---

## 3. Implementation & Verification Plan

- [x] Define theme styles and color palettes in `res/values/colors.xml` and `res/values/themes.xml`.
- [x] Refactor hardcoded layout color references to theme attributes.
- [x] Implement `ThemeSettingsStore` in `core/` / `app/` to persist theme choices.
- [x] Add theme and night mode controls in `dialog_settings.xml` / `MainActivity.kt`.
- [x] Unit tests for `ThemeSettingsStore` serialization and mode mappings.
- [x] Verify on physical device: switch modes (Dark/Light/System) and accent colors; verify seamless UI updates.
- [x] Run `make check` and update issue index.

### Verification Results
- `ThemeSettingsTest` verifies default values, parsing, fallback mapping, and store persistence.
- Built debug APK and installed onto physical device `SP81B253A001353` via `make install`.
- Verified clean launch of `MainActivity` with theme/accent resolution and settings dialog persistence.
- `make check` executed with 100% passing tests and legal/license lint checks.

