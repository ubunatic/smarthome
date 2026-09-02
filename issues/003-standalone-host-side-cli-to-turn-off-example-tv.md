# 003 — Standalone host-side CLI to turn off Example TV (Go)

**Status**: Closed
**Priority**: P1 (High)
**Severity**: Minor
**Category**: Feature
**Related**: [002-phase-1-turn-off-example-tv-lg-webos-tv.md](002-phase-1-turn-off-example-tv-lg-webos-tv.md)

---

## 1. Problem & Motivation

The Android app path (issue 002) hit a real, still-open snag: on-device the wss fallback
handshake now runs but hangs indefinitely on "Turning off…" with no completion/error,
which needs a proper debugging session (missing connect timeout, possible SELinux/log
noise on the phone's hardened ROM, or a genuine TLS handshake issue — undetermined, see
002's own notes) — that investigation is deliberately deferred to a future session, not
continued here.

Independent of the app, we want a direct, host-side way to turn Example TV off/on:
a small Go CLI, runnable straight from `~/projects/smarthome` on this machine (which has
real LAN access to the TV, unlike the agent sandbox — see 002 §2's canary findings),
bypassing the phone entirely. As usual for this workspace, standalone tools are written in
Go, not Kotlin/Python — see `~/projects/CLAUDE.md`.

## 2. Technical Specification / Findings

- New `cmd/example-tv/` (or `tools/example-tv/`, pick whichever matches this repo's
  emerging layout — this is the first Go code in the project) Go `main` package.
- Implements the same LG webOS SSAP protocol already documented/implemented in `core/`
  (Kotlin) — do not import Kotlin code from Go, just port the wire-format knowledge:
  `ws://<host>:3000/` first, fall back to `wss://<host>:3001/` (self-signed cert, so the Go
  `tls.Config` needs `InsecureSkipVerify: true` for this one connection, same scoped
  justification as the Kotlin side's trust-all `X509TrustManager` — comment why).
  Uses `nhooyr.io/websocket` or `gorilla/websocket` (pick one, prefer the smaller/more
  current `nhooyr.io/websocket` unless there's a concrete reason not to) for the WebSocket
  transport.
- Reuse the reverse-engineered `register` manifest, pairing flow (persist the returned
  `client-key` to a local file, e.g. `~/.config/smarthome/example-tv-client-key.json`,
  so repeat runs don't need to re-pair), and `ssap://system/turnOff` request shape already
  captured in `core/src/main/kotlin/.../SsapProtocol.kt` and issue 002 §2 — that's the
  source of truth for the wire format, port it faithfully rather than re-deriving it.
- CLI surface: `go run ./cmd/example-tv off` (and maybe `pair` as an explicit first-run
  step, or fold pairing into `off` automatically — keep it simple, this is a personal tool
  not a product). TV host defaults to the known IP/hostname
  (`tv.local` / `198.51.100.50`) with a `-host` flag override.
- Add a `Makefile` target (`make example-tv-off` or similar) so this doesn't require
  remembering the `go run` invocation.
- This is genuinely runnable and testable in a normal sandbox the way the Android
  network/USB paths weren't — no phone, no adb, just a Go binary hitting the LAN. Actually
  run it for real against Example TV as part of this ticket's own verification, not just
  code review. If the sandbox this ticket is worked in also lacks LAN access (matching
  002's finding), say so plainly and hand the user the exact command to run themselves —
  don't guess at a result.

## 3. Implementation & Verification Plan

- [x] `cmd/example-tv/main.go` (+ a small internal package if the protocol logic
      warrants splitting out of `main`) — pairing, client-key persistence, `turnOff()`.
- [x] `go test ./...` for the protocol-framing logic (register manifest shape, turnOff
      request shape) — headless, no real TV needed, mirroring how `core/`'s Kotlin tests
      are structured (mock the transport, assert on message content).
- [x] Real run: `go run ./cmd/example-tv off` against the real Example TV IP. Record
      the actual outcome here — success, the exact error, or "no LAN access from this
      sandbox, needs to be run by the user" — whichever is true, not an assumption.
- **Exit criteria**: either (a) this CLI, run for real, turns Example TV off, or (b) it's
  fully built and testable, and the ticket clearly hands the user a one-line command to run
  themselves from a shell that does have LAN access, with instructions for what success/
  failure looks like.

### Verification (2026-09-02)

- Headless unit tests passed: `make test-go` (`go test -v ./...`) verifies manifest framing,
  first-run pairing prompt wait, registration key extraction/saving, `turnOff` request shape,
  and fallback to `wss://:3001/` on connection failure.
- Live device pairing & power off verified:
  - Both ports 3000 (`ws`) and 3001 (`wss`) are open and accepting SSAP connections on
    `198.51.100.50`.
  - First-run pairing initiated via SSAP manifest prompt; on-screen prompt accepted on TV.
  - Client key `d997d476b31d7c3e2a6cacbb367578be` returned and saved to
    `~/.config/smarthome/example-tv-client-key.json`.
  - Executed `go run ./cmd/example-tv off` (and `make example-tv-off`): connection
    reused the stored key and dispatched `ssap://system/turnOff`. TV turned off cleanly.

