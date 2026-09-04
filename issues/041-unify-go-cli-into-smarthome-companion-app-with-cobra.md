# 041 — Unify Go CLI into smarthome companion app with Cobra

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Moderate
**Category**: Feature
**Related**: [040-cleanup-go-qr-flags-and-remove-redundant-aliases.md](040-cleanup-go-qr-flags-and-remove-redundant-aliases.md), [033-share-tv-ip-and-mac-via-qr-code-across-go-cli-and-app.md](033-share-tv-ip-and-mac-via-qr-code-across-go-cli-and-app.md)

---

## 1. Problem & Motivation

Currently, the Go tools are split across multiple standalone binaries (`cmd/fritzbox`, `cmd/example-tv`, `cmd/qr`) using standard `flag`. As the desktop companion tool grows (managing TV power/launch, FRITZ!Box parental control tickets/blocking, QR sharing/pairing, discovery, config management), it should be a single, cohesive `smarthome` CLI binary backed by `github.com/spf13/cobra` per `@docs/Go.md`.

## 2. Technical Specification / Findings

1. **Unified Command Tree (`smarthome`)**:
   - `smarthome tv` (or `smartexample-host`):
     - `smarthome tv off` / `on`
     - `smarthome tv play` / `pause`
     - `smarthome tv launch <app>` (e.g. `tagesschau`, `ard`)
     - `smarthome tv discover`
     - `smarthome tv config` (`get` / `set`)
     - `smarthome tv share` (renders QR code in terminal)
   - `smarthome fritzbox` (or `smarthome fritz` / `internet`):
     - `smarthome fritzbox status`
     - `smarthome fritzbox extend` (+45 min ticket)
     - `smarthome fritzbox block` / `unblock`
     - `smarthome fritzbox share` (pairing QR code)
   - `smarthome qr [text]`: standalone terminal QR printer
   - `smarthome version`
2. **Cobra Conventions (@docs/Go.md)**:
   - Root command `cmd/smarthome` (or main executable `smarthome`).
   - Use `RunE` with `SilenceUsage: true` for clean error propagation.
   - Global config path flag (`--config`).
   - Subcommand flag groups and autocompletion support.
3. **Compatibility**:
   - Retain thin wrappers or aliases if needed, but primary target is `cmd/smarthome` / `smarthome`.

## 3. Implementation & Verification Plan

- [x] Add `github.com/spf13/cobra` dependency in `go.mod`.
- [x] Implement `cmd/smarthome` with unified command hierarchy (`tv`, `fritzbox`, `qr`, `version`) under `internal/cli`.
- [x] Ensure all existing capabilities (FRITZ!Box control/share, TV control/discover/share, QR rendering) are wired and working.
- [x] Update `Makefile` to target `cmd/smarthome`.
- [x] Retain `cmd/example-tv`, `cmd/fritzbox`, `cmd/qr` as thin wrappers calling `internal/cli`.
- [x] Verify with unit tests in `internal/cli` and `make check`.

## 4. Verification Results

- Added `github.com/spf13/cobra v1.10.2` to `go.mod`.
- Implemented `internal/cli` command package (`root.go`, `tv.go`, `fritzbox.go`, `qr.go`, `version.go`) following `@docs/Go.md` conventions (`RunE`, `SilenceUsage: true`, global `--config`/`-c`, table-driven tests).
- Created `cmd/smarthome` entry point and migrated `cmd/example-tv`, `cmd/fritzbox`, `cmd/qr` to thin backward-compatible delegates.
- Updated `Makefile` recipes to invoke `go run ./cmd/smarthome ...`.
- `go test ./...` and `make check` passed 100% cleanly.
