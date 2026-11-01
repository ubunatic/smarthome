**Once per session, before your first task, read all Harnez rules in one call: `harnez read .harnez/rules/Tools.md .harnez/rules/Issues.md .harnez/rules/Quota.md .harnez/rules/Subagents.md .harnez/rules/Output.md .harnez/rules/Local.md`. Skip this if you already read them in this session. This follows Index.md order; Local.md overrides the other rules.**

Adhere to the following conventions.


<!-- harnez:begin Project Summary -->
<!-- harnez:end Project Summary -->

## Development Scripts

Run from project root.

## Issue Tracking

- Commit documentation changes and `issues/*.md` changes immediately, don't batch them behind
  pending code work.

## Issue Tracker Discovery (harnez find)

When searching for existing issues or allocating next ticket numbers, always use
`harnez find` instead of `ls issues/`, `find`, or raw grep:
- `harnez find -d <repo> issues status:open` — list active open issues
- `harnez find -d <repo> issues "<query>"` — fuzzy search across titles and body text
- `harnez index -d <repo>` — update issues/README.md after filing or updating tickets

## Editing Discipline

- Prefer structured patch tools (`apply_patch`) or whole-block replacements over narrow string substitution edits.
- When making multi-line edits, ensure sufficient surrounding context lines to avoid ambiguous pattern matches.

## Background Tasks & Process Hygiene

- Subagent handoff must not block the main chat. When the user asks to hand work to a subagent,
  spawn/delegate the task and remain responsive as the host orchestrator; do not immediately wait
  on the child agent unless the user explicitly asks you to wait or the next user-visible
  integration step truly cannot proceed without the result.
- Do not spawn subagents with git worktree isolation unless the user explicitly requests it.
  Sequential/consecutive ticket work should run directly on the currently checked-out branch —
  worktrees have their own failure modes (e.g. branching from a stale base, or being unable to
  see a prior step's still-uncommitted changes) and add reconciliation overhead that isn't needed
  for normal one-after-another dev work.

## Canary-First Development & Go Companion Testing

- **Always verify device/protocol features with Go first**: When adding or modifying features that
  interact with external hardware, network appliances, or protocols (LG webOS TV, SSAP, FRITZ!Box,
  TR-064, SSDP discovery, Wake-on-LAN), implement and test the capability using the host-side Go
  companion CLI (`cmd/smarthome` or a standalone Go canary probe) first.
- **Fast feedback loop**: Probing device APIs and wire formats directly from Go avoids slow mobile
  build/install cycles and immediately surfaces permission errors (e.g. SSAP 401), invalid payloads,
  or firmware quirks before touching the Android mobile app.

<!-- harnez:begin Language Conventions -->
Adhere to the following conventions.

Docs in `./docs/` are managed by harnez. <!-- harnez:bundled -->

- Agentic Loop Practices @docs/AgenticLoop.md,
  5-phase loop (Advisory -> Dev -> Review -> Hygiene -> Retro), zero zombie guarantee
- Bash/Shell @docs/Bash.md,
  Read before multi-line shell: Make recipes, embedded scripts
  No ";", break before then/else/docs
  No "if [[]]", No "if []", Use "if test"
  smart indent!
  Use git -C/make -C, not cd
- Canary-first development @docs/Canary.md,
  probe external mechanisms before building features on them
- Git @docs/Git.md,
  conventional commits, work on the default branch, don't push unless asked
- Go/Golang @docs/Go.md,
  Modern Go; substantive features and tests in internal/<feature>, thin cmd/<app> for test caching; avoid deps, use runes and display width
- Release Pipeline @docs/GoRelease.md,
  harnez release, version.yaml spec, GoReleaser v2, non-interactive minisign (-W), Forgejo has_releases, language-agnostic (Go/Python/Zig/Rust/scripted)
- Issue Tracking Practices @docs/IssueTracking.md,
  P0-P3 priorities, metadata headers (Status, Priority, Severity, Category), tracker sync
- Make/Makefile @docs/Make.md,
  ⚙️ phony sentinel, self-doc help, build dependency pattern
- Man Pages for Go CLIs @docs/ManPages.md,
  cobra/doc GenManTree; <cmd> man / man --install; XDG ~/.local/share/man/man1
- Markdown @docs/Markdown.md,
  PascalCase for evergreens, kebab-case for ephemeral docs; ASCII art in chat, Mermaid only in docs/
- Search Practices @docs/Search.md,
  harnez find code/docs, finder configuration, partial results, and rg fallback
- Spec system @docs/Spec.md,
  YAML spec files as single source of truth; Go code must not duplicate spec values
- Test Tiers @docs/TestTiers.md,
  make lint / test-pkg / test-short / test / container-test; no sleeps, raceFactor budgets, PTY tests in the full tier
<!-- harnez:end Language Conventions -->
<!-- harnez:begin Repo Setup -->
## Repo Setup
- Solo/hobby repo — single default branch, no PR workflow.
- codeberg.org is primary; github.com (if present) is a synced mirror only.
<!-- harnez:end Repo Setup -->
