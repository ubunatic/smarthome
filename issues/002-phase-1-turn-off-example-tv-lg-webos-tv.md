# 002 — Phase 1: turn off Example TV (LG webOS TV)

**Status**: Open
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

## 3. Implementation & Verification Plan

- [ ] Canary probe: pair with Example TV from a throwaway script/REPL, confirm
      `system/turnOff` actually powers it off, record exact request/response shapes here.
- [ ] `core/`: `WebOsTvClient` — pair (persist client key), connect, `turnOff()`.
- [ ] `core/` tests: headless JUnit against a mocked WebSocket — pairing handshake, turnOff
      request framing, reconnect-with-stored-key path. No emulator, no real TV needed.
- [ ] `app/`: single-screen Home dashboard (per the Phase 1 slice of the mockup —
      https://claude.ai/code/artifact/acf73ff5-dc8d-44ee-8c36-5e8b72cf7601) with the
      Example TV card wired to the real `turnOff()` call; on/off pill reflects last known
      state.
- [ ] Manual on-device check: install on phone, same Wi-Fi as Example TV, confirm the TV
      physically turns off.
- **Exit criteria**: pressing "Turn off TV" in the installed app turns off the real
  Example TV. Headless `core/` tests pass (`./gradlew :core:test`) before this is
  considered done — per `docs/AgenticLoop.md` Invariant 2, the real device check is required
  in addition to, not instead of, the test suite.

Close this ticket only after both the automated tests and the on-device check pass. Update
`issues/README.md` via `harnez index` when status changes.
