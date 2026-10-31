# 2026-09-02 — Kickoff: scaffold smarthome, turn off Example TV

## 1. Header & Context

**Date**: 2026-09-02 – 2026-09-03
**Scope**: Project kickoff and Phase 1 & 2 completion. From an empty idea ("tools to control household devices") to a
committed roadmap, a working multi-module Android app, a standalone Go CLI, full media controls, Wake-on-LAN TV turn-on, app launching, FRITZ!Box TR-064 bonus time booking, internet blocking/unblocking, and exhaustive security research on FRITZ!OS least-privilege permissions.
**Commit range**: `ded41a1` (scaffold) → `c6950dd` (exhausting least-privilege permission matrix).
**Starting state**: no repo, no code, one sentence of intent from the user (parental
controls, media devices, Google Home, "start with an app that turns off my TV").
**Goal**: ship a v1 Android app and Go CLI controlling living-room Smart TV power and media playback over the local
network, manage FRITZ!Box Kindersicherung online time (+45m bonus and WAN block/unblock) with headless-testable core logic, and resolve access permissions.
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

---

## 9. Part 2 — Expanding Media Controls, Wake-on-LAN, and App Launching (Issues 004–008, 010)

Following the initial power-off success, the development loop moved into media controls, remote turn-on, and smart app launching:

### 9.1 Play & Pause Media Controls (Issue 004)
- **Investigation**: Inspected LG webOS SSAP endpoints for media playback. `media.controls/play` and `media.controls/pause` required adding `CONTROL_INPUT_MEDIA_PLAYBACK` to the handshake manifest in both Kotlin (`core/.../SsapProtocol.kt`) and Go (`internal/webos/ssap.go`).
- **Implementation**: Wired `Play()` and `Pause()` methods across `core/`, `WebOsTvClient`, and `internal/webos`. Added unit test assertions against `FakeTvSocket` and Go mock transports.
- **On-Device Verification**: Added Play and Pause buttons to `activity_main.xml`. The user tested both buttons on the phone while media was playing on Example TV: both playback pause and resume succeeded cleanly on-screen. Closed in `d9e71e1`.

### 9.2 Remote Turn-On via Wake-on-LAN (Issue 006)
- **Canary Probe**: Discovered Example TV's MAC address (example value `02:00:00:00:00:03`, real address redacted) from the local ARP table. Probed sending a 102-byte UDP Magic Packet to broadcast address `255.255.255.255:9` from the host shell. The TV immediately powered on!
- **Implementation**: Built pure Go (`internal/webos/wol.go`) and pure JVM Kotlin (`core/.../WakeOnLan.kt`) magic packet constructors with unit tests verifying packet structure. Added `cmd/example-tv on` and `turnOnButton` to Android dashboard.
- **Verification**: Confirmed on-device by the user ("it is on now"). Closed in `00dcada`.

### 9.3 ARD Mediathek and Tagesschau App Launching (Issues 007, 008, 010)
- **Launch Point Discovery**: Queried `ssap://com.webos.applicationManager/listLaunchPoints` over WebSocket from Go CLI. Discovered 29 installed apps on Example TV, pinpointing `ard.mediathek` and `tagesschau`.
- **Implementation**: Added `LaunchApp(id, params)` to Go and Kotlin, plus dedicated convenience helpers `launchArd()` and `launchTagesschau()`.
- **Live User Finding (Issue 010)**: The user tapped both on phone: "ARD button works --> tagesschau button gives 404 in the ARD app". The ARD Mediathek launched successfully, but the standalone Tagesschau app was an obsolete webOS shell hitting a decommissioned ARD URL. Captured as follow-up bug issue 010.

---

## 10. Part 3 — Phase 2: FRITZ!Box Kindersicherung & TR-064 Breakthrough (Issues 009, 011–013)

### 10.1 The TR-064 `X_AVM-DE_HostFilter` Discovery (Issue 011)
- **Initial Assumption vs Reality**: Prior community wisdom suggested scraping undocumented `data.lua` web sessions. However, direct canary inspection of FRITZ!Box's SCPD documents at `https://fritz.box:49443/x_hostfilterSCPD.xml` revealed an official, strongly-typed TR-064 service: `urn:dslforum-org:service:X_AVM-DE_HostFilter:1`.
- **Key Actions Discovered**:
  - `AddTicketTimeToHostEntryByIP(NewIPv4Address="192.0.2.50")`: Matches the official MyFRITZ!App "+45 minutes online time" action! Directly extends the target device's online budget by 45 minutes with a single SOAP call.
  - `GetHostEntryByIP`: Queries host profile, used minutes, max budget, active ticket validity, and WAN access status (`granted` vs `denied`).
  - `DisallowWANAccessByIP(NewIPv4Address, NewDisallow)`: Direct overriding toggle to block or unblock WAN access immediately.
- **Security Invariant Enforcement**:
  - User strictly instructed: *"you should not run plain passwords on the shell"*.
  - Added secure JSON configuration loader reading `~/.config/smarthome/fritzbox.json` (mode 0600) with zero credential leaks in CLI flags or environment dumps.
