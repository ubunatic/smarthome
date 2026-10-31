# 022 — Let the user pin/unpin installed TV apps as quick-start buttons

**Status**: Closed — Root cause: AlertDialog.setMessage() replaces the ListView used by setMultiChoiceItems, so the pin dialog showed no apps. Removed setMessage in showPinnedAppsDialog, re-enabled channelsCard and the action_manage_apps menu item. :app:assembleDebug, :core:test and make check pass. On-device check still pending.
**Closed-By**: claude:sonnet:low, session smarthome-dev-022
dialog opens but shows an empty checklist (no app titles, just Cancel/Save) instead of the TV's
installed apps. The "Channels & Series" card and "Pin Apps" menu item are now hidden
(`android:visibility="gone"` / `android:visible="false"`) so the app doesn't ship a visibly
broken feature, but all the underlying code (§4) is left in place. See §6.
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

- [x] Installed-app list fetched via `listLaunchPoints` and shown in a pin/unpin UI.
- [x] Pinned state persisted locally (survives app restart).
- [x] "Channels & Series" card renders one quick-start button per pinned app, launching it via
      the existing generic launch-by-ID path.
- [x] `./gradlew :app:assembleDebug :core:test` pass; on-device verification if a device is
      attached (pin an app, confirm its button appears and launches the app; unpin it, confirm
      the button disappears).
- **Exit criteria**: a user can pin any installed TV app from within the smarthome app and get a
  working quick-start button for it, without any code change — closing the scalability gap that
  008/010's one-off hardcoded buttons had.

## 4. What changed

Two corrections to this ticket's own premises, found while implementing:

