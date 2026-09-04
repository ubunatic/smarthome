# 040 — Cleanup Go QR flags and remove redundant aliases

**Status**: Closed
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Refactoring
**Related**: [032-print-qr-codes-in-terminal-using-unicode-quadrants.md](032-print-qr-codes-in-terminal-using-unicode-quadrants.md), [035-compact-qr-payload-and-sextant-rendering.md](035-compact-qr-payload-and-sextant-rendering.md)

---

## 1. Problem & Motivation

The Go CLI tools (`cmd/qr`, `cmd/fritzbox share`, and `cmd/example-tv share`) accumulated redundant flag aliases (`-side-by-side` vs `-both`, `-quadrants` vs `-quad`, `-sextants` vs `-sextant`, `-blocks` vs `-full`, etc.). This caused clutter in `--help` usage output and unnecessary noise in argument parsing.

## 2. Technical Specification / Findings

1. Consolidate to clean, canonical flag names:
   - `-format <half|sextant|quad|full>` and canonical shortcut flags:
     - `-half` (default)
     - `-sextant`
     - `-quad`
     - `-full`
   - `-both` (side-by-side rendering)
   - `-invert` / `-i` (invert dark and light modules)
   - `-quiet-zone` / `-q` (in `cmd/qr`)
   - `-level` / `-l` (in `cmd/qr`)
   - Subcommand-specific flags (`-uri`, `-raw`, `-pin`, `-secret`, etc. in `cmd/fritzbox` / `cmd/example-tv`)
2. Cleaned up usage strings and subcommand help texts.
3. Added `termqr.ParseFormat` helper and tests in `internal/termqr`.

## 3. Implementation & Verification Plan

- [x] Clean up flag definitions in `cmd/qr/main.go`, `cmd/fritzbox/main.go`, and `cmd/example-tv/main.go`.
- [x] Ensure `--help` output is concise, clean, and well-structured across all CLI binaries.
- [x] Add unit tests for `ParseFormat` and format conversion in `internal/termqr/qr_test.go`.
- [x] Run `go test ./...` and `make check` (all tests passed).
