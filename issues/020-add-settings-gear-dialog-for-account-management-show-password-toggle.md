# 020 — Add settings gear dialog for account management + show-password toggle

**Status**: Resolved
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: UX
**Related**: [019-remove-baked-in-dev-fritz-box-credentials-add-real-user-credential-entry-ui.md](019-remove-baked-in-dev-fritz-box-credentials-add-real-user-credential-entry-ui.md)

---

## 1. Problem & Motivation

019 added a real one-time credential-entry `AlertDialog` (username + masked password) that only
fires automatically when `EncryptedFritzCredentialsStore.loadCredentials()` returns `null`. There
is currently no way for the user to:

- Re-open that dialog later to change the stored FRITZ!Box account (e.g. after rotating the
  password, or switching which account the app uses).
- See the password they're typing while entering it — the current dialog's password `EditText`
  is always masked, which makes typos easy to miss on a one-time setup screen where getting it
  right matters (a wrong password just silently fails TR-064 auth later, with no immediate
  feedback in the entry dialog itself).

## 2. Technical Specification

1. Add a settings (⚙️) icon/button to the top-right of `MainActivity`'s toolbar/app bar (check
   current `app/src/main/res/layout/activity_main.xml` structure and menu resources — a
   `Toolbar` + `menu/main_menu.xml` `MenuItem` is the standard Android pattern here; add one if
   none exists yet).
2. Tapping it re-opens the same credential dialog introduced in 019
   (`MainActivity.showFritzCredentialsDialog()`) pre-filled with the currently stored username
   (never pre-fill the password field — re-entry only, don't display a previously-saved secret
   back out of the encrypted store into a plaintext field on open). Saving overwrites the stored
   credentials via `EncryptedFritzCredentialsStore.saveCredentials(...)`, same as first-run entry.
3. Add a "show password" toggle to the password field in that dialog (the standard Material
   `TextInputLayout` `app:passwordToggleEnabled="true"` end-icon pattern, or an explicit
   eye-icon `ImageButton` that flips the `EditText`'s `inputType` between
   `TYPE_TEXT_VARIATION_PASSWORD` and plain text) — applies to both the first-run flow from 019
   and this ticket's re-opened settings flow, since they share the same dialog.
4. Keep this scoped to account management (view/edit the one stored FRITZ!Box account). Do not
   add unrelated settings/preferences in this ticket — if other settings are wanted later, they
   get their own ticket.

## 3. Deliverables & Exit Criteria

- [x] Settings gear button added to the top-right of the main screen.
- [x] Tapping it reopens the credential dialog, pre-filled with the current username (not the
      password), allowing the account to be changed/updated.
- [x] Password field in the credential dialog has a working show/hide toggle.
- [x] `./gradlew :app:assembleDebug` and `:core:test` pass.
- **Exit criteria**: a user can open Settings, see which account is configured, change it, and
  toggle password visibility while typing — without needing to clear app data to re-trigger 019's
  first-run dialog.

## 4. What changed

- `app/src/main/res/layout/activity_main.xml` — root changed from a bare `ConstraintLayout` to a
  vertical `LinearLayout` containing a `MaterialToolbar` (`@+id/toolbar`) plus a `ScrollView`
  wrapping the original `ConstraintLayout` content (unchanged internally) so the toolbar always
  stays pinned above the scrollable dashboard.
- `app/src/main/res/menu/main_menu.xml` — new options menu with one item, `action_settings`,
  showing the gear icon with `app:showAsAction="always"`.
- `app/src/main/res/drawable/ic_settings_24.xml` — new inline vector gear icon (standard Material
  "settings" glyph), since no drawable resource for it existed in the project yet.
- `app/src/main/res/layout/dialog_fritz_credentials.xml` — new dialog layout: two
  `TextInputLayout`/`TextInputEditText` pairs (username, password) with
  `app:passwordToggleEnabled="true"` on the password field's `TextInputLayout`, replacing the
  previous purely-programmatic `EditText` pair so the Material password-toggle end-icon works.
- `app/src/main/res/values/strings.xml` — added `action_settings` and
  `fritz_credentials_reopen_message` (distinct dialog message for the reopen flow, explaining the
  password field is left blank and only overwritten if re-entered).
- `app/src/main/kotlin/com/ubunatic/smarthome/app/MainActivity.kt`:
  - `setSupportActionBar(binding.toolbar)` wired in `onCreate`.
  - `onCreateOptionsMenu`/`onOptionsItemSelected` added; selecting `action_settings` reopens
    `showFritzCredentialsDialog(fritzStore, reopen = true)`.
  - `fritzStore` promoted from a local var in `setupFritzClient()` to a class field so the menu
    handler can reach it.
  - `showFritzCredentialsDialog()` refactored to take a `reopen: Boolean` param: it now inflates
    `DialogFritzCredentialsBinding` instead of building `EditText`s by hand. When `reopen` is
    true it pre-fills only the username field (via a fresh `fritzStore.loadCredentials()?.username`
    read — the password is never read back into the UI), uses the reopen message string, and is
    cancelable with a Cancel button; first-run behavior (`reopen = false`) is unchanged
    (non-cancelable, original message, blank fields).
  - Unused `android.text.InputType`, `android.view.Gravity`, `android.widget.EditText`,
    `android.widget.LinearLayout` imports removed (no longer needed after the layout-XML switch).

## 5. Verification

- `./gradlew :app:assembleDebug :core:test` — BUILD SUCCESSFUL, `core:test` passed (cached,
  no core-module changes in this ticket).
- `go build ./...` and `go test ./...` at repo root — both pass (no-op check, no Go files
  touched).
- `adb devices` returned no attached devices in this session, so `make install` and on-screen
  visual confirmation of the gear icon / reopened dialog / password toggle could **not** be
  performed — same limitation noted by the 019 agent. Verification here is build/compile-level
  only (Kotlin compiles against the generated `DialogFritzCredentialsBinding`/menu resources,
  XML resources are valid per `assembleDebug`'s resource merge/compile steps).