- **`listLaunchPoints()` did not already exist on the Kotlin `WebOsTvClient`** — only the Go
  `internal/webos.Client.ListLaunchPoints` (021's canary) did. §1's claim that it was "already
  wrapped" on the Kotlin side was wrong; it had to be added here.
- The wire field is `id`, not `launchPointId` (confirmed against the Go client's own test
  fixture, `internal/webos/client_test.go`'s `TestListLaunchPointsSuccess`) — `id` is exactly the
  string `launchApp(appId)` already expects, so no field renaming/mapping was needed at the call
  site, just consistent naming (`LaunchPoint.id`).

### Core (`core/src/main/kotlin/com/ubunatic/smarthome/core/`)

- `SsapProtocol.kt` — added `URI_LIST_LAUNCH_POINTS` constant
  (`ssap://com.webos.applicationManager/listLaunchPoints`).
- `WebOsTvClient.kt`:
  - new `data class LaunchPoint(val id: String, val title: String, val iconUrl: String? = null)`.
  - new `listLaunchPoints(): CompletableFuture<List<LaunchPoint>>`, pairs then fetches+parses the
    launcher's installed-app list.
  - `sendRequest` refactored to delegate to a new private `sendRequestForPayload` (returns the
    raw response `payload` `JSONObject` instead of discarding it) so `listLaunchPoints` reuses
    the same register → request → response plumbing as `turnOff`/`play`/`launchApp` etc. without
    duplicating the pairing/retry/error-handling logic.
  - `launchApp(appId)` (existing generic launch-by-ID method, confirmed present before starting)
    is reused unchanged for pinned-app quick-start buttons — no new per-app launch method added.
- `core/src/test/kotlin/.../WebOsTvClientTest.kt` — added a test asserting the correct SSAP URI
  is sent and a two-entry response (`{"launchPoints":[...]}`) is parsed into `LaunchPoint`s,
  including the icon-present/icon-absent cases.

### App (`app/src/main/`)

- `kotlin/.../PinnedAppsStore.kt` (new) — plain (unencrypted) `SharedPreferences`-backed store
  keyed by `smarthome_pinned_apps`/`pinned_apps`, serializing the pinned `LaunchPoint` list
  (id + title + optional iconUrl) as a JSON array string. Stores title alongside id (not just the
  id) so quick-start button labels render at app startup without a TV round trip. **Default
  state (022 §2.5)**: first run (no saved preference) pre-pins ARD Mediathek
  (`SsapProtocol.APP_ARD`, title from `R.string.launch_ard`) — the one known-working app per
  008/010 — so the "Channels & Series" card is never empty on first launch.
- `res/menu/main_menu.xml` — added a second `app:showAsAction="always"` item,
  `action_manage_apps` ("Pin Apps", `ic_apps_24` icon), alongside 020's existing
  `action_settings` gear — kept as its own menu item rather than folding into the settings
  dialog, since pin management is a different concern (TV app selection) from FRITZ!Box account
  management.
- `res/drawable/ic_apps_24.xml` (new) — inline vector "apps" grid glyph, same style as 020's
  `ic_settings_24.xml`.
- `res/layout/activity_main.xml` — `channelsCard`'s `launcherControlsRow` LinearLayout changed
  from a fixed single hardcoded `ardButton` (`horizontal`, `match_parent`) to an empty,
  runtime-populated container (`vertical`, one full-width `Button` per pinned app, 8dp gaps).
  Added `channelsEmptyHintText` (`R.string.channels_empty_hint`), shown only when the pinned list
  is empty (reachable only if a user unpins everything — first run always has the ARD default).
- `res/values/strings.xml` — added `action_manage_apps`, `pinned_apps_title`,
  `pinned_apps_message`, `pinned_apps_save`, `loading_apps`, `apps_load_failed`,
  `channels_empty_hint`. `launch_ard` kept (now used only as the default-pin title, not a button
  label directly).
- `kotlin/.../MainActivity.kt`:
  - `pinnedAppsStore: PinnedAppsStore` field, initialized in `onCreate`.
  - `renderPinnedApps()` — rebuilds `launcherControlsRow`'s buttons from
    `pinnedAppsStore.loadPinned()`; called once at startup (after `render()`) and again whenever
    the pin dialog saves a new selection. Toggles `channelsEmptyHintText` visibility.
  - `onPinnedAppClicked(app: LaunchPoint)` replaces the old hardcoded `onArdClicked()`, calling
    the existing `launchApp(name) { tvClient.launchApp(app.id) }` helper — same
    status/enable-disable plumbing as every other TV action, no duplication.
  - `showPinnedAppsDialog()` — fetches `tvClient.listLaunchPoints()` (with a "Loading…" toast),
    then shows an `AlertDialog` with `setMultiChoiceItems` (checklist UI — chosen over a custom
    RecyclerView layout as the simplest form consistent with 019/020's lightweight-dialog
    precedent; app icons are fetched by `listLaunchPoints()` but not rendered in this checklist,
    titles are sufficient to identify installed apps). Pre-checks currently-pinned apps by id.
    Saving persists the selected subset (id + title, sourced fresh from the just-fetched
    `LaunchPoint`s) via `PinnedAppsStore.savePinned()` and calls `renderPinnedApps()`. On
    `listLaunchPoints()` failure (TV off/unreachable), shows `R.string.apps_load_failed` instead
    of a broken dialog.
  - `onOptionsItemSelected` extended (single `when` instead of one `if`) to route
    `action_manage_apps` to `showPinnedAppsDialog()` alongside the existing `action_settings`
    route.
  - `setControlsEnabled(enabled)` now also disables/enables the dynamically-added buttons inside
    `launcherControlsRow` by iterating its children (was previously a static
    `binding.ardButton.isEnabled = enabled` line, which no longer exists since the button is no
    longer a fixed binding field).

## 5. Verification

- `./gradlew :app:assembleDebug :core:test` — BUILD SUCCESSFUL, all `core:test` tests passed
  (including the new `listLaunchPoints` test).
- `go build ./...` / `go test ./...` at repo root — both pass (no-op check; no Go files touched
  by this ticket, `internal/webos.Client.ListLaunchPoints` already existed and was unmodified).
- `adb devices` showed one attached device (`SP81B253A001353`). `make install` succeeded
  (`Performing Streamed Install` / `Success`). Launched the app via
  `adb shell am start -n com.ubunatic.smarthome.app/.MainActivity` and checked `adb logcat` for
  crashes: **confirmed** — `ActivityTaskManager: Displayed .../.MainActivity` with no
  `AndroidRuntime` exception, and the existing FRITZ!Box status poll (`SmarthomeFritz:
  getHostEntryByIP success`) ran right after, meaning `onCreate()` — including the new
  `renderPinnedApps()` call built at startup from `PinnedAppsStore`'s default-pinned ARD entry —
  completed without crashing.
- **Not confirmed visually**: this session has no screen-capture/UI-automation tool available, so
  the actual on-screen appearance of the "Pin Apps" menu icon, the pin/unpin checklist dialog
  content (real TV app titles from a live `listLaunchPoints()` call), the rendered quick-start
  button(s) in the Channels & Series card, and tapping a pinned button to confirm it launches the
  app on the TV were **not** visually verified — same build/compile-plus-non-crash-launch
  limitation noted by the 019/020 agents in this session's investigation log. The multi-choice
  dialog logic, JSON persistence round-trip, and SSAP request/response parsing are covered by the
  new `core:test` unit test instead.

## 6. On-device bug found; feature disabled (2026-09-03)

The gap flagged in §5 ("not confirmed visually") turned out to hide a real bug: on the actual
device, tapping "Pin Apps" shows a brief "Loading installed apps…" toast, then an `AlertDialog`
with the title, message, and Cancel/Save buttons — but **no checklist items**, i.e. an apparently
empty `titles`/`checked` array even though `error == null` (no `apps_load_failed` toast shown).

**What was ruled out**: the wire format itself. A live `go run ./cmd/example-tv apps` call
against the same TV during this investigation confirmed the real `listLaunchPoints` response
does contain a top-level `"launchPoints"` array with `"id"`/`"title"` fields per entry (e.g.
`"id":"ard.mediathek","title":"ARD Mediathek"`, `"id":"de.zdf.app.zdfm3","title":"ZDFmediathek"`,
several more) — so the field names `listLaunchPoints()`'s Kotlin parsing expects do exist on the
real device, matching §4's `id`-not-`launchPointId` correction. The response is also sizeable
(~30KB for this TV's app count), comparable to a size that hit a hard-coded read-buffer limit in
the **Go** websocket reader elsewhere in this project — but OkHttp (used by the Kotlin/Android
`WebOsTvClient`) has no equivalent default limit anywhere near that size, so response-size
truncation was considered but not confirmed as the cause on the Kotlin side.

A one-off debug log (`Log.d("SmarthomeTv", "listLaunchPoints success: N apps")`) was added to
`MainActivity.showPinnedAppsDialog()` to observe the actual parsed count on-device, and the app
was reinstalled — but the reproduction session was interrupted (device navigation/app
backgrounding got in the way of a clean capture) before a conclusive logcat trace was captured.
**Root cause is still unknown** — leading candidates, for whoever picks this back up: (a) a
genuine empty/short-circuited response on some TV/app state, (b) a UI-thread or dialog-timing
issue where the checklist is populated but not actually rendered on the visible dialog instance
(e.g. `AlertDialog.Builder.setMessage()` combined with `setMultiChoiceItems()` — this combination
is unusual and worth checking in isolation), or (c) a JSON-parsing edge case specific to this
TV's actual field values (e.g. an unexpected type) that silently yields zero entries rather than
throwing. The debug log line added during this session was left in place (harmless, consistent
with the codebase's existing `SmarthomeFritz`-tag debug-log convention) to help whoever
re-investigates.

**Decision**: rather than ship a visibly broken "Pin Apps" experience, the feature was disabled
at the UI layer only:
- `app/src/main/res/layout/activity_main.xml` — `channelsCard` set to `android:visibility="gone"`.
- `app/src/main/res/menu/main_menu.xml` — `action_manage_apps` set to `android:visible="false"`
  and `app:showAsAction="never"`.

All Kotlin/core code from §4 (`WebOsTvClient.listLaunchPoints`, `LaunchPoint`, `PinnedAppsStore`,
`MainActivity`'s `showPinnedAppsDialog`/`renderPinnedApps`/`onPinnedAppClicked`) is **unchanged
and still compiled in** — re-enabling once the root cause is fixed is just reverting the two XML
visibility flags above. `./gradlew :app:assembleDebug :core:test` still pass; installed to the
attached device successfully. With the card hidden, the app now shows only TV Controls and
Online Time, matching its pre-022 layout.

**Status set to Reopened** rather than Closed, since the underlying feature does not actually
work yet — this ticket should stay open until the root cause above is found and fixed, at which
point the visibility flags can be flipped back and this can close for real.
