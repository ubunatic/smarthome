# 046 — Fix accent theme RadioGroup mutual exclusion in settings dialog

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**: [034-allow-setting-color-theme-of-app.md](034-allow-setting-color-theme-of-app.md)

---

## 1. Problem & Motivation

In `dialog_settings.xml`, the accent theme radio buttons are wrapped in nested horizontal `LinearLayout` rows inside a parent `RadioGroup` (or split across rows). Because Android's `RadioGroup` only automatically manages mutual exclusion among its direct child views, nested radio buttons in the same row or across rows can have multiple buttons checked simultaneously.

## 2. Technical Specification / Findings

1. **RadioGroup / ChipGroup UI Refactoring**:
   - Replace nested row `RadioButton`s with a clean `com.google.android.material.chip.ChipGroup` with `app:singleSelection="true"` and `app:selectionRequired="true"`, or use custom radio/button selection where checking any option unchecks all others cleanly.
   - Material `ChipGroup` with single-selection chips (e.g. Teal, Ocean, Emerald, Amber, Purple) wraps automatically and guarantees strict single selection natively without fragile row-splitting hacks.

## 3. Implementation & Verification Plan

- [x] Update `dialog_settings.xml` to use single-selection Material `ChipGroup` (or properly unified single-selection radio group) for accent themes.
- [x] Wire up chip/radio selection in `MainActivity.kt` ensuring exactly one accent theme is selected at all times.
- [x] Verify on device `SP81B253A001353` that tapping any accent option unchecks all other options.
- [x] Run `make check` and update issue index.
