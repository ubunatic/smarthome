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

## Findings (2026-11-02, read-only audit adv070)

- Working tree: one subnet literal in the 064 delivery note (written by the host) made step 3 fail first; fixed in dbb90c1. Working-tree steps now pass.
- History: 31 distinct commits match (MAC 13, host 23, one commit message: ea29f9f). 27 add values, 4 only remove them (accddba, 41128c6, 2bd7f46, ea29f9f).
- 024's rewrite was complete: nothing before its close (0075951, 2026-09-04) matches. The values were re-introduced afterwards (030-033, 051-057, 061, 064, 065 work), from a1f379d onward.
- All 31 are on origin/main and in tags v0.1.1 and v0.1.2; Forgejo PR ref refs/pull/1/head also holds them.
- Exposure is privacy only (device MACs, private LAN subnet, home hostname), no credentials.
- Options: (a) filter-repo rewrite + force push (owner must lift branch protection; ~158 hashes and both tags change; PR ref, mirror and clones keep old objects); (b) scanner allowlist of the 31 known historical commits so new leaks still fail.
- Advisor recommendation: (b). Awaiting owner decision.

## Decision

- 2026-11-02 owner chose (a): rewrite history with `git filter-repo --replace-text` and force push.
- Execution plan: the rewrite is prepared and verified in a separate fresh mirror clone (never in the working checkout); `make secret-scan` must pass fully there. Values are replaced with the same placeholders as 064 (`02:00:00:00:00:xx`, `192.0.2.x`, a neutral hostname); commit messages included. Tags v0.1.1/v0.1.2 are rewritten too.
- Force push happens only after the owner lifts branch protection on `main` and gives a separate go for the push. Afterwards: re-sync the working clone, the other machine and the GitHub mirror; ask Forgejo/Codeberg support or delete PR refs if old objects must go.
