# 059 — Reconcile closed issue checklists with implementation state

**Status**: Closed — Reconciled closed-issue checklists against git history and code. Checked off verified items: 057 items 1-4 (commit 58d20b8: wakeOnLANByMACAddress in FritzBoxTr064Client.kt, wifiMac/wiredMac in TvSettings, MainActivity dual-MAC wake, unit tests); 005 items 1-2 (connectTimeout in OkHttpTvSocket.kt, turnOff disconnect handling). Left open with notes, as they need a device or a decision: 057 make check and device install (no record); 005 timeout test coverage (partial) and phone check; 006 phone end-to-end check; 009 live FRITZ!Box web UI check; 010 items superseded by the decision to remove the Tagesschau button; 018 mockup review; 023 second-device scan; 025 on-device permission dialog check.
**Closed-By**: claude:haiku:med, session smarthome-dev-059
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Documentation
**Related**: [057-implement-improved-multi-interface-and-router-assisted-wake-on-lan-in-mobile-app.md](057-implement-improved-multi-interface-and-router-assisted-wake-on-lan-in-mobile-app.md)

---

## 1. Problem & Motivation

Issue 057 is marked Closed, and commits `58d20b8` and `bf2007d` record the multi-interface and router-assisted Wake-on-LAN implementation and its protocol guide. However, all five tasks under its “Implementation & Verification Plan” remain unchecked. This makes the ticket's completion state and audit trail disagree.

## 2. Technical Specification / Findings

Review closed issue files for unchecked implementation or verification tasks. Check off only work supported by source changes, tests, or recorded verification; reopen or clarify tickets when completion cannot be established.

## 3. Implementation & Verification Plan

- [x] Reconcile issue 057's checklist against the implementation and available test/verification evidence.
- [x] Search other closed tickets for the same inconsistency and correct confirmed cases.
- [x] Run `harnez index` and confirm the tracker index reflects any status changes.
