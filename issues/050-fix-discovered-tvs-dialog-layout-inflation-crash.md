# 050: Fix Discovered TVs Dialog Layout Inflation Crash

## Metadata
- Status: Closed
- Priority: P0
- Severity: S0
- Category: Bug
- Created: 2026-09-04
- Closed: 2026-09-04

## Context
When running network discovery for TVs ("Discover TV" button in settings), the app crashed with:
```
android.view.InflateException: Binary XML file line #12 in com.ubunatic.smarthome.app:layout/item_discovered_tv: Error inflating class <unknown>
Caused by: java.lang.UnsupportedOperationException: Failed to resolve attribute at index 11: TypedValue{t=0x2/d=0x7f030111 a=-1}, theme=...
```

## Root Cause
`item_discovered_tv.xml` referenced `app:strokeColor="?attr/colorOutline"` on `MaterialCardView`. The app theme `Theme.Smarthome` inherits from `Theme.MaterialComponents.DayNight.NoActionBar` (Material Components 1), where `colorOutline` is an unmapped theme attribute. Resolving it during view inflation triggered an `UnsupportedOperationException`.

## Resolution
1. Removed the unmapped `app:strokeColor="?attr/colorOutline"` and `app:strokeWidth="1dp"` from `MaterialCardView` in `item_discovered_tv.xml` (the card uses default elevation for visual separation).
2. Cleaned up text styling attributes to use direct `textSize`/`textStyle` consistent with other dialog cards in the project.
3. Verified compilation with `make check` and verified deployment on physical device `SP81B253A001353` via `make install`.
