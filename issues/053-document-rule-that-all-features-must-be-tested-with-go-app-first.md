# 053 — Document rule that all features must be tested with Go app first

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Documentation
**Related**: [003-standalone-host-side-cli-to-turn-off-example-tv.md](003-standalone-host-side-cli-to-turn-off-example-tv.md), [041-unify-go-cli-into-smarthome-companion-app-with-cobra.md](041-unify-go-cli-into-smarthome-companion-app-with-cobra.md), [051-fix-tv-volume-control-permissions-and-verify-across-go-cli-and-mobile-app.md](051-fix-tv-volume-control-permissions-and-verify-across-go-cli-and-mobile-app.md)

---

## 1. Problem & Motivation

Developing device control and network appliance integrations directly on mobile involves a slow feedback loop (multi-minute Gradle build, install, manual on-device UI interaction, logcat parsing).
Recent experiences (e.g. discovering the webOS `CONTROL_AUDIO` permission requirement and testing volume up/down/mute) demonstrated that using a fast, standalone host-side Go application/CLI (`smarthome` companion CLI or lightweight Go canary probe) is essential for validating wire protocols and appliance behavior before or in parallel with mobile UI work.

We need to explicitly document this requirement in `AGENTS.md` and `docs/Canary.md` so all contributors and AI agents follow this workflow.

## 2. Specification & Guidelines

1. **Rule in `AGENTS.md`**:
   Add an explicit policy statement:
   - All network/hardware device features (LG webOS TV, FRITZ!Box, TR-064, SSDP, Wake-on-LAN) must first be verified using the Go companion CLI (`cmd/smarthome`) or a standalone Go canary probe before implementing the corresponding feature in the Android app.
2. **Guidelines in `docs/Canary.md` & `docs/Go.md`**:
   - Reiterate the host-side Go companion CLI as the standing canary harness for fast live device verification.

## 3. Implementation & Verification Plan

- [x] Add the Go canary-first verification requirement to `AGENTS.md`.
- [x] Ensure `docs/Canary.md` and related docs clearly highlight this workflow.
- [x] Commit documentation changes and update issue tracker index.
