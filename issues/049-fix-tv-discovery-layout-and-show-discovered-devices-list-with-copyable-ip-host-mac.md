# 049 — Fix TV discovery layout and show discovered devices list with copyable IP/host/MAC

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug / UI
**Related**: [030-discover-tv-ip-and-mac-directly-via-app.md](030-discover-tv-ip-and-mac-directly-via-app.md), [042-fix-tv-qr-mac-overwrite-and-prefer-hostname.md](042-fix-tv-qr-mac-overwrite-and-prefer-hostname.md)

---

## 1. Problem & Motivation

In the Settings dialog (`dialog_settings.xml`):
1. **Broken layout wrapping**: The top row contains the "Discover TV" and "Share TV" buttons alongside a progress bar and `tvDiscoverStatus` TextView in a single horizontal `LinearLayout`. Because the buttons take up most of the horizontal width on standard phone screens, the remaining space for `tvDiscoverStatus` is extremely narrow (a few pixels wide), causing the text "Discovering TV..." to wrap vertically character-by-character into:
   ```text
   D
   is
   o
   v
   e
   r
   ...
   ```
2. **Device list display & manual copy**: Currently, when discovery finishes, it either auto-fills the inputs (if 1 device) or shows an alert picker, but users cannot view a structured list of detected devices with the ability to copy or inspect individual IP/host/MAC values manually if needed.

---

## 2. Technical Specification / Findings

1. **Layout Fix**:
   - Move `tvDiscoverProgress` and `tvDiscoverStatus` out of the button row into a dedicated status container row below the action buttons.
   - Give `tvDiscoverStatus` full width with proper margins so status messages like "Scanning network…" or "Discovered Example TV 55 (tv.local)" render legibly on a naturally wrapped line.
2. **Discovered Devices Display & Copy**:
   - Provide a clean dialog (`dialog_discovered_tvs.xml` + `item_discovered_tv.xml`) showing each discovered TV (Name, Model, Host/IP, MAC address).
   - Allow tapping "Use this TV" or the device card to apply host & MAC to settings.
   - Include dedicated copy buttons and long-press handlers on host and MAC rows to copy values directly to Android `ClipboardManager` with toast confirmation.
   - Tapping the discovery status text opens the discovered devices list when devices are found.

---

## 3. Implementation & Verification Plan

- [x] Refactor `dialog_settings.xml` TV discovery row so buttons and status text are in separate, clean horizontal/vertical rows.
- [x] Implement discovered devices list with tap-to-select and copy-to-clipboard functionality.
- [x] Verify visually on device `SP81B253A001353` that "Discovering..." and results render without broken vertical wrapping.
- [x] Run `make check` and deploy with `make install`.
