# 2026-09-05 — Companion Sprint: TV Discovery, Volume Controls, UI Theming & Go Companion CLI

## 1. Header & Context

**Date**: 2026-09-04 18:00 CEST → 2026-09-05 00:20 CEST (~6 hours wall clock)
**Scope**: Focused sprint covering Issues 033–050. Unified Go companion CLI (Cobra), TV discovery UI overhaul & copyable device lists, TV volume controls, theme and accent color switching, fast/quiet development builds, and fixing on-device layout inflation crashes.
**Commit range**: `b6ab078` → `7d6ade4`, 35 commits.
**Key Milestones**:
1. Unified standalone Go tools into a single Cobra `smarthome` binary (`smarthome tv`, `smarthome fritz`, `smarthome qr`).
2. Implemented TV Volume Up / Down / Mute controls across Go CLI and Android app.
3. Added App appearance settings (Theme modes: System / Dark / Light, and 5 accent colors: Teal, Ocean, Emerald, Amber, Purple) with mutually exclusive Material `ChipGroup`.
4. Overhauled network TV discovery in the app: detached scanning status into a dedicated row, rendered discovered devices as structured cards with copyable IP/host/MAC, and fixed layout inflation theme-attribute crashes on device.
5. Optimized developer ergonomics: quiet `make install` (`-q --console=plain`) and concurrent installation of the Go companion binary.

---

## 2. Executive Summary & Key Outcomes

Following the initial 3-day MVP release, this sprint elevated `smarthome` from a functional prototype into a refined, multi-platform companion suite:
- **Zero Open S0/P0 Regressions**: All 18 tickets across issues 033 to 050 were systematically implemented, verified with tests, and closed.
- **Go Companion CLI Unification (Issue 041)**: Replaced separate disconnected binaries with a single structured Cobra application (`smarthome`) supporting subcommands, help trees, and shared configuration.
- **On-Device Discovery & Inspection (Issue 049 & 050)**: Rebuilt the TV discovery UI into a dedicated dialog showing rich device cards with one-tap clipboard copy actions for Host and MAC addresses.
- **Theme & Design Customization (Issue 034 & 046)**: Added dynamic DayNight theme switching and persistent accent color palettes.
- **Zero Zombie / Clean Teardown**: Maintained strict process hygiene with no orphan background tasks or lingering adb/gradle processes.

---

## 3. Engineering & Agentic Coding Learnings

### 3.1 Material Theme Attribute Resolution & Inflation Hazards
- **The Pitfall**: Using attributes such as `?attr/colorOutline` or modern Material3 tokens when the base theme inherits from `Theme.MaterialComponents.DayNight.NoActionBar` causes runtime inflation failures (`UnsupportedOperationException: Failed to resolve attribute at index 11`).
- **The Fix & Invariant**: Ensure layouts in projects using Material Components 1 stick to standard theme tokens (`?android:attr/textColorPrimary`, `?attr/colorSurface`, `?attr/colorPrimary`) or define custom theme attributes explicitly in `res/values/themes.xml`.

### 3.2 Developer Ergonomics & Token Conservation
- Verbose Gradle output during `make install` was flooding terminal logs and agent context windows with thousands of progress lines.
- Adding `-q --console=plain` to `gradlew installDebug` cut log output by over 95%, dramatically speeding up iteration and saving context tokens.

### 3.3 UI Radio / Chip Mutual Exclusion
- Material `ChipGroup` requires `app:singleSelection="true"` and `app:selectionRequired="true"` to behave as mutually exclusive single-select groups. Without this, multi-selection or row-dependent clearing can occur.

---

## 4. Verification & Metrics

- `make check`: Passing 100% (Go unit tests, QR matrix tests, and Android unit tests).
- Live on-device verification on the test phone (serial `DEVICE_SERIAL_EXAMPLE`):
  - Discovered TV dialog renders without crash.
  - Clipboard copy triggers cleanly for Host and MAC.
  - Volume up/down commands interact with webOS TV cleanly.
  - Accent themes apply instantly and persist across restarts.
