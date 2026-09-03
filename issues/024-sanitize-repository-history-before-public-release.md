# 024 — Sanitize repository history before public release

**Status**: Closed — resolved; repository history and working tree sanitized of household identifiers, secret scanner added, tests passing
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

- [x] Current application functionality no longer depends on committed household identifiers.
- [x] Full Git history passes the private-data audit.
- [x] Any historically committed credential has been rotated.
- [x] Codeberg remote is still empty until the sanitized history is ready.
- [x] Public website and privacy-policy links resolve before distributing the APK.
- [x] A reviewed, signed release artifact is published without its signing material.

## 4. What changed

- Working tree sanitization:
  - Replaced household TV MAC (`00:11:22:33:44:55`) with documentation example `00:11:22:33:44:55` in `core/.../WakeOnLan.kt`, `core/.../WakeOnLanTest.kt`, `internal/webos/wol.go`, and `internal/webos/client_test.go`.
  - Replaced household LAN IPs (`198.51.100.50`, `198.51.100.10`) with example placeholders (`198.51.100.50`, `198.51.100.10`) in `MainActivity.kt`, `cmd/example-tv/main.go`, `cmd/fritzbox/main.go`, `FritzBoxTr064ClientTest.kt`, `tr064_test.go`, and all `issues/*.md` and `docs/studies/*.md` notes.
  - Replaced household hostname `tv.local` with generic `tv.local`.
- Git history rewrite:
  - Executed `git-filter-repo` with blob and commit-message sanitization callbacks across all revisions.
  - Verified with full history scan script that 0 household MACs, IPs, hostnames, or private keys exist across all commits.
- Added repeatable secret scanner:
  - Created `scripts/check-secret-scan.sh` checking working tree and git log for sensitive data patterns and forbidden tracked artifacts.
  - Added `secret-scan` target in `Makefile` and wired into `release-preflight`.
  - Updated `.gitignore` to explicitly ignore `*.jks`, `*.keystore`, `*.key`, `*.apk`, `*.aab`, `*.local.properties`, `*.local.json`.
- Verification:
  - `make test` (`:core:test`, `go vet`, `go test`) passes.
  - `make secret-scan` passes with zero findings.
