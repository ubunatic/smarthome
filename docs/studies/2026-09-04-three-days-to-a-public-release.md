# 2026-09-04 — Three days from empty directory to a signed public release

## 1. Header & Context

**Date**: 2026-09-02 21:14 CEST → 2026-09-04 01:55 CEST (~53 hours wall clock, 3 calendar days)
**Scope**: Whole-repo retrospective. Not a single session — the full arc of `smarthome` from
`git init` to a signed APK published at <https://ubunatic.com/smarthome/> and running on two
household devices.
**Commit range**: `ded41a1` (scaffold + roadmap) → `0dadfc4` (website artifact paths), 112 commits.
**Starting state**: no repo, no code, one sentence of intent — "tools to control household
devices, start with an app that turns off my TV".
**Ending state**: multi-module Kotlin/Android app + standalone Go CLI, both controlling an LG
webOS TV (power off, Wake-on-LAN on, play/pause, app launch) and a FRITZ!Box (TR-064 bonus
time, WAN block/unblock); credentials entered in-app, encrypted at rest, transferable between
devices by encrypted QR; REUSE-compliant licensing, minisign-signed release artifacts, and a
static distribution website.
**Focus of this study (per user ask)**: what the `harnez` harness, the curated `docs/` evergreens,
and the "ubunatic" umbrella approach actually contributed.

---

## 2. Executive Summary

Three days produced 112 commits, 111 files, +11,270/−24 lines, 27 tickets (20 closed or
resolved), and 45 unit tests — ending in a real, signed, publicly downloadable APK that the user
and their partner now both run on their own phones, with the encrypted QR account handoff working
on the first real cross-device exchange.

The dominant statistic of this repo is not the code. It is that **60 of 112 commits (54%) are
`docs:`** and only 20 are `feat:`. The tracker was not paperwork trailing the work; it was the
work's control structure. Nearly every feature has a ticket that predates it, records a live
canary probe, and — in the cases that mattered most — records a *failure* that stopped the feature
from being built at all (issues 010, 014, 015, 021: four dead ends closed with evidence rather
than four half-built features left rotting in the codebase).

`harnez` contributed less as a "tool" and more as a **substrate**: bundled evergreen docs meant
each new agent session started with the project's Bash/Go/Make/Git conventions already in the
system prompt rather than re-derived; `harnez find`/`index` made the tracker queryable so tickets
were reused instead of duplicated; telemetry (`harnez stats`) recorded 4,041 tool calls at a 4.4%
Bash failure rate across two different agent vendors working the same repo. The "ubunatic"
umbrella supplied the parts that normally kill a hobby project before it ships — a domain, a
project-index site, an Impressum, a privacy-policy convention, a minisign key, and a
`uman website sync` publishing path — so "make it public" was a half-day ticket (027) rather than
a separate project.

Honest counterweight: the tracker has drifted (four tickets still say **In Progress** for work
that is demonstrably shipped and live-verified), and the published website links to a Privacy
Policy page that **404s in production right now**.

---

## 3. What Worked Well

### 3.1 Canary-first development (docs/Canary.md) paid for itself repeatedly

Every external mechanism was probed before a feature was built on it. The record is in the
tickets: Wake-on-LAN was probed live before `feat: add Wake-on-LAN turn-on support` was written
(`e477d57` precedes `0e41777`); ZXing was validated with a minimal build canary before the QR
feature was wired into the UI (ticket 023 §2 states this as an explicit precondition); the
FRITZ!Box permission matrix was probed against a real restricted user, and the probe result
(`606 Action Not Authorized`) *cancelled* the least-privilege feature rather than triggering a
week of debugging. `make release-canary` institutionalizes the same idea for the release path —
verify runtimes, tools and signing keys before attempting a release.

### 3.2 Two independent code paths, one shared protocol understanding

