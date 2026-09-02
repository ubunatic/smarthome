# 002 — Phase 1: turn off Example TV (LG webOS TV)

**Status**: Open (code complete, both modules build clean and `core/` tests pass —
only the physical on-device power-off check remains, see §2)
**Priority**: P1 (High)
**Severity**: Minor
**Category**: Feature
**Related**: [001-product-roadmap-mockups-dev-plan-tech-research.md](001-product-roadmap-mockups-dev-plan-tech-research.md)

---

## 1. Problem & Motivation

First real feature of the smarthome Android app: turn off the living-room TV,
**"Example TV"** (LG webOS), from the phone. Scope, stack, and API research are already
settled in issue 001 — this ticket is the Phase 1 build.

Constraint: control is local-network only (webOS SSAP has no cloud API) — phone and TV must
be on the same Wi-Fi/LAN. No cloud fallback in v1; this is a documented limitation, not a
bug to fix later.

## 2. Technical Specification / Findings

- Stack: Kotlin, split `core/` (pure JVM, no Android deps) + `app/` (thin Android module).
  See issue 001 §3.1 for the rationale.
- Protocol: LG webOS **SSAP** over local WebSocket (`ws://<tv-ip>:3000/` or
  `wss://<tv-ip>:3001/` depending on firmware). One-time pairing handshake returns a client
  key; store and reuse it for subsequent connections. Power off = `ssap://system/turnOff`.
- Canary-probe the real TV before writing app code (per `docs/Canary.md`) — confirm port,
  pairing prompt behavior, and the exact turnOff response on this specific webOS version.
  Capture findings back into this ticket's §2 before moving to implementation.
- Discovery: TV IP can be a manual setting for v1 (no need to build SSDP discovery yet) —
  keep the first cut minimal.

### Canary probe findings (2026-09-02)

Attempted a real canary probe against Example TV from this dev sandbox before writing
the client, per `docs/Canary.md`.

- `arp -a` on this machine *does* resolve the TV on the LAN:
  `tv.local (198.51.100.50) at 00:11:22:33:44:55 [ether]` — so the
  device exists, is named consistently with "Example TV", and this machine's host
  network stack has ARP visibility into it.
- However, the sandbox this agent runs in is network-restricted from actually reaching
  that IP: `ping -c 2 198.51.100.50` → 100% packet loss; a raw TCP connect to both
  candidate SSAP ports failed outright: `bash -c 'cat < /dev/tcp/198.51.100.50/3000'`
  and `.../3001` both returned **`No route to host`** immediately (not a timeout — an
  active routing/firewall rejection at the sandbox boundary, distinct from the target
  host being unreachable).
- A scripted WebSocket pairing attempt (Python `websockets` lib, `ws://198.51.100.50:3000/`
  then `wss://.../3001/`) failed the same way: `OSError(113, "Connect call failed ...")`
  for both ports.
- Conclusion: **the live canary probe could not run from this sandbox** — this is the
  network-isolation case anticipated by the task brief, not a protocol or TV problem.
  No pairing prompt was ever shown on the TV; no `turnOff` was ever sent; the TV was not
  touched. The canary script is kept at
  `/tmp/claude-1000/-home-uwe-projects/26271390-e144-4ff6-bb12-89dea9d592eb/scratchpad/canary_webos.py`
  (scratchpad — not committed to the repo, since it never produced a real result to
  preserve) so a future run with real LAN access can reuse it as-is: it POSTs the
  standard webOS SSAP `register` manifest (permissions incl. `CONTROL_POWER`,
  `CONTROL_TV_STANBY`), waits for `type":"registered"` with a `client-key`, and — on
  request — would send `{"type":"request","uri":"ssap://system/turnOff"}`.
- **Action for the user**: run the same handshake from a machine that is actually on the
  `198.51.100.0/24` LAN (e.g. `python3 canary_webos.py` from the scratchpad path above,
  or just install the app per `make install` below) to get the real pairing prompt and
  confirm the exact `registered`/`turnOff` response shapes on this TV's webOS version.
  Until then, `core/`'s protocol implementation (`SsapProtocol.kt`) is built from the
  publicly documented/reverse-engineered SSAP wire format (the same shape used by the
  long-standing `hobbyquaker/lgtv2` community client), not a confirmed capture from this
  specific TV.
- Update (after `sudo dnf install -y java-25-openjdk-devel android-tools unzip`): `javac`
  and `adb` are now present (JDK 25.0.4.1). `./gradlew :core:test` was then actually run
  in this sandbox (not just code-reviewed) and **passes**: `BUILD SUCCESSFUL`, JUnit XML
  reports `tests="6" skipped="0" failures="0" errors="0"`. Getting there required two
  build-config fixes, both now committed:
  - `core/build.gradle.kts` previously pinned `jvmToolchain(17)`, but this machine only
    has JDK 25 installed and Gradle wasn't configured to auto-download a toolchain — fix:
    drop the toolchain pin (core has no Android-driven language constraint) and instead
    target JVM 21 bytecode directly (`kotlin { compilerOptions { jvmTarget.set(JVM_21) } }`
    + `java { sourceCompatibility/targetCompatibility = VERSION_21 }`), which JDK 25's
    `javac --release 21` can emit without needing a second JDK installed. Also required
    bumping the Kotlin Gradle plugin from 2.0.21 → 2.3.21: 2.0.21's compiler crashed
    (`IllegalArgumentException: 25.0.4.1`) trying to parse the JDK's own 4-component
    version string — a Kotlin compiler bug against very new JDK builds, fixed upstream by
    2.3.21. `app/build.gradle.kts`'s `kotlinOptions { jvmTarget = "17" }` was migrated to
    the `compilerOptions` DSL in the same pass (deprecated-API usage that had escalated to
    a hard configuration error under 2.3.21) purely so it stops blocking `:core:test`'s
    project-wide configuration phase — `app/` itself still can't build (no Android SDK in
    this sandbox), see the `Makefile`'s `setup-android-sdk` target.
  - `SsapProtocol.registerRequest`'s real bug, caught by the actual test run: the app
    manifest fields were being merged directly onto the `register` payload instead of
    nested under a `"manifest"` key (i.e. `payload = {forcePairing, pairingType, ...manifest
    fields flattened...}` instead of the correct `payload = {forcePairing, pairingType,
    manifest: {...}}`). Fixed in `core/src/main/kotlin/.../SsapProtocol.kt`; this is
    exactly the kind of protocol-framing bug the headless test suite exists to catch before
    it ever reaches a real TV.
