---
title: "Story: From Single-TV Control to Multi-Device Household Management and v0.1.1 Release"
date: "2026-10-31"
kind: "story"
baseline_commit: "f6c566b05e8d343947f58b30e6c8293e2be44505"
baseline_date: "2026-10-04"
tags: ["retrospective", "story", "release", "lean-sprint", "fritzbox", "webos"]
---

# 2026-10-31 — From Single-TV Control to Multi-Device Household Management and v0.1.1 Release

## 1. Header & Context

- **Date**: October 31, 2026
- **Baseline**: Follow-up to [`docs/studies/2026-10-04-smarthome-agentic-build-story.md`](docs/studies/2026-10-04-smarthome-agentic-build-story.md) (commit `f6c566b`, October 4, 2026).
- **Scope**: Work executed between October 4 and October 31, 2026, culminating in the **v0.1.1** release on Codeberg.
- **Goals**: Resolve active backlog tickets, provide reproducible developer bootstrap recipes for secondary development machines, fix the on-device TV pinned-apps bug, sanitize public documentation of household device identifiers, expand FRITZ!Box parental control from a single TV to multi-device targets (`example-pc`), untrack accidental binaries, and publish release `v0.1.1`.

## 2. Executive Summary

This cycle transformed Smarthome from a single-app, single-television utility into an extensible multi-device household control suite and completed the release of **v0.1.1**. Key deliverables include:
1. **Developer Environment Bootstrap**: Automated `local.properties` creation and the `make doctor` (`scripts/check-dev.sh`) audit recipe for seamless cross-machine setup.
2. **Issue Tracker Hygiene**: Reconciled historical checklists in 8 closed issues against git commits, and closed issue 059.
3. **Public Hygiene**: Sanitized real household hardware MAC addresses, private IPs, and device serials across `docs/` and added an automated compliance check.
4. **Android UI Bug Fix**: Identified and resolved the `AlertDialog.Builder` conflict between `.setMessage(...)` and `.setMultiChoiceItems(...)` in issue 022, restoring the "Channels & Series" card and installed TV app quick-start buttons.
5. **Multi-Device FRITZ!Box Parental Controls**: Added secondary device support (`example-pc`, MAC `02:00:00:00:00:02`, IP `192.0.2.148`, profile `filtprof8471`) with dynamic TR-064 MAC resolution across both the Go companion CLI and Android app's "Online Time" card.
6. **Clean Release Lifecycle**: Untracked an accidental 6.3MB release APK from the git tree, bumped version to `0.1.1`, pushed to Codeberg, and published release `v0.1.1` with the signed APK attached via `fj`.

## 3. What Worked Well

- **Canary-First Verification**: Directly probing the live FRITZ!Box via Go companion commands (`smarthome fritzbox status --mac ...`) immediately identified the target device name (`example-pc`), its current IP, and its shared parental filter profile (`filtprof8471`) before writing any Android code.
- **Targeted Lean Sprints**: Delegating well-specified tickets to cheap, focused models (`agy:flash38:low`, `claude:haiku:med`, `claude:sonnet:low`, `agy:flash38:med`) under strict Host Orchestrator invariants resulted in 100% green first-turn deliveries with zero regressions.
- **Fast Host-Worker Collaboration**: Parallel execution of discovery searchers (`codex:luna:low`) while the host orchestrator refined ticket acceptance criteria kept turn overhead under 1–2 minutes per ticket.

## 4. Honest Post-Mortem (Failures, Bugs & Near-Misses)

- **Accidental Tracked Binary in Git**:
  - *Incident*: A 6.3MB APK (`website/dist/smarthome-0.1.0-phase1.apk`) was tracked in commit `9c44c71e` during a website restructuring because `.gitignore` ignored root `/dist/` but not `website/dist/`.
  - *Resolution*: Audited decompressed contents for credentials/MACs (confirmed zero private secrets), removed the file from git tracking, and verified `make check` passed.
