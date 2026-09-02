# 011 — Go client & CLI for FRITZ!Box bonus time (+45m) via TR-064

**Status**: Closed
**Priority**: P1 (High)
**Severity**: Minor
**Category**: Feature
**Related**: [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md), [009-phase-2-fritzbox-kindersicherung-bonus-time.md](009-phase-2-fritzbox-kindersicherung-bonus-time.md)

---

## 1. Problem & Motivation

Parental controls on the household FRITZ!Box restrict Example TV's internet access once its daily budget expires. We need a fast, headless Go client and CLI command to query Example TV's online time status and extend it by 45 minutes using the newly discovered TR-064 `X_AVM-DE_HostFilter` service.

## 2. Technical Specification

- **Service**: `urn:dslforum-org:service:X_AVM-DE_HostFilter:1`
- **Control URL**: `https://fritz.box:49443/upnp/control/x_hostfilter` (or `http://fritz.box:49000/...`)
- **Authentication**: HTTP Digest Auth (RFC 2617 / RFC 7616 MD5) over HTTPS or HTTP using credentials stored in `~/.config/smarthome/fritzbox.json`.
- **Actions to implement**:
  - `GetHostEntryByIP(ip string)`: Returns current usage, max allowed time, ticket seconds valid, and WAN access status (`granted`/`denied`).
  - `AddTicketTimeToHostEntryByIP(ip string)`: Adds 45 minutes of ticket time directly to target IP (`198.51.100.50`).
- **CLI Commands**:
  - `cmd/fritzbox`:
    - `fritzbox status [-ip <ip>]`: Queries and displays profile name, time used, remaining time, and WAN access state.
    - `fritzbox extend [-ip <ip>]`: Calls `AddTicketTimeToHostEntryByIP` and prints updated time budget.
  - Integration with `cmd/example-tv`:
    - `example-tv bonus`: Convenience alias to extend Example TV's TV profile by 45m.
- **Security Rule**: Do NOT pass plaintext passwords in command arguments; read securely from `~/.config/smarthome/fritzbox.json`.

## 3. Implementation & Verification Plan

- [x] Implement TR-064 SOAP client in `internal/fritzbox/tr064.go` with HTTP Digest Auth.
- [x] Add unit tests with mock SOAP server in `internal/fritzbox/tr064_test.go`.
- [x] Build `cmd/fritzbox` CLI with `status` and `extend` subcommands.
- [x] Add `example-tv bonus` command in `cmd/example-tv/main.go`.
- [x] Add `fritzbox-status`, `fritzbox-extend`, and `example-tv-bonus` Makefile targets.
- [x] Live test against `fritz.box` and verify Example TV status and time extension.

### Verification (2026-09-03)

- Headless unit tests passed: `make test` executes both Gradle `:core:test` and Go test suite `go test -v ./...`.
  - `internal/fritzbox`: Tests verify challenge response (MD5 & PBKDF2), HTTP Digest authentication handshakes on 401 response, SOAP envelope construction, and XML parsing for `GetHostEntryByIP` and `AddTicketTimeToHostEntryByIP`.
- Live device testing against FRITZ!Box (`fritz.box`):
  - Ran `make fritzbox-status` (`go run ./cmd/fritzbox status`):
    ```
    Host Status for Example TV (198.51.100.50):
      Profile ID:         filtprof8470
      WAN Access:         granted
      Time Used:          120 min
      Time Max:           18000 min
      Ticket Valid:       68 min
      Tickets In Advance: 0
      Is Time Shared:     false
    ```
  - Credentials successfully resolved from `~/.config/smarthome/fritzbox.json` without plaintext command line arguments.
