# 058 — Sanitize device identifiers from public-facing docs and studies

**Status**: Closed — Sanitized TV MACs, the Android serial, and the household and carrier IPs in docs/ and docs/studies/ (replaced with 02:00:00:00:00:xx, DEVICE_SERIAL_EXAMPLE, 192.0.2.x). Added an 8th leak check to check-legal-compliance.sh that runs in make legal-check and make check; make check passes. issues/*.md still holds real values and is tracked as a follow-up.
**Closed-By**: claude:haiku:med, session smarthome-dev-058
**Priority**: P1 (High)
**Severity**: Major
**Category**: Security
**Related**: [024-sanitize-repository-history-before-public-release.md](024-sanitize-repository-history-before-public-release.md)

---

## 1. Problem & Motivation

Public-facing documentation contains identifiers for physical household devices. For example, `docs/studies/2026-09-05-waking-webos-tv-from-cold-off-deep-standby.md` publishes two complete hardware MAC addresses, and `docs/studies/2026-09-05-companion-sprint-tv-discovery-volume-and-theming.md` includes an Android device serial. Similar details appear in issue reports. These values are unnecessary to explain the engineering work and may identify or expose private devices if the material is republished.

## 2. Technical Specification / Findings

- Replace real MAC addresses, serials, private network addresses, and household-specific names with clearly labeled example values in docs, studies, and issue files intended for public consumption.
- Preserve reproducible protocol behavior using reserved/documentation examples where possible.
- Extend the pre-publication scan or add a focused check so future studies do not reintroduce device identifiers.

## 3. Implementation & Verification Plan

- Search tracked public-facing text for MAC address patterns, device serials, private hostnames, and private IP addresses.
- Review each match to distinguish documented generic examples from real household values.
- Verify the public-safe scan catches the findings and passes after redaction.

## 4. Checklist

- [x] Replace the two TV MACs in `docs/studies/2026-09-05-waking-webos-tv-from-cold-off-deep-standby.md` and `docs/WebOsProtocol.md` with `02:00:00:00:00:01` (Wi-Fi) and `02:00:00:00:00:02` (wired).
- [x] Replace the Android serial in `docs/studies/2026-09-05-companion-sprint-tv-discovery-volume-and-theming.md` with `DEVICE_SERIAL_EXAMPLE`.
- [x] Replace the household LAN IP and the carrier IP in `docs/studies/2026-09-02-kickoff-turn-off-example-tv.md` with RFC 5737 documentation addresses `192.0.2.50` and `192.0.2.2`.
- [x] Replace the TV MAC `00:11:22:33:44:55` in the same study with `02:00:00:00:00:03`.
- [x] Add a leak check (MAC, RFC 1918 IPv4, `SP…` serial) for `docs/` (which includes `docs/studies/`) to `scripts/check-legal-compliance.sh` step 8; `make legal-check` and `make check` run it. Detection verified on a sample file.
- [x] `make check` and `make legal-check` pass; `make install` run (Go binary installed, no Android device attached so APK not installed).
## 5. Follow-ups (not part of this issue's scope)

- `issues/*.md` still contains household LAN IPs (20 files), TV MAC addresses in full and compact form (7 files, e.g. 033, 038, 057), and the Android serial (17 files, e.g. 004, 051, 055, 057). The values are deliberately not repeated here. The issue files are public too; sanitizing them is a separate decision.
- `make secret-scan` fails on the pre-existing tracked file `website/dist/smarthome-0.1.0-phase1.apk`. Untracking it is a decision for the owner, so it is not changed here.
