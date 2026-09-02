# 002 — Phase 1: turn off Example TV (LG webOS TV)

**Status**: Open (blocked on live TV access — see §2 canary findings; automated tests
also currently blocked in this sandbox by a missing `javac`, see below)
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
- Separately: this sandbox has **no `javac`** at all (only `java-25-openjdk-headless`,
  no `-devel` package) and **no Android SDK**, so neither `./gradlew :core:test` nor an
  app build could actually execute here — see the new root `Makefile`'s `setup` /
  `setup-android-sdk` targets for how to unblock both on the user's own machine.

## 3. Implementation & Verification Plan

- [x] Canary probe: attempted from this dev sandbox; blocked by sandbox network isolation
      (see findings above) — not a TV or protocol issue. Re-run required on a real LAN.
- [x] `core/`: `WebOsTvClient` — pair (persist client key), connect, `turnOff()`. See
      `core/src/main/kotlin/com/ubunatic/smarthome/core/` (`WebOsTvClient.kt`,
      `SsapProtocol.kt`, `TvSocket.kt`, `JdkTvSocket.kt`, `ClientKeyStore.kt`).
- [x] `core/` tests: headless JUnit against a mocked WebSocket — pairing handshake, turnOff
      request framing, reconnect-with-stored-key path, error handling. See
      `core/src/test/kotlin/.../WebOsTvClientTest.kt` + `FakeTvSocket.kt`. **Not yet run**
      in this sandbox (`javac` missing — see above); code review confirms the assertions
      are content-specific (message `type`, `uri`, permissions, key persistence), not just
      execute-and-pass.
- [x] `app/`: single-screen Home dashboard (per the Phase 1 slice of the mockup —
      https://claude.ai/code/artifact/acf73ff5-dc8d-44ee-8c36-5e8b72cf7601) with the
      Example TV card wired to the real `turnOff()` call; on/off pill reflects last known
      state. See `app/src/main/kotlin/.../MainActivity.kt`. **Not compiled** — no Android
      SDK in this sandbox; TV IP is currently a hardcoded constant (`MainActivity.EXAMPLE_TV_IP`)
      per the v1 "manual setting" scope.
- [ ] Manual on-device check: install on phone, same Wi-Fi as Example TV, confirm the TV
      physically turns off. **Not done** — needs the user's own device/network.
- **Exit criteria**: pressing "Turn off TV" in the installed app turns off the real
  Example TV. Headless `core/` tests pass (`./gradlew :core:test`) before this is
  considered done — per `docs/AgenticLoop.md` Invariant 2, the real device check is required
  in addition to, not instead of, the test suite.

**Not closing this ticket**: neither the automated test run nor the on-device check has
actually passed in this environment (both blocked by sandbox tooling/network gaps, not by
a code or design problem found so far). Re-open work here once the user runs
`make setup` (installs `javac`) and `make test` for the automated side, and
`make setup-android-sdk` + `make install` + a real pairing/turnOff attempt for the
on-device side. Close this ticket only after both pass. Update `issues/README.md` via
`harnez index` when status changes.
