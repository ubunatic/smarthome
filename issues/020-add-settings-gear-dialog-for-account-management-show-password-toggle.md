# 020 — Add settings gear dialog for account management + show-password toggle

**Status**: Open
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

- [ ] Settings gear button added to the top-right of the main screen.
- [ ] Tapping it reopens the credential dialog, pre-filled with the current username (not the
      password), allowing the account to be changed/updated.
- [ ] Password field in the credential dialog has a working show/hide toggle.
- [ ] `./gradlew :app:assembleDebug` and `:core:test` pass.
- **Exit criteria**: a user can open Settings, see which account is configured, change it, and
  toggle password visibility while typing — without needing to clear app data to re-trigger 019's
  first-run dialog.