- **Android `AlertDialog.Builder` ListView Collision (Issue 022)**:
  - *Incident*: Tapping "Pin Apps" previously opened an empty dialog with Cancel/Save but no app checklist, despite successful network responses.
  - *Cause*: Calling both `.setMessage()` and `.setMultiChoiceItems()` on `AlertDialog.Builder` caused Android's internal `AlertController` to hide the list container in favor of the message TextView.
  - *Resolution*: Removed `.setMessage()` in `MainActivity.kt`, verified in headless assemble and unit tests, and restored the UI.
- **Java Runtime Linting Incompatibility**:
  - *Incident*: AGP 8.7.3's `lintVitalAnalyzeRelease` crashed with `25.0.4.1` when run on the host's Java 25 runtime.
  - *Resolution*: Release build requires explicit Java 17 configuration (`JAVA_17_HOME` / `JAVA_HOME`).
- **CLI Subcommand Ambiguity in Forgejo CLI**:
  - *Incident*: `fj release asset upload` failed with unrecognized subcommand; `fj release asset create <release> <path> [name]` was required.

## 5. Quality & Invariants Audit

| Area | Status | Evidence |
|---|---|---|
| **Architecture & Separation** | Clean | Core protocol abstractions in Kotlin `core/`, CLI commands in Go `cmd/` & `internal/`, UI bindings in `app/`. |
| **Feature Parity** | 100% | All TR-064 multi-device operations (`--device`, `--mac`, `--ip`) available in both Go CLI and Android UI. |
| **Licensing & Legal** | 100% | REUSE 3.3 compliant across all 207 files; SPDX headers on all new scripts/code. |
| **Sanitization & Secrets** | Clean | Check #8 in `scripts/check-legal-compliance.sh` validates docs and studies against MAC/IP/serial leaks. |
| **Automated Test Suite** | 100% Pass | All Go tests (`go test ./...`), Kotlin core unit tests (`./gradlew :core:test`), and legal checks pass. |

## 6. Efficiency & Velocity Assessment

- **Commits outside issues**: 29 files changed, 1,240 insertions(+), 416 deletions(-).
- **Tickets Closed**: #060, #059, #058, #022, #061 (5 issues resolved and closed).
- **New Tickets Filed**: #062 (Generic FRITZ!Box TR-064/Lua API explorer command).
- **Cycle Turnaround**: All 5 issues developed, verified, and closed within a single 2-hour session using low-cost agent delegation.

## 7. Key Learnings & Evergreen Upstream

1. **Android Dialog Construction**: Never combine `.setMessage()` with `.setMultiChoiceItems()` in `AlertDialog.Builder`.
2. **FRITZ!Box Ticket Queuing**: "Advance: N" reflects queued 45-minute tickets (`TicketsInAdvance`) that automatically activate sequentially upon expiry; there is no per-host cancellation API in TR-064.
3. **Multi-Platform Consistency**: Maintaining parity between host-side Go CLIs and client Android apps allows instant network debugging and canary verification without mobile redeployment friction.

## 8. File & Diff Summary

Key files modified, created, or deleted across commits `f6c566b..HEAD`:
- `scripts/check-dev.sh`: New developer environment doctor checker.
- `Makefile`: Added `setup-local-properties`, `doctor`, `setup-dev`, and multi-distro setup hints.
- `app/src/main/kotlin/com/ubunatic/smarthome/app/MainActivity.kt`: Multi-device FRITZ!Box selection, pinned-apps dialog fix.
- `app/src/main/res/layout/activity_main.xml`: Multi-device toggle button group and channels card restored.
- `internal/cli/fritzbox.go` & `internal/fritzbox/tr064.go`: Multi-device `--device` / `--mac` resolution and ticket extension.
- `internal/webos/config.go`: Named device configuration support.
- `website/dist/smarthome-0.1.0-phase1.apk`: Removed from git tracking.
- `version.yaml` & `version.go`: Initialized and tagged for `v0.1.1`.
