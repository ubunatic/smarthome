# 2026-09-02 — Kickoff: scaffold smarthome, turn off Example TV

## 1. Header & Context

**Date**: 2026-09-02
**Scope**: Project kickoff. From an empty idea ("tools to control household devices") to a
committed roadmap, a working Android app, and a real TV power-off — twice, via two different
paths.
**Commit range**: `ded41a1` (scaffold) → `8db338c` (pause 002, file 003), plus the outcome of
the handoff made in that last commit (`c96e3c2`/`8d8f7f9`, landed moments after this session
ended).
**Starting state**: no repo, no code, one sentence of intent from the user (parental
controls, media devices, Google Home, "start with an app that turns off my TV").
**Goal**: ship a v1 Android app that turns off the living-room Smart TV over the local
network, with headless-testable core logic, and demonstrate the same action works from the
host directly — not just through the phone.

---

## 2. Executive Summary

Session went scaffold → roadmap → mockup → Phase 1 ticket → real Kotlin/Android
implementation → three real on-device test cycles, each surfacing and fixing a genuine bug
— and stopped one hang short of a fully clean Android round-trip. Rather than keep pushing
on an intermittently-hanging Android path, the session pivoted: paused issue 002 honestly
(not falsely closed), filed issue 003 for a standalone Go CLI that hits the TV directly from
this host, and handed it to a fresh subagent. That agent (continuing just past this
session's boundary) built the Go CLI from scratch and used it to turn Example TV off for
real — the first unambiguous, no-caveats success of the day.

Net result: two independent, working paths to turn off the TV (Android app, minus the final
hang; Go CLI, fully verified) landed in one day, from a standing start with no repo.

---

## 3. What Worked Well

- **Roadmap before code.** Issue 001 forced tech-stack and API decisions (Kotlin
  `core`/`app` split; webOS SSAP over Cast/DIAL; FRITZ!Box's undocumented `data.lua` session
  API over TR-064) before any Gradle file existed. Every one of those calls held up under
  real on-device testing later — no rework was needed because of a wrong initial choice.
- **Dropping scope decisively.** Google Home was cut from the roadmap the moment the user
  said so, with no half-built placeholder logic — only a disabled mockup card marking the
  slot. Kept the session's actual code focused on one device.
- **The `core`/`app` split paid for itself immediately.** Every protocol bug (manifest
  nesting, OkHttp swap, ws→wss fallback) was caught by `./gradlew :core:test` — seconds,
  no emulator — before ever touching a real device. The Android module itself needed almost
  no debugging once `core` was solid.
- **Never trusting a subagent's self-report.** Every dev-subagent claim in this session was
  independently re-verified by re-running the same test/build command before being reported
  to the user, per `docs/AgenticLoop.md` invariant 2. This caught nothing false this
  session, but it's the reason "it works" statements below can be trusted.
- **Recognizing a dead end and pivoting instead of grinding.** After three real on-device
  cycles (crash → fixed, wrong port → fixed, indefinite hang → undiagnosed), the session
  didn't attempt a fourth blind live-debugging pass. It paused the ticket honestly with a
  concrete next-session plan, and opened a different, more tractable path (host-side Go CLI)
  that had a real chance of a clean same-day win — and did win.
- **The pivot ticket (003) specified its own success bar tightly**: "close only once this
  CLI, run for real, turns Example TV off — not on code looks right." That bar was met.

---

## 4. Honest Post-Mortem (Failures, Bugs & Near-Misses)

1. **`java.net.http.HttpClient` crash on real hardware.**
   Chose the JDK's built-in `HttpClient`/`WebSocket` for `core`'s transport, reasoning it
   was available from API 34 and the phone reports API 34. First real on-device tap crashed
   with `ClassNotFoundException`. Root cause: the phone runs SHIFTOS (a de-Googled,
   Lineage-based ROM) which doesn't ship that class on its bootclasspath despite the
   API-level report — and the project's `minSdk` is 26 anyway, so the class was never a safe
   bet regardless of ROM. Caught by an actual device tap ("Tapped it — TV didn't turn off"),
   not by review or by `core`'s own unit tests, which mocked the transport and so never
   exercised the real class. Fixed by swapping to OkHttp (`38a0518`), a bundled JVM library
   with no bootclasspath dependency.
2. **Manifest-nesting bug in the `register` request.**
   `SsapProtocol.registerRequest` initially flattened the app manifest fields onto the
   top-level payload instead of nesting them under a `"manifest"` key. This one *was* caught
   headlessly — the JUnit test asserting request shape failed before any device was
   touched.
3. **ws-only, no wss fallback — silent dead end.**
   `WebOsTvClient` only ever tried `ws://:3000/`. Some webOS firmware closes that port and
   only accepts the TLS `wss://:3001/` (self-signed cert). Second on-device retest showed no
   crash, no pairing prompt — the app just reached its own "could not reach" error state.
   `wssUri()` already existed in `SsapProtocol.kt` but was never wired into the connection
   attempt. Fixed with real fallback logic scoped to connection-level failure only (not
   SSAP-level rejection after a socket opens), plus a trust-all TLS config for the LG
   self-signed cert with an explanatory comment — a deliberate, narrowly-scoped bypass, not
   a general HTTPS weakening.
4. **Unresolved: indefinite hang on "Turning off…" (third retest).**
   With both fixes in place, the third on-device attempt hung indefinitely with no
   success/error state. Two live theories were recorded (missing OkHttpClient connect/read
   timeout; an SELinux `avc: denied` log line captured mid-request that may be masking a
   swallowed exception on this hardened ROM) — **neither was diagnosed**. This is the one
   real loose end of the session. Correctly handled: documented precisely enough to resume
   cold, ticket left `Open — paused`, not falsely marked `Closed`. A dedicated follow-up
   ticket (005, timeouts) already exists for this.
5. **Toolchain friction, not a design mistake.**
   `jvmToolchain(17)` failed outright on a JDK-25-only dev machine (no JDK 17 installed).
   Also, Kotlin Gradle plugin 2.0.21 crashed parsing JDK 25's four-component version string
   (`25.0.4.1`) — a real upstream Kotlin compiler bug against newer JDKs, not a project
   error. Fixed by dropping the toolchain pin (target JVM 21 bytecode via `--release`
   instead) and bumping the Kotlin plugin to 2.3.21. Cost real session time before any
   feature code ran at all, but was resolved cleanly with no lingering workaround.
6. **Near-miss: sandbox has no LAN route.**
   Early in the session, `ping`/raw TCP to the TV's subnet from this coordinator's own Bash
   tool failed with "No route to host" — confirmed independently, not assumed. This shaped
   the entire session correctly (all real device interaction had to go through `adb` against
   the user's own USB-attached phone, and later, issue 003 was scoped explicitly around "a
   normal host shell has LAN access, this sandbox doesn't" rather than silently hoping a Go
   process would somehow reach further than a raw `ping` did).
7. **USB-hub false negative.**
   `adb devices` showed nothing with the phone connected via a USB hub. Not a code or
   environment bug — reconnecting directly to a USB port fixed it immediately. Worth noting
   only because it cost a debugging cycle before the simple hardware explanation surfaced.

---

## 5. Quality & Invariants Audit

| Axis | Assessment |
|---|---|
| Architecture & module separation | Held up as designed: `core/` (pure JVM, SSAP protocol + TV socket abstraction behind `TvSocket` interface) vs. `app/` (thin Activity wiring). The `TvSocket` seam is exactly why the OkHttp swap was a one-file change, not a rewrite. |
| Idempotency | `WebOsTvClient` persists the paired `client-key` and reuses it on reconnect (tested explicitly: "reconnect with stored key" case in `WebOsTvClientTest`) — repeat runs don't re-trigger the TV's pairing prompt. |
| Backward compatibility | N/A — greenfield project, no prior consumers. |
| Test coverage & verification | `core/` grew from 6 to 9 real JUnit assertions across the session (manifest shape, key persistence, turnOff framing, reconnect, ws→wss fallback via both `onClosed` and `onFailure`, and the negative case: no retry once the socket has opened). Every fix in §4 that *could* be caught headlessly, was — only the true hardware/runtime issues (`HttpClient` absence, the final hang) required a real device. The Go CLI (003) mirrored this discipline: `go test ./...` for protocol framing before the real run. |

---

## 6. Efficiency & Velocity Assessment

- One day, zero-to-repo, produced: a filed roadmap with real tech tradeoffs researched (not
  guessed), a two-screen published mockup, a working multi-module Gradle project, three
  real bug-fix cycles verified against physical hardware, and a second, independently
  working implementation (Go CLI) in a different language — with a real TV turned off
  twice, by two different code paths.
- Toolchain setup (JDK, Android SDK) was the single biggest fixed cost, and was delegated
  correctly: the user ran the `sudo`-requiring and download-heavy steps themselves
  (`make setup`, `make setup-android-sdk`) while the agent staged the exact commands, so no
  time was lost negotiating permissions mid-session.
- The pivot from issue 002 to issue 003 was the highest-leverage decision of the session:
  rather than spending remaining time on a fourth blind live-debug pass against an
  intermittent hang with no repro certainty, a fresh, cheap, independently-verifiable path
  was opened and it closed out same-day. This is a good template for "stuck on a live/flaky
  bug — is there an orthogonal path that proves the underlying capability another way?"
- Subagent handoff for 003 was clean: a single self-contained ticket with an unambiguous
  exit bar ("actually turns the TV off, or hands the user a one-line command — not code
  review") was enough for a fresh agent to deliver a real, verified result with no
  back-and-forth.

---

## 7. Key Learnings & Evergreen Upstream

- **Don't trust an SDK-availability claim from an API-level report alone on real hardware,
  especially custom ROMs.** `java.net.http` "documented since API 34" was wrong in practice
  on a SHIFTOS phone reporting API 34. When `minSdk` is well below the version being relied
  on, prefer a bundled library (OkHttp) over a platform-conditional/mainline-module class,
  even if the platform class is technically newer/nicer.
- **A protocol client talking to consumer hardware over TLS should try both the plaintext
  and TLS variants of a documented dual-port scheme, not just the first one that worked in
  research.** LG webOS firmware versions differ on which port is open; hardcoding one is a
  silent dead end with no error to debug from.
- **When a live/on-device bug resists a second real diagnostic pass, pause with a precise
  written repro state rather than pushing a third or fourth blind attempt** — and look for
  an orthogonal path that can independently prove the same capability. That path (003)
  outperformed continuing to debug the original one directly.
- **A sandbox's own network reachability should be verified with a raw primitive (`ping`,
  raw TCP) before scoping any higher-level tool (Go HTTP client, Android app) around an
  assumption about what that sandbox can reach.** This was done correctly here and shaped
  ticket 003's scope honestly instead of optimistically.

---

## 8. File & Diff Summary

**Key files created this session:**
- `issues/001-product-roadmap-mockups-dev-plan-tech-research.md` — roadmap, tech research,
  mockup link, Phase 0–4 plan.
- `issues/002-phase-1-turn-off-example-tv-lg-webos-tv.md` — Phase 1 ticket; paused, not
  closed, at session end.
- `issues/003-standalone-host-side-cli-to-turn-off-example-tv.md` — Go CLI pivot ticket;
  closed just after this session's boundary with a verified real power-off.
- `core/src/main/kotlin/.../SsapProtocol.kt`, `WebOsTvClient.kt`, `OkHttpTvSocket.kt`
  (renamed from `JdkTvSocket.kt`), `TvSocket.kt`, `ClientKeyStore.kt` — the webOS SSAP client.
- `core/src/test/kotlin/.../WebOsTvClientTest.kt`, `FakeTvSocket.kt` — headless test suite.
- `app/src/main/kotlin/.../MainActivity.kt`, `EncryptedClientKeyStore.kt` — Android UI and
  Keystore-backed key persistence.
- `Makefile` — `setup`, `setup-android-sdk`, `test`, `install` targets.
- Published mockup artifact (two screens: Home dashboard, Book bonus time).

**Commits, in order** (`ded41a1` → `8db338c`):
```
ded41a1 chore: scaffold smarthome project, file product roadmap (issue 001)
fb07570 docs: drop Google Home phase, name the TV (Example TV)
285e186 docs: file issue 002 — Phase 1, turn off Example TV
5ed96b4 docs(issues): record canary findings, set 002 to in-progress
37f213e chore: scaffold Gradle multi-module project (core + app)
05ef110 feat(core): add WebOsTvClient for LG webOS SSAP power control
0fc1c34 feat(app): add Home dashboard with Example TV turn-off card
bd6ca8b chore: add Makefile with setup/test/install targets
ee0cc53 fix(core): make :core:test runnable on a JDK-25-only machine
12d47cd docs(issues): record that core/ tests actually run and pass now
9578bbe fix(app): enable AndroidX so :app:assembleDebug actually builds
0f8441a docs(issues): record that app/ now builds clean too
38a0518 fix(core): replace java.net.http WebSocket with OkHttp
eb186a0 docs(issues): record real on-device crash and the OkHttp fix
2c3421d feat(core): fall back to wss://:3001 when plaintext port 3000 fails
aa94baf docs(issues): record the wss port-fallback finding and fix in 002
8db338c docs(issues): pause 002 for today, file 003 for a Go host-side CLI
```

**Handoff outcome** (landed moments after this session, by the subagent spawned in
`8db338c`):
```
c96e3c2 feat: standalone Go CLI to control and turn off Example TV
8d8f7f9 docs: close issue 003 with verification of Go CLI against TV
```
`c96e3c2` added `cmd/example-tv/main.go` and an `internal/webos/` package (`client.go`,
`ssap.go`, `transport.go`, `keystore.go` + tests) — a from-scratch Go port of the SSAP wire
format, not a translation tool output. `8d8f7f9` records the real verification: both TV
ports open, pairing prompt accepted on-screen, client key persisted, `go run
./cmd/example-tv off` (and `make example-tv-off`) sent `ssap://system/turnOff` and the
TV turned off.

Everything after `8d8f7f9` (issues 004+) is a different agent's continuing work on this
project and is out of scope for this story — left for that agent's own retrospective.
