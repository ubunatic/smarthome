# 062 — Add generic FRITZ!Box TR-064 and Lua API explorer commands to companion CLI

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Tooling / Developer Experience
**Related**: [009-phase-2-fritzbox-kindersicherung-bonus-time.md](009-phase-2-fritzbox-kindersicherung-bonus-time.md), [061-add-second-device-to-fritz-box-parental-control-45m-bonus-ticket-management.md](061-add-second-device-to-fritz-box-parental-control-45m-bonus-ticket-management.md)

---

## 1. Problem & Motivation

Exploring FRITZ!Box device services, UPnP/TR-064 actions, and web interface endpoints currently requires writing one-off Python scripts, curl calls, or reverse-engineering payloads from scratch when investigative questions arise (such as enumerating hosts on `Hosts:1`, inspecting filter profiles, or discovering device IDs).

The Go companion CLI (`cmd/smarthome fritzbox`) has built-in authentication (Digest auth for TR-064 and credential loading from `~/.config/smarthome/fritzbox.json`), but only exposes high-level canned subcommands (`status`, `extend`, `block`, `unblock`, `wake`).

We need a first-class `api` subcommand on `smarthome fritzbox` to discover, probe, and invoke arbitrary TR-064 actions and query FRITZ!OS endpoints directly from Go.

## 2. Technical Specification

1. **`smarthome fritzbox api call`**:
   - Execute an arbitrary TR-064 SOAP call:
     `smarthome fritzbox api call --service <urn> --path <path> --action <action> [--arg key=value...] [--json]`
   - Formats SOAP response cleanly (or converts XML response to JSON).
2. **`smarthome fritzbox api services` / `actions`**:
   - Introspect or query device description (`/tr64desc.xml` or scpd XMLs) to list available TR-064 services and their actions/arguments.
3. **`smarthome fritzbox api web` (Optional / Lua helper)**:
   - Perform authenticated HTTP GET/POST to FRITZ!OS web endpoints (e.g. `data.lua`) using challenge-response session authentication.

## 3. Implementation & Verification Plan

- [ ] Add `api` subcommand to `internal/cli/fritzbox.go`.
- [ ] Implement generic SOAP execution in `internal/fritzbox/tr064.go`.
- [ ] Support introspecting services or querying actions via CLI flags.
- [ ] Add unit tests verifying CLI argument parsing and SOAP envelope generation.
- [ ] Verify against live FRITZ!Box with sample TR-064 calls (e.g. `GetHostNumberOfEntries` on `Hosts:1`).

---

**Goal**:
`/goal Implement a generic 'fritzbox api' command in the Go companion CLI to inspect and invoke TR-064 actions, verify with unit tests and live canary, and close issue 062.`
