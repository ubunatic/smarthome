# 058 — Sanitize device identifiers from public-facing docs and studies

**Status**: Open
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
