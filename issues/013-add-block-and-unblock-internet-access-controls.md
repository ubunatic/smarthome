# 013 — Add block and unblock internet access controls via TR-064

**Status**: In Progress
**Priority**: P1 (High)
**Severity**: Minor
**Category**: Feature
**Related**: [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md), [009-phase-2-fritzbox-kindersicherung-bonus-time.md](009-phase-2-fritzbox-kindersicherung-bonus-time.md), [011-go-fritzbox-tr064-bonus-time-client.md](011-go-fritzbox-tr064-bonus-time-client.md)

---

## 1. Problem & Motivation

In FRITZ!OS, bonus online time grants (tickets) are cumulative and cannot be directly decremented once redeemed. However, parents frequently need an immediate, overriding way to cut off or restore internet access to the TV (e.g. at bedtime or when screen time needs to pause immediately), regardless of how many minutes remain on the ticket.

The official MyFRITZ!App provides a direct device toggle to block/unblock internet access. We want this same capability directly accessible in the smarthome Android app and Go CLI.

## 2. Technical Specification

- **TR-064 Service**: `urn:dslforum-org:service:X_AVM-DE_HostFilter:1` at `/upnp/control/x_hostfilter`
- **Actions**:
  1. `DisallowWANAccessByIP(NewIPv4Address, NewDisallow)`:
     - `NewDisallow = 1` (or `"1"` / `true`): Immediately blocks WAN internet access for target device (`198.51.100.50`).
     - `NewDisallow = 0` (or `"0"` / `false`): Unblocks WAN access, returning device to its configured profile schedule/tickets.
  2. `GetWANAccessByIP(NewIPv4Address)`:
     - Returns `NewDisallow` (`0` or `1`) and `NewWANAccess` (`"granted"`, `"denied"`).
- **Go Client & CLI**:
  - Add `DisallowWANAccessByIP(ctx, ip string, disallow bool)` and `GetWANAccessByIP(ctx, ip string)` to `internal/fritzbox/tr064.go`.
  - Add `fritzbox block [-ip <ip>]` and `fritzbox unblock [-ip <ip>]` to `cmd/fritzbox/main.go`.
  - Add `make fritzbox-block` and `make fritzbox-unblock` to `Makefile`.
- **Kotlin `core/`**:
  - Expose `disallowWANAccessByIP(ip: String, disallow: Boolean): CompletableFuture<Unit>` on `FritzBoxTr064Client`.
  - Add unit tests in `FritzBoxTr064ClientTest.kt`.
- **Android App (`app/`)**:
  - In `activity_main.xml` within `fritzCard`:
    - Add a button row with "BLOCK INTERNET" and "UNBLOCK INTERNET" (or dynamic toggle button reflecting current WAN state).
  - In `MainActivity.kt`:
    - Wire click handlers with status updates and button enabling/disabling.
    - Reflect WAN block state in `render()` / status display.

## 3. Implementation & Verification Plan

- [ ] Implement `DisallowWANAccessByIP` in Go `internal/fritzbox/tr064.go` with unit tests.
- [ ] Add CLI commands `block` and `unblock` in `cmd/fritzbox`.
- [ ] Implement `disallowWANAccessByIP` in Kotlin `core/` with unit tests.
- [ ] Add Block / Unblock controls in `activity_main.xml` and wire in `MainActivity.kt`.
- [ ] Build and verify tests (`make test`).
- [ ] Install updated APK on phone (`make install`).
- [ ] User verifies button on device.
