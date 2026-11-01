# 065 — Import FRITZ!Box account into the Go CLI via pasted QR payload

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: [023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md](023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md)

---

/goal Copy the FRITZ!Box account payload in the app, import it with `smarthome fritzbox import`, and use the stored account from the CLI, or stop and report when blocked on a user decision or denied permission. On a loop, a hard blocker or no progress, clear the goal and write a failure report saying why it failed.

## 1. Problem & Motivation

The app can import a FRITZ!Box account from a QR code, but the Go CLI cannot. The workstation has no easy way to read the app's QR code: the dialog blocks screenshots, and the payload (about 190 random characters) is too long to type. Only the 6-digit PIN can be typed.

## 2. Technical Specification / Findings

- **App:** add a Copy button to the account QR dialog (`showFritzAccountQr` in `MainActivity.kt`). It copies the `sh1:` payload to the clipboard, marked as sensitive.
- **Go:** add `smarthome fritzbox import [payload]`.
  - Read the payload from the argument or stdin. Prompt for the PIN unless `--pin` is set.
  - Decrypt with the existing `DecryptSharePayload`.
  - Save to `~/.config/smarthome/fritzbox.json`, honoring `--config` and `--role`, through a new save function: atomic write, mode 0600, other roles kept, flat single-account files converted to the multi-role schema.
  - Refuse to replace an existing role without `--force`. Never print the password.

**Out of scope:** reading QR images or webcams (would add the `gozxing` dependency), and a command that asks for the username and password directly.

**Known risk:** the payload leaves the phone as text. It is protected only by the 6-digit PIN, because the app's shared secret is in the public source, so an intercepted payload could be brute-forced. The payload is rejected after its creation day, and the PIN must not be sent the same way as the payload.

**Local note:** the owner's existing `fritzbox.json` is mode 0644 (readable by all local users). `import` fixes this when it writes the file; until then it needs a manual `chmod 600`.

## 3. Implementation & Verification Plan

Check the live code first, since this ticket may have aged. Per the canary-first rule, build and verify the Go side first.

- Go tests: payload from argument and stdin, deep-link form, wrong PIN stores nothing, role preservation, flat-file conversion, `--force`, unparsable file left untouched, file mode 0600, no password in output.
- Manual: copy from the app on a real device, import on the workstation, then run `smarthome fritzbox status` with the stored account.
