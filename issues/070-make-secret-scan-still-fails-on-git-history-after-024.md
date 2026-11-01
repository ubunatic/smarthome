# 070 — make secret-scan still fails on git history after 024

**Status**: Open
**Priority**: P1 (High)
**Severity**: Major
**Category**: Security / Privacy
**Related**: 024 (closed: history sanitized), 064 (working tree sanitized)

## Problem

024 is closed as "history sanitized", but `make secret-scan` (`scripts/check-secret-scan.sh`, history step `git log --all -G`) still fails: on 2026-11-01 the wired-MAC pattern matched 13 commits, the Wi-Fi MAC 20 and the host pattern 22. Either the household identifiers were re-committed after 024 (e.g. via 061/064 work) or 024's rewrite missed them. The working tree is clean since 064.

## Goal

/goal Find out which commits carry the identifiers and since when, and propose the smallest safe fix (history rewrite with `git filter-repo`, or a scoped scanner baseline); stop for the owner's explicit decision before any history rewrite or force push, since it changes published commit hashes on codeberg and the GitHub mirror.

## Acceptance

- Report: commit ranges and whether they are already on origin.
- Owner decision recorded under `## Decision`.
- After the chosen fix, `make secret-scan` passes fully.
