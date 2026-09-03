# 022 — Let the user pin/unpin installed TV apps as quick-start buttons

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature / UX
**Related**: [017-group-app-features-for-future-additions-tv-controls-channels-series-online-time.md](017-group-app-features-for-future-additions-tv-controls-channels-series-online-time.md), [008-add-tagesschau-and-ard-launcher-buttons.md](008-add-tagesschau-and-ard-launcher-buttons.md), [010-fix-tagesschau-launcher-404.md](010-fix-tagesschau-launcher-404.md), [021-query-the-foreground-ard-app-on-the-tv-for-its-actual-content-url-deeplink.md](021-query-the-foreground-ard-app-on-the-tv-for-its-actual-content-url-deeplink.md)

---

## 1. Problem & Motivation

So far, launcher buttons for the TV's "Channels & Series" group (017 §4) have been added one at
a time, hardcoded — Tagesschau (008, later removed in 010 §5 once it turned out to be
permanently broken) and ARD Mediathek (008, works). This doesn't scale: every new channel/app
shortcut currently requires a code change, a new string resource, a new button in
`activity_main.xml`, and a new `MainActivity` handler.

021's live investigation confirmed the TV's installed-app list is genuinely queryable —
`ssap://com.webos.applicationManager/listLaunchPoints` (already wrapped as
`WebOsTvClient.listLaunchPoints()`/`internal/webos.Client.ListLaunchPoints`) returns every
installed app with its `launchPointId`, title, and icon, without needing any extra pairing
permission (010 §4.1 already used this successfully to enumerate `tagesschau`/`ard.mediathek`
and their install timestamps). This is enough to let the user themselves pick which installed
apps get a quick-start button, instead of a developer hardcoding them one by one.

## 2. Technical Specification

1. **App list source**: use `listLaunchPoints` (already available) to fetch the TV's installed
   apps (id, display title, icon URL if present) — no new SSAP capability needed.
2. **Pin/unpin UI**: add a screen (or a dialog, consistent with the lightweight-first pattern
   019/020 used for the credential dialog) showing all installed apps with a pin/unpin toggle
   per app. Reachable from the settings gear menu added in 020 (`action_settings`) — either as a
   second menu item or a section within the existing settings flow; use judgement on the
   cleanest shape once the existing menu is reviewed.
3. **Persisted pin state**: store the set of pinned `launchPointId`s in app-local storage (plain
   `SharedPreferences` is fine here — this is not sensitive data like 016/019's credentials, no
   encryption/biometric requirement).
4. **Quick-start buttons**: in the "Channels & Series" card (017 §4's `channelsCard`,
   `launcherControlsRow`), render one button per currently-pinned app instead of (or alongside,
   pending the pin/unpin UI's own design) the current hardcoded ARD Mediathek button. Tapping a
   pinned app's button calls `WebOsTvClient.launchApp(launchPointId)` (a general launch-by-ID
   path already exists per 017 §4's "Rule for new features" — reuse it rather than duplicating
   per-app launch methods like `launchTagesschau()`/`launchArd()`).
5. **Default state**: decide a sensible default (e.g. no apps pinned initially and the card shows
   an empty/prompt state, or ARD Mediathek pre-pinned by default since it's the one known-working
   app today) — pick whichever avoids an empty first-run "Channels & Series" card looking broken.
6. Out of scope: this ticket does not need to solve 010's still-open deep-link-into-specific-content
   problem (e.g. jumping straight to a show within an app) — a "quick-start button" just needs to
   launch the app itself, same as the existing ARD Mediathek button does today.

## 3. Deliverables & Exit Criteria

- [ ] Installed-app list fetched via `listLaunchPoints` and shown in a pin/unpin UI.
- [ ] Pinned state persisted locally (survives app restart).
- [ ] "Channels & Series" card renders one quick-start button per pinned app, launching it via
      the existing generic launch-by-ID path.
- [ ] `./gradlew :app:assembleDebug :core:test` pass; on-device verification if a device is
      attached (pin an app, confirm its button appears and launches the app; unpin it, confirm
      the button disappears).
- **Exit criteria**: a user can pin any installed TV app from within the smarthome app and get a
  working quick-start button for it, without any code change — closing the scalability gap that
  008/010's one-off hardcoded buttons had.
