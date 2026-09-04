# 029 — Close out tracker drift on shipped tickets

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Process
**Related**: [IssueTracking.md](../docs/IssueTracking.md), [006-research-feasibility-turn-on-example-tv-wake-on-lan.md](006-research-feasibility-turn-on-example-tv-wake-on-lan.md), [009-phase-2-fritzbox-kindersicherung-bonus-time.md](009-phase-2-fritzbox-kindersicherung-bonus-time.md), [023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md](023-share-fritz-box-account-details-via-qr-code-to-another-app-instance.md), [025-keep-qr-scanner-orientation-stable-during-account-import.md](025-keep-qr-scanner-orientation-stable-during-account-import.md)

---

## 1. Problem & Motivation

Discovered while writing [2026-09-04-three-days-to-a-public-release.md](../docs/studies/2026-09-04-three-days-to-a-public-release.md):
four tickets still read **In Progress** for work that is shipped, released, and in some
cases verified on real household devices.

| Ticket | Reality |
|---|---|
| 006 — Wake-on-LAN feasibility | Shipped in `0e41777`; WoL is in the released APK |
| 009 — Phase 2 bonus time | Shipped; child tickets 011/012/013 all Closed |
| 023 — QR credential handoff | Shipped, signed, released; verified working across two household devices |
| 025 — QR scanner orientation | Fixed in `b723254` / `e3f5fcc`, follow-up `05cca4b` |

The repo rule "commit issue changes immediately" was followed reliably when *opening* and
*updating* tickets, but not when *closing* them: the last status transition happens after
the code is verified, at which point attention has already moved to the next ticket. The
drift is therefore systematically one-directional — the tracker over-reports work in
flight and under-reports work done, which is the failure mode that most distorts a status
read of the project.

## 2. Technical Specification

- Set `**Status**: Closed` on 006, 009, 023, 025.
- Regenerate `issues/README.md` via `harnez index -d smarthome`.
- Preventive: treat the closing status flip as part of the same commit that lands the
  verified fix, not as a follow-up chore. Candidate evergreen rule for `docs/IssueTracking.md`.

## 3. Exit Criteria

- [x] Statuses corrected on all four tickets.
- [x] `issues/README.md` regenerated and consistent (`harnez index --check` exit 0).