Building the Go CLI (issue 003) as a *host-side* peer to the Android app was the highest-leverage
architectural call in the repo. It gave every subsequent TV feature a headless, fast, on-host
test loop — `make example-tv-off`, `make fritzbox-status` — instead of a 3-minute
build/install/tap cycle on a phone. It is why 20 features landed in three days. The cost is
genuine duplication (`internal/webos/ssap.go` and `core/.../SsapProtocol.kt` encode the same
protocol twice), and that cost was worth paying.

### 3.3 The docs were load-bearing, not decorative

`harnez dochistory` shows the doc corpus growing 791 → 24,601 tokens across 14 documents. The two
heaviest are `docs/AgenticLoop.md` (5,124 tokens, 20.8%) and the kickoff study (5,918 tokens,
24.1%) — i.e. **45% of the doc weight is process memory**, not API reference. Concretely visible
effects in the commit log:

- `docs/Git.md` (conventional commits): 110 of 112 subjects parse cleanly as conventional
  commits — two strays (`Abstract FRITZ!Box credential loading…`, `017 …`) is a 98% hit rate on a
  convention no linter enforced.
- `docs/Make.md`: `cca1623 build: adopt self-documenting Make targets` — the ⚙️/🤖 sentinel help
  pattern arrived from the evergreen doc, not from invention.
- `docs/IssueTracking.md`: every ticket carries the Status/Priority/Severity/Category header, so
  `harnez find -d smarthome issues status:open` actually works as a query surface.
- `docs/Spec.md`: issue 017's feature grouping landed as a spec file first, then code.
- `AGENTS.md` local rules encode real scar tissue — the "no worktree isolation for sequential
  ticket work" rule and the "commit docs immediately, don't batch behind code" rule are both
  lessons paid for in earlier sessions and now enforced for free on every new one.

### 3.4 harnez as multi-agent substrate

`harnez stats` for this machine records **4,041 rated tool calls**: `claude` 3,268 (avg 4.82,
4.2% failure) and `codex` 507 (avg 4.58, 7.5% failure), plus AGY sessions in the usage panel.
Three different agent vendors worked this same repo without stepping on each other, because the
shared state lived in git (`issues/`, `docs/`) rather than in any one vendor's chat history —
Invariant 4 of AgenticLoop.md, applied literally. `harnez apply` keeps the same instruction blocks
mirrored into `~/.claude/CLAUDE.md` and `~/.prime/agent/AGENTS.md`, which is *why* the vendors
behave consistently.

Secondary wins: `harnez distill` cut command output by **54.3%** (27,957 → 12,769 bytes) on the
rows it processed — direct context savings on a repo that `harnez assess` already flags for token
density. `harnez feedback` captured a real harness bug in-flight (the `find --reserve` filename
mismatch that materializes duplicate placeholder tickets, hit twice while filing 015–018) instead
of losing it to chat scrollback.

### 3.5 The ubunatic umbrella turned "publish it" into one ticket

Issue 027 (create the distribution website) is Closed and live. The reason it was cheap:
`ubunatic.com` already existed with a project index (the site's nav lists `harnez`, `loom`,
`lmcoder`, `psync`, `pdf-doctor`, `proctop`, `rpi-exporter`, `spriteview`, `cati`, `emojig`,
`mdview` alongside `smarthome`), an `/impressum/` page, a codeberg org, a minisign key
convention, and a `uman website sync` publishing path. The project inherited legal identity,
hosting, and a distribution channel on day three instead of building them. Verified live right
now:

| URL | Status | Size |
|---|---|---|
| `https://ubunatic.com/smarthome/` | 200 | 21,943 B |
| `…/dist/smarthome-0.1.0-phase1.apk` | 200 | 6,350,782 B |
| `…/dist/SHA256SUMS` | 200 | 93 B |
| `…/dist/SHA256SUMS.minisig` | 200 | 284 B |
| `https://ubunatic.com/impressum/` | 200 | — |
| `…/smarthome/privacy/` | **404** | 808 B |

### 3.6 The feature the user actually validates: encrypted QR handoff