- Update (after `make setup-android-sdk` — `platform-tools`, `platforms;android-34`,
  `build-tools;34.0.0` installed under `~/Android/Sdk`): added the project's
  `local.properties` (`sdk.dir=/home/uwe/Android/Sdk`, gitignored — not committed) and a
  `gradle.properties` (`android.useAndroidX=true`, required — AGP refused to resolve the
  AndroidX dependency graph without it, since `useAndroidX` isn't on by default). With
  both in place, `./gradlew :app:assembleDebug` was run for real — the first actual build
  attempt of `app/` — and it **succeeded outright**, no code changes needed beyond the two
  properties files: `BUILD SUCCESSFUL`, APK produced at
  `app/build/outputs/apk/debug/app-debug.apk` (~6.9 MB). Re-ran `./gradlew :core:test`
  immediately after (forced, no cache) to confirm no regression from touching build files:
  still `BUILD SUCCESSFUL`, 6/6 tests passing.
- On the network side: re-confirmed independently (separate run, same host) that this
  sandbox still has no LAN route to Example TV (`198.51.100.50`) — `ping` and raw TCP
  to port 3000 both fail with "No route to host", consistent with the original canary
  finding above. This is a sandbox-wide restriction, not specific to any one run; the live
  pairing/turnOff probe genuinely requires the user's own device on their own LAN and is
  not achievable from here.

## 3. Implementation & Verification Plan

- [x] Canary probe: attempted from this dev sandbox; blocked by sandbox network isolation
      (see findings above) — not a TV or protocol issue. Re-run required on a real LAN.
- [x] `core/`: `WebOsTvClient` — pair (persist client key), connect, `turnOff()`. See
      `core/src/main/kotlin/com/ubunatic/smarthome/core/` (`WebOsTvClient.kt`,
      `SsapProtocol.kt`, `TvSocket.kt`, `JdkTvSocket.kt`, `ClientKeyStore.kt`).
- [x] `core/` tests: headless JUnit against a mocked WebSocket — pairing handshake, turnOff
      request framing, reconnect-with-stored-key path, error handling. See
      `core/src/test/kotlin/.../WebOsTvClientTest.kt` + `FakeTvSocket.kt`. **Actually run**
      in this sandbox once `javac` was installed: `./gradlew :core:test` → `BUILD
      SUCCESSFUL`, 6/6 tests passing (`tests="6" skipped="0" failures="0" errors="0"` in
      the JUnit XML report). The run also caught and fixed a real bug in
      `SsapProtocol.registerRequest` (manifest fields weren't nested under `"manifest"` in
      the payload) — see §2 update above.
- [x] `app/`: single-screen Home dashboard (per the Phase 1 slice of the mockup —
      https://claude.ai/code/artifact/acf73ff5-dc8d-44ee-8c36-5e8b72cf7601) with the
      Example TV card wired to the real `turnOff()` call; on/off pill reflects last known
      state. See `app/src/main/kotlin/.../MainActivity.kt`. **Builds clean**:
      `./gradlew :app:assembleDebug` → `BUILD SUCCESSFUL`, APK at
      `app/build/outputs/apk/debug/app-debug.apk`. TV IP is currently a hardcoded constant
      (`MainActivity.EXAMPLE_TV_IP`) per the v1 "manual setting" scope.
- [ ] Manual on-device check: install on phone, same Wi-Fi as Example TV, confirm the TV
      physically turns off. **Not done** — genuinely requires the user's own device and LAN;
      confirmed (twice, independently) that this sandbox has no route to the TV at all.
- **Exit criteria**: pressing "Turn off TV" in the installed app turns off the real
  Example TV. Headless `core/` tests pass (`./gradlew :core:test`) before this is
  considered done — per `docs/AgenticLoop.md` Invariant 2, the real device check is required
  in addition to, not instead of, the test suite. **Code, build, and test half: done** —
  both `core/` and `app/` build clean, `core/` tests pass 6/6. **On-device half: still
  open**, and is expected to be the user's own final step (this sandbox cannot reach the
  TV).

**Not closing this ticket**: the code is complete and both modules build/test clean, but
the on-device check (installed app, real Example TV, physical power-off) has not
happened — that step is not achievable in this sandbox (no LAN route to the TV) and needs
the user to install the built APK on a phone on the same Wi-Fi as Example TV and confirm
the "Turn off TV" button actually turns it off, including approving the one-time on-screen
pairing prompt. Close this ticket only once that on-device check passes. Update
`issues/README.md` via `harnez index` when status changes.
