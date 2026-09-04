# 001 — Product roadmap: mockups, dev plan, tech research

**Status**: Closed
**Priority**: P1 (High)
**Severity**: Minor
**Category**: Documentation
**Related**: [Home Control Mockup (Artifact)](https://claude.ai/code/artifact/acf73ff5-dc8d-44ee-8c36-5e8b72cf7601)

---

## 1. Problem & Motivation

`smarthome` is a new project for tools/apps controlling household devices: FRITZ!Box
parental-control profiles, media devices, and more over time (Google Home and other
product integrations are explicitly deferred — see 3.4). Before writing code we need a
shared plan: what the first app does, what it looks like, and which APIs it actually talks
to.

First concrete app: an Android app (used by both spouses) whose v1 does exactly two things:

1. Turn off the living-room Smart TV, "Example TV" (LG webOS).
2. Book +45 min of bonus online time on the FRITZ!Box "TV" parental-control profile
   assigned to that TV.

Constraints from the requester: compiles fast, testable headless (no emulator required for
the core logic), installable on two personal Android phones (no Play Store release needed
for v1).

---

## 2. Mockups

Two screens cover v1: **Home dashboard** (device cards + primary actions) and **Book bonus
time** (the +45 min flow). See the published mockup:
https://claude.ai/code/artifact/acf73ff5-dc8d-44ee-8c36-5e8b72cf7601

Key decisions baked into the mockup:
- The TV card and the "TV" profile card are separate — one controls power, the other
  controls time budget. They are visually linked (same device name) but are two different
  backends (webOS vs. FRITZ!Box).
- Bonus-time stepper defaults to **+45 min** (the stated first task) with +15/+30/+60 as
  quick alternates, matching how the FRITZ!Box UI itself offers a fixed grant rather than a
  free-form timer.
- A "Google Home speaker" card is shown disabled as a placeholder for the later phase — not
  implemented in v1.
- No countdown/undo: bonus time is a one-way grant that resets at midnight, same as the
  FRITZ!Box UI's own behavior — no reason to build state we'd have to reconcile.

---

## 3. Tech Research

### 3.1 App stack: Kotlin, Flutter, or Go?

| | Kotlin (native) | Go + gomobile | Flutter (Dart) |
|---|---|---|---|
| Compile speed | Fast for small modules; Android Gradle plugin overhead only on the thin UI layer | Fastest raw compiler, but gomobile's Android binding step adds its own overhead | Slowest of the three — full engine + AOT/JIT toolchain |
| Headless testing | Plain JUnit on a pure-JVM module — no emulator, no Android deps, sub-second runs | `go test` on the shared core — trivially headless | `flutter test` is headless but pulls in the Flutter engine/test harness |
| Android system API access (webOS discovery, network sockets, notifications) | Direct, first-class | Present via gomobile bindings but thinner/less documented, more friction for anything beyond plain networking | Full access via platform channels, but adds a bridging layer for what's otherwise a plain HTTP/WebSocket app |
| Fit for 2-screen, 2-backend v1 | Good — the whole app is HTTP + WebSocket calls, no need for a UI framework's overhead | Good for the client logic, weak for shipping a real Android UI | Overkill — cross-platform reuse doesn't pay off for a 2-person, Android-only app |

**Recommendation: Kotlin**, split as:
- `core/` — pure-Kotlin/JVM module, no Android dependency. Holds the webOS SSAP client and
  the FRITZ!Box clients (TR-064 + session/data.lua). Tested with plain JUnit — `./gradlew
  :core:test` runs in CI or locally with no emulator, no device, seconds not minutes.
- `app/` — thin Android module (single Activity, Compose or plain Views) wiring `core/` to
  the two mockup screens. Only this module needs the Android Gradle plugin's slower build
  path, and it stays small on purpose.

This gets fast compiles from keeping the Android-specific surface minimal, and headless
testability from keeping all the actual device-control logic in a plain JVM module. Revisit
if/when the project needs iOS or a desktop companion — it doesn't for v1.

### 3.2 TV control: LG webOS

LG webOS TVs expose the **SSAP (Second Screen Application Protocol)** over a local WebSocket
(`ws://<tv-ip>:3000/` or `wss://<tv-ip>:3001/` on newer firmware), the same protocol the LG
ThinQ/Remote apps use. Pairing is a one-time handshake that returns a client key to store and
reuse. Power off is a direct `ssap://system/turnOff` request once paired — no cloud
round-trip, no HDMI-CEC dependency.

The requester noted a preference for controlling the TV "via std. home media controls" if
possible — i.e. Google Cast/DIAL/Chromecast-style discovery instead of an LG-specific
protocol. Researched tradeoff: **Cast/DIAL cannot power off a TV** — those protocols only
launch/control cast receivers and have no power-off primitive. Google Home *can* power off a
TV, but only via HDMI-CEC through a Chromecast/Google TV device plugged into the TV, which
adds a hop, a second device dependency, and Google Home API access (see 3.4) — more moving
parts for the same outcome.

**Decision for v1: direct webOS SSAP.** It's a documented, TV-native primitive with no extra
hardware, matching "compiles fast, test headless, no external cloud dependency." Revisit
Google Home/Cast as an *additional* control surface once the app already works — that's a
"how else can you trigger the same action" question, not a v1 blocker.

**Open item before Phase 1 build**: confirm the exact TV model, and canary-probe the SSAP
handshake against it before writing app code (see `docs/Canary.md`) — pairing/permission
prompts vary slightly by webOS version.

### 3.3 FRITZ!Box: TR-064 vs. internal session API

FRITZ!Box (6690 Cable, FRITZ!OS 8.25 per requester) exposes two distinct APIs:

- **TR-064** (SOAP/UPnP, `https://fritz.box:49443/`) — official, documented, stable across
  firmware versions. Covers WAN/LAN status, WLAN, host list, call lists, some smart-home
  switches. **Does not expose parental-control bonus time** — AVM has never published a
  TR-064 action for granting "Zusatzzeit" on a Kindersicherung profile.
- **Internal web-UI session API** (`login_sid.lua` for auth, `data.lua` for page actions) —
  undocumented but stable in practice; this is what the FRITZ!Box's own web UI calls when a
  parent clicks "bonus time" in the box's Kindersicherung page, and what existing
  community integrations (Home Assistant's `fritzbox_callmonitor`/community bonus-time
  scripts) reverse-engineer against. Requires a session ID (SID) obtained via a
  PBKDF2/MD5 challenge-response login, then a `data.lua` POST naming the profile and the
  minutes to grant.

**Decision for v1: internal session API (`login_sid.lua` + `data.lua`)** for the bonus-time
feature — it's the only path that actually exposes this function. TR-064 stays the fallback
reference for anything that *is* standard (e.g. later phases: WLAN toggling, host list for
device discovery).

**Open item before Phase 2 build**: canary-probe the exact `data.lua` form fields against
this specific 6690/8.25 box (endpoint field names have shifted across FRITZ!OS major
versions) and confirm the "TV" profile's internal identifier before wiring the app to it.

### 3.4 Further integrations (deferred)

Google Home speakers and any other device family are explicitly out of scope for now —
dropped from this roadmap rather than parked as a named phase. When a concrete next device
shows up, research its API the same way 3.2/3.3 did before scoping a phase for it (Google
Home in particular is heavier than webOS/FRITZ!Box: Local Home SDK or Smart Home/Assistant
API, both requiring a published app and cloud project — worth knowing going in if it comes
back).

---

## 4. Development Roadmap

Each phase ends with a working, testable increment — no phase depends on UI polish from a
later one.

**Phase 0 — Project scaffold** *(this ticket)*
- Repo, `AGENTS.md`, issue tracker, roadmap, mockups. Done once this ticket closes.

**Phase 1 — Turn off the TV**
- Constraint: SSAP is local-network only — phone and "Example TV" must be on the same
  Wi-Fi/LAN (no cloud fallback in v1; document this as a known limitation, not a bug).
- `core/` module with a webOS SSAP client (pair, store client key, `system/turnOff`).
- Canary probe against the real TV first (see 3.2).
- `app/` with Screen 1 (Home dashboard), TV card wired to the real action.
- Headless JUnit tests for the SSAP client (mocked WebSocket); manual on-device check for
  the real pairing/power-off round trip.
- **Exit criteria**: pressing "Turn off TV" in the installed app turns off the real TV.

**Phase 2 — Book bonus time**
- `core/` module gains a FRITZ!Box session client (`login_sid.lua` auth, `data.lua` bonus
  time grant) after the canary probe in 3.3 confirms field names for this box/firmware.
- Home dashboard's "TV" profile card gains live remaining-minutes display.
- Screen 2 (bonus-time sheet) wired to the real grant call, defaulting to +45 min.
- Headless JUnit tests for the session client (mocked HTTP); manual on-device check against
  the real FRITZ!Box.
- **Exit criteria**: booking +45 min in the app visibly adds time in the FRITZ!Box's own
  Kindersicherung UI.

**Phase 3 — Install & daily use hardening**
- Signed debug build installable on both phones without a Play Store listing (direct APK,
  or a minimal internal distribution channel).
- Store FRITZ!Box credentials and the webOS client key securely on-device (Android Keystore
  / EncryptedSharedPreferences) rather than in app source.
- Basic error states in both screens (TV unreachable, FRITZ!Box login failure) — the two
  realistic failure modes for a two-person household tool.

**Phase 4 — Expand device coverage (deferred, unscoped)**
- Additional FRITZ!Box parental-control profiles beyond "TV".
- Additional media devices and product integrations (e.g. Google Home) as they become
  relevant — research each one's API (per 3.4) before scoping its own ticket. Not planned
  in detail yet.

---

## 5. Implementation & Verification Plan

- Close this ticket once: `AGENTS.md`, this roadmap, and the mockup artifact all exist and
  are committed (Phase 0 exit criteria — no code yet).
- File Phase 1 as its own ticket (`harnez find issues next --reserve`) before starting
  implementation; keep one ticket per phase so status/priority tracking stays meaningful.
- Each later phase's ticket must name its own exit criteria as a real, observable action
  (device physically turns off; FRITZ!Box UI visibly shows added minutes) — not just "tests
  pass", per `docs/AgenticLoop.md` Invariant 2 (Canary & Test-Driven Verification).
