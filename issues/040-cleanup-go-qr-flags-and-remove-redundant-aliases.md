# 040 — Cleanup Go QR flags and remove redundant aliases

**Status**: Open
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Refactoring
**Related**: [032-print-qr-codes-in-terminal-using-unicode-quadrants.md](032-print-qr-codes-in-terminal-using-unicode-quadrants.md), [035-compact-qr-payload-and-sextant-rendering.md](035-compact-qr-payload-and-sextant-rendering.md)

---

## 1. Problem & Motivation

The Go CLI tools (`cmd/qr` and `cmd/fritzbox share`) have accumulated redundant flag aliases (`-side-by-side` vs `-both`, `-quadrants` vs `-quad`, `-sextants` vs `-sextant`, `-blocks` vs `-full`, `-i` vs `-invert`, etc.). This causes clutter in `--help` usage output and unnecessary noise in argument parsing.

## 2. Technical Specification / Findings

1. Consolidate to clean, canonical flag names:
   - `-format` (`half` (default), `sextant`, `quad`, `block`) or keep simple single-choice flags:
     - `-format <mode>` (or `-sextant`, `-quad`, `-half`, `-full`)
     - `-invert` / `-i`
     - `-both`
     - `-quiet-zone` / `-q`
     - `-level` / `-l`
   - Remove duplicate long/plural aliases that clutter `--help` (`-side-by-side`, `-quadrants`, `-sextants`, `-blocks`).
2. Clean up both `cmd/qr/main.go` and `cmd/fritzbox/main.go` (and update documentation/tests accordingly).

## 3. Implementation & Verification Plan

- [ ] Clean up flag definitions in `cmd/qr/main.go` and `cmd/fritzbox/main.go`.
- [ ] Ensure `--help` output is concise and clean.
- [ ] Run `make check` and all unit tests to ensure no broken CLI calls.
