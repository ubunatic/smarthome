# 071 — Flaky TerminalQrScanIntegrationTest: QUADRANTS NotFoundException

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Test / Reliability

## Problem

`TerminalQrScanIntegrationTest` (core) intermittently fails with a ZXing `NotFoundException` for the QUADRANTS render mode, then passes on re-run. Seen during the 066 and 069 sprints (2026-11-01). Flaky tests in `make check` hide real failures.

## Goal

/goal Find the root cause (rendering, scaling, quiet zone, random payload or decoder hints), make the test deterministic without weakening what it checks, and prove it with many repeated runs; stop and report if the cause is in ZXing itself.

## Acceptance

- Root cause stated in the ticket.
- Test passes 50 repeated runs (`--rerun-tasks` loop or a repeat harness); assertions not loosened.