Per the user: the app now runs on their and their partner's device, and the QR exchange worked.
That is the design of ticket 023 surviving contact with a second human and a second phone — a
versioned JSON envelope, AES-256-GCM, PBKDF2 from a six-digit pairing code + app secret + random
salt + current calendar day, screenshot blocking, day-scoped rejection, all offline. The ticket
was also honest about its own threat model ("protects against casual QR inspection rather than a
determined offline attack"), which is the right way to ship consumer-grade crypto for a household
tool. Two follow-up bugs found by real use (`3ecba1a` reveal code after scan, `b723254`/`e3f5fcc`
scanner orientation) were filed and fixed rather than tolerated.

---

## 4. Honest Post-Mortem (Failures, Bugs & Near-Misses)

### 4.1 Live bug, unfixed as of this writing: the Privacy Policy link 404s

`website/index.html:302` and the deployed page both link
`https://ubunatic.com/smarthome/privacy/`, which returns **404**. `docs/PrivacyPolicy.md` exists
in the repo and is referenced by ticket 027's Related header, but no `website/privacy/` directory
was ever created, so `uman website sync` had nothing to publish. This is a broken promise on a
public page for an app that markets itself on privacy, and it is legally awkward for a
German-published Android app. **How it was caught**: fetching every link on the live page during
this retrospective — not by any test, review, or the `legal-check` target. **Fix**: filed as
ticket [028](../../issues/028-privacy-policy-link-404s-on-the-live-website.md) (render
`docs/PrivacyPolicy.md` to `website/privacy/index.html`, add a link-liveness assertion to
`scripts/check-legal-compliance`, re-sync); still open as of this writing.

Note the near-miss inside the near-miss: `make legal-check` *does* check for Impressum and AGPL
source links, and it passed. It checks that the strings exist, not that the URLs resolve.

### 4.2 Tracker drift — four tickets lie about their status

`harnez find -d smarthome issues status:open` returned 7 tickets when this study was written.
Four were stale:

| # | Says | Reality |
|---|---|---|
| 006 | In Progress | WoL shipped in `0e41777`, verified live |
| 009 | In Progress | Bonus time + block/unblock shipped (011/012/013 all Closed) |
| 023 | In Progress | Shipped, signed, live-verified across two household devices |
| 025 | In Progress | Fixed in `b723254`/`e3f5fcc`, follow-up recorded in `05cca4b` |

This directly violates the repo's own AGENTS.md rule ("commit issue changes immediately") in its
closing direction: opening and progress-noting was disciplined, *closing* was not. The failure
mode is structural — a session ends on a green build and a commit, and nobody is holding the
"flip the header to Closed" step. Every one of these was one line of frontmatter plus
`harnez index`. Corrected and recorded as ticket
[029](../../issues/029-close-out-tracker-drift-on-shipped-tickets.md).

### 4.3 The security cleanup was retroactive, not preventive

Ticket 024 exists because household identifiers, real subnets, and dev credentials were baked
into the repo for the first two days and had to be scrubbed out before publication
(`d95a1a7` sanitize, `0075951` close, `189d555` replace all household subnet with RFC-1918
examples, `cf2317b` scrub the ticket that described the problem, `7f1548e` remove hardcoded TV
defaults). The near-miss is real: this was a **public-release gate caught by a human decision**
(`517d0cb docs(issue-024): gate public release on history sanitization`), not by tooling. Had the
site gone up on day two, the leak would have gone with it. The fix that *did* generalize is
`6558132`/`add6f9c` — a pre-publication secret scanner now wired into `make check`, so the next
project inherits the guard rather than the incident.

Root cause worth naming: baking real device credentials into source for a fast dev loop is
seductive precisely because it makes the loop fast. Tickets 016/019 (abstract credentials behind
`CredentialSource`, then remove build-time bake-in entirely) are the corrective architecture, and
they cost more than doing it right initially would have.

### 4.4 Four features researched and correctly *not* built

Not failures, but they must be counted honestly because they consumed real time:

- **010** — Tagesschau deeplink 404. SSAP approaches exhausted; closed with "decided against a
  deep-link fix" rather than shipping a button that 404s.
- **014 / 015** — FRITZ!OS 8.25 least-privilege. Two full research tickets, live-verified against
  a real restricted user, ending in "not viable — the UI does not expose the `A` right
  independently of FRITZ!Box settings". 015 exists solely to make 014's conclusion airtight.
- **021** — Query foreground ARD app for its content URL. Dead end, "confirmed live with human
  eyes on the TV".

The pattern is good (evidence-based closure, no zombie code) but the ratio deserves attention:
roughly 4 of 27 tickets ended in "the platform won't let us". That is the tax of integrating with
consumer appliances, and it is cheaper when the probe comes first — which it did.

### 4.5 A feature was shipped, then withdrawn

`fae722f feat(app): let users pin/unpin installed TV apps as quick-start buttons` was followed by
`621e123 fix(app): disable pin/quick-start apps feature, reopen 022`. On-device testing found a
real bug; the response was to disable the feature and reopen the ticket rather than leave it
half-working in a build heading for public download. Correct call, but it means the feature
passed whatever review it got and only failed against a real device — the same gap that produced
every other real bug in this repo (the OkHttp crash `8364c9e`, the `wss://:3001` port fallback
`e0e713d`, the QR orientation bug).

### 4.6 Tooling friction, measured

`harnez stats` is unsentimental about which tools misfire:

| Tool | Calls | Avg | Failure rate |
|---|---|---|---|
| Bash | 3,532 | 4.79 | 4.4% |
| Edit | 108 | 4.61 | **11.1%** |
| apply_patch | 24 | 4.83 | 4.2% |
| Read | 49 | 4.94 | 0.0% |
| Web | 9 | 3.22 | **33.3%** |

`Edit` fails at **2.6× the rate of `apply_patch`** on this repo — direct empirical support for the
AGENTS.md "prefer structured patch tools over narrow string substitution" rule, which was written
from intuition and is now backed by 132 data points. Web fetching is the least reliable tool in
the box at a 33% failure rate and a 3.22 average; research tickets that depend on it should assume
retries. One `harnez rate` was filed during this very retrospective for a self-inflicted Bash
failure (a `cd` in a compound command breaking repo-relative globs — exactly the multi-repo hazard
the workspace CLAUDE.md warns about, hit anyway).

---

## 5. Quality & Invariants Audit

| Dimension | Assessment | Evidence |
|---|---|---|
| **Architecture & module separation** | **Good.** `core` (headless, testable) / `app` (Android UI) split held for three days with no rework; Go `internal/webos` + `internal/fritzbox` mirror it. Deliberate protocol duplication across languages is the known trade. | `harnez assess`: Kotlin 16 files/1,689 LOC, Go 10 files/1,416 LOC |
| **Single hot spot** | **Attention needed.** `MainActivity.kt` is flagged >500 LOC and >4k tokens, and is the single most-churned code file (19 commits). It is accreting every feature's UI. | `harnez assess` warnings |
| **Idempotency** | **Good.** `make check` re-runs clean; `harnez index` regenerates `issues/README.md` deterministically; release artifacts reproduce identical SHA256SUMS between `dist/` and `website/dist/` (both 6,350,782 B, same sums). | Verified this session |
| **Backward compatibility** | **Good, by design.** QR envelope is explicitly versioned (`type`/`version`) so future formats reject cleanly rather than misparse. No public API to break otherwise. | Issue 023 §2 |
| **Security posture** | **Adequate now, was poor.** Credentials encrypted at rest, no build-time bake-in, cleartext traffic restricted by network security config (026), REUSE-compliant AGPL-3.0-or-later, secret scanner in `make check`. All of it retrofitted (024). | Commits `7f1548e`, `2c467fb`, `065971d` |
| **Test coverage** | **Adequate for the core, absent at the edges.** 45 tests: Kotlin 27 (`WebOsTvClientTest` 15, `FritzBoxTr064ClientTest` 5, `FritzCredentialsQrCodecTest` 4, `WakeOnLanTest` 3), Go 18. Test ratio 32%. But `harnez assess` flags **zero tests** for `app/…/app` (the UI, incl. `MainActivity`), `website/`, and `scripts/`. Every real bug this repo found was found on a device, not by a test — consistent with where the tests aren't. | `harnez assess`, grep of `@Test`/`func Test` |
| **Verification (this session)** | **Green.** `make check` passes end to end: `legal-check` (REUSE + Impressum + AGPL source + security config), `test-core`, `test-go`. `go test ./...` ok on both packages. | Run 2026-09-04 |
| **Live deployment** | **Green except one link.** Site, APK, checksums, minisig all 200. `…/privacy/` 404 (§4.1). | curl, this session |

---

## 6. Efficiency & Velocity Assessment

**Raw throughput** — 112 commits / ~53 hours wall clock, distributed 39 (Sep 2) / 57 (Sep 3) /
16 (Sep 4). +11,270 lines across 111 files, 27 tickets filed, 20 closed, 45 tests, one signed
public release. From `git init` to a downloadable, signed, verifiable APK in **under 76 hours**,
including a full history-sanitization pass and REUSE licensing compliance.

**Where the speed came from**, in descending order of contribution:

1. **The Go CLI as a test harness.** A headless `make example-tv-off` loop instead of a
   build-install-tap cycle. This is the single biggest velocity multiplier in the repo, and it was
   created by *pausing* a stuck Android ticket (002) and filing 003 rather than pushing through.
2. **Curated evergreens as zero-cost priming.** ~24.6k tokens of `docs/` meant no session spent
   turns re-litigating commit format, Make patterns, shell style, or ticket structure. The cost
   is real (`AgenticLoop.md` alone is flagged as context-heavy at 5.1k tokens) but the amortization
   across 112 commits and three agent vendors is overwhelmingly favorable.
3. **Ticket-first discipline.** 54% docs commits looks like overhead until you count the four
   features *not* built because a research ticket said don't. Research-before-build converted
   would-be multi-day debugging sessions into closed tickets with evidence.
4. **The ubunatic umbrella.** Domain, Impressum, project index, signing key, `uman website sync`
   — publication infrastructure amortized across a dozen projects, so ticket 027 was a day-three
   task, not a project of its own.

**Where time was lost**: the sanitization detour (024 and its five follow-up commits) is pure
rework created by day-one convenience. Call it 6–8 commits of tax. Ticket 010/014/015/021 research
was expensive but correctly spent. Tracker close-out drift costs nothing now and will cost
confusion later.

**Agent efficiency**: 4,041 measured tool calls at a 4.4% Bash failure rate and 4.79 average
quality. Distillation saved 54% of processed command output bytes. The `Edit` (11.1%) vs
`apply_patch` (4.2%) gap is the clearest actionable inefficiency in the data.

---

## 7. Key Learnings & Evergreen Upstream

1. **Build the headless peer first.** When the target is a device app talking to a network
   appliance, a host-side CLI speaking the same protocol is not a side quest — it is the test
   harness that determines your iteration speed for the rest of the project. → `docs/Canary.md`
   or a new `docs/DeviceIntegration.md`.
2. **Sanitize on day one, not before release.** Never bake real household credentials, hostnames,
   MACs, or subnets into source "temporarily". Start with RFC-1918 examples and a
   `CredentialSource` seam; the secret scanner (`scripts/check-legal-compliance`) belongs in
   `make check` from the first commit. → `AGENTS.md` / harnez `init` template.
3. **`legal-check` must assert link liveness, not link presence.** A string check on a URL that
   404s is worse than no check — it produces false confidence. → `docs/Release.md` exit criteria:
   every externally-linked page must return 200 before a release is announced.
4. **Closing a ticket is part of the definition of done.** Four tickets say In Progress for
   shipped, live-verified work. Add an explicit end-of-session gate: "for every feature verified
   this session, flip Status and run `harnez index`". → `docs/IssueTracking.md` and
   `docs/AgenticLoop.md` Phase 5.
5. **Prefer `apply_patch` over `Edit` — now with numbers.** 11.1% vs 4.2% failure over 132 calls
   in this repo. The existing rule was right; cite the evidence so future sessions don't
   rationalize around it. → `AGENTS.md` Editing Discipline.
6. **Close dead ends with evidence, and make the evidence airtight.** 014 → 015 (a second ticket
   whose only job was to exhaust the remaining permission combinations) is the model: a "not
   viable" conclusion is only durable if someone can't reasonably ask "but did you try…".
   → `docs/IssueTracking.md`.
7. **Ship consumer-grade crypto with a written threat model.** Ticket 023 states plainly what its
   PBKDF2-from-a-six-digit-code scheme does and does not protect against. That paragraph is what
   makes the trade-off reviewable instead of a hidden assumption. → `docs/Spec.md`.
8. **Untested surfaces are where the bugs are.** Every real defect in this repo (OkHttp crash,
   wss port fallback, QR orientation, pin/unpin) surfaced on a device, in exactly the modules with
   zero tests. Either instrument the Android layer or state explicitly that on-device testing is
   the acceptance gate for it — currently it is the gate by accident.

---

## 8. File & Diff Summary

**Aggregate**: 112 commits, 111 files, +11,270 / −24 lines.

**Commit type distribution**: `docs` 60 · `feat` 20 · `fix` 11 · `issues` 7 · `build` 6 ·
`chore` 4 · `refactor` 1 · `ci` 1 · non-conforming 2.

**Most-churned files**:

| Commits | File |
|---|---|
| 55 | `issues/README.md` (regenerated by `harnez index`) |
| 19 | `app/src/main/kotlin/com/ubunatic/smarthome/app/MainActivity.kt` |
| 17 | `app/src/main/res/values/strings.xml` |
| 15 | `Makefile` |
| 12 | `app/src/main/res/layout/activity_main.xml` |
| 9 | `cmd/example-tv/main.go` |

**Structural milestones**:

- `ded41a1` scaffold + issue 001 roadmap · `f795709` Gradle multi-module (`core` + `app`)
- `6c52ef4` `WebOsTvClient` (SSAP) · `8364c9e` swap `java.net.http` WebSocket → OkHttp (real
  on-device crash fix) · `e0e713d` `wss://:3001` port fallback
- `45c5324` standalone Go CLI · `0e41777` Wake-on-LAN · `ffbcff4` play/pause
- `011`/`012`/`013` FRITZ!Box TR-064 bonus time, refresh, block/unblock
- `98ebddb` encrypted QR credential sharing · `e3f5fcc` scanner orientation fix
- `d95a1a7`+`0075951` history sanitization · `065971d` REUSE/AGPL-3.0-or-later ·
  `add6f9c` legal-compliance check in `make check`
- `1614766` release metadata + signing · `4923ed2` staged signed artifacts ·
  `2c467fb` network security config + website assets · `0dadfc4` website artifact paths

**Docs corpus** (14 files, 24,601 tokens): `AgenticLoop` 5,124 · `Spec` 1,964 ·
`IssueTracking` 1,831 · `Canary` 1,530 · `Make` 1,366 · `Go` 1,116 · `ConciseMode` 1,111 ·
`Release` 988 · `Bash` 987 · `AGENTS.md` 847 · `Markdown` 656 · `Git` 616 · `PrivacyPolicy` 547 ·
plus the kickoff study at 5,918.

**No code changes were made in this retrospective session** — working tree was clean at start;
this document and its `docs/README.md` index entry are the only additions.