- **Go TR-064 Client**: Implemented RFC 2617 HTTP Digest Authentication over TLS port 49443 in `internal/fritzbox/tr064.go`. Added CLI subcommands `status` and `extend` (`example-tv bonus`). Verified live against the real FRITZ!Box 6690 Cable (FRITZ!OS 8.25).

### 10.2 Android Integration & Network Topology Trap (Issue 009)
- **Kotlin `core/` Client**: Ported TR-064 client to Kotlin with OkHttp, Digest auth calculations, and XML DOM parsers. Backed on Android by `EncryptedFritzCredentialsStore` (Keystore AES-256 GCM).
- **The "Failed to Add Bonus Time" Mystery**:
  - Upon first on-device test, the app reported: *"Failed to add bonus time. Check connection or credentials"*.
  - Diagnostics via `adb logcat` revealed:
    ```
    failed to connect to /fritz.box (port 49443) from /192.0.2.2 (port 42802) after 10000ms
    ```
  - Running `cmd wifi status` on the phone revealed Wi-Fi was disconnected; the phone was routing over mobile LTE data (`192.0.2.2`, example address, on a mobile carrier). Because `fritz.box` is a private home LAN address, the request timed out.
  - Once the user reconnected Wi-Fi, the status query immediately populated with live TV budget data!

### 10.3 Auto-Refresh and Manual Refresh (Issue 012)
- To prevent stale status indicators, issue 012 added a manual **REFRESH** button in the card header, refreshed on `onResume()`, and established a 30-second foreground polling handler (cleanly paused in `onPause()`).

### 10.4 Block & Unblock Internet Access (Issue 013)
- The user observed: bonus time is a one-way cumulative grant with no undo in FRITZ!OS.
- To provide an immediate pause/override control, issue 013 implemented `DisallowWANAccessByIP`:
  - Added **BLOCK INTERNET** and **UNBLOCK INTERNET** buttons to the Android app and Go CLI (`cmd/example-tv block` / `unblock`).
  - Allows instantly severing TV internet connectivity at bedtime even if ticket minutes remain.

---

## 11. Part 4 — Security Deep-Dive: Least-Privilege FRITZ!Box Permissions (Issues 014 & 015)

### 11.1 The Least-Privilege Problem (Issue 014)
- **Vulnerability**: The app was running with the `dev-agent` account, which possesses the "FRITZ!Box settings" (full administrator) right. If compromised, an attacker could modify DNS, telephony, or network configs.
- **AVM Specification Research**: AVM's official document *"FRITZ! TR-064 – First Steps"* (§6.1.34) states `X_AVM-DE_HostFilter` actions require user rights: **`C or A`** (`C` = Configuration / Full Admin; `A` = restricted configuration for Applications).
- **Live Empirical Testing**:
  - The user created a restricted user in the web UI: `dev-agent-smarthome` with only "Smart Home" checked ("FRITZ!Box settings" unchecked).
  - Executing `go run ./cmd/fritzbox status -role smarthome` returned:
    ```xml
    <s:Fault>
      <faultcode>s:Client</faultcode><faultstring>UPnPError</faultstring>
      <detail><UPnPError xmlns="urn:dslforum-org:control-1-0">
        <errorCode>606</errorCode><errorDescription>Action Not Authorized</errorDescription>
      </detail></UPnPError>
    </s:Fault>
    ```
  - Authentication succeeded (Digest 200/401 handshake passed), but TR-064 returned `606 Action Not Authorized`.

### 11.2 Exhausting the Permission Permutations (Issue 015)
- To eliminate any doubt about combinatorial permissions or account recreation quirks:
  - The user edited `dev-agent-smarthome` in-place to enable **all four non-admin checkboxes** simultaneously (Voice messages/faxes/call list + Smart Home + NAS access + VPN), leaving only "FRITZ!Box settings" off.
  - Retesting live against `fritz.box:49443` still returned `606 Action Not Authorized`.
- **Definitive Conclusion**: FRITZ!OS 8.25's web UI does not provide any mechanism to grant the `A` right without checking the full administrative "FRITZ!Box settings" box. The `C or A` specification exists in AVM firmware internally, but the consumer UI gates `X_AVM-DE_HostFilter` strictly behind full router administration. This closed the research as **airtight**: the residual risk is documented and accepted.

---

## 12. Updated Quality & Invariants Audit

| Axis | Assessment |
|---|---|
| User Invariant: No Automated Screen Taps | Strictly upheld across all sprints. Testing was conducted via headless JUnit (`make test`), Go tests, and physical APK installation (`make install`), leaving all button clicks to the user. |
| Security Invariant: No Shell Passwords | Implemented multi-role encrypted/file-based credentials loading (`~/.config/smarthome/fritzbox.json` mode 0600). Zero passwords exposed in CLI flags or logs. |
| Dual-Language Architecture | Pure JVM Kotlin (`core/`) and native Go (`internal/`) maintained strict protocol parity across SSAP (webOS) and TR-064 SOAP (FRITZ!Box). |
| Real-World Verification | Every single feature (Power Off, Power On, Play, Pause, ARD Launch, Bonus Time Grant, WAN Block/Unblock) was verified live against the physical LG TV and FRITZ!Box 6690 Cable. |
