# 024 — Sanitize repository history before public release

**Status**: Open
**Priority**: P1 (High)
**Severity**: Major
**Category**: Infrastructure
**Related**: [Release.md](../docs/Release.md), [PrivacyPolicy.md](../docs/PrivacyPolicy.md), [019-remove-baked-in-dev-fritz-box-credentials-add-real-user-credential-entry-ui.md](019-remove-baked-in-dev-fritz-box-credentials-add-real-user-credential-entry-ui.md)

---

## 1. Problem & Motivation

The project is preparing for public distribution through `ubunatic.com` and later source
publication on Codeberg. A pre-push audit found a household MAC address and device-specific LAN
address in the current tree and history. Earlier commits also predate issue 019's removal of baked-in
FRITZ!Box credentials and must be treated as potentially sensitive until proven otherwise.

The configured Codeberg remote had no branches or tags as of 2026-09-03. Do not push until this
ticket is closed.

## 2. Technical Specification / Findings

- Replace device-specific source defaults with first-run/runtime configuration while preserving
  Wake-on-LAN and TV control behavior.
- Replace private identifiers in tests and documentation with reserved examples.
- Audit every revision for credentials, private keys, tokens, email addresses, MAC addresses, and
  household network details without printing discovered secrets into logs.
- Rewrite affected Git history before its first publication, then expire local backup references
  only after verifying the sanitized branch.
- Rotate any real credential that existed in a commit, even if the remote was empty.
- Add a repeatable pre-publication secret scan and verify generated APK/AAB, keystore, and local
  property files remain ignored.

## 3. Exit Criteria

- [ ] Current application functionality no longer depends on committed household identifiers.
- [ ] Full Git history passes the private-data audit.
- [ ] Any historically committed credential has been rotated.
- [ ] Codeberg remote is still empty until the sanitized history is ready.
- [ ] Public website and privacy-policy links resolve before distributing the APK.
- [ ] A reviewed, signed release artifact is published without its signing material.
