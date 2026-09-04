# 005 — Add explicit connection and handshake timeouts to OkHttpTvSocket

**Status**: Closed
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**: [002-phase-1-turn-off-example-tv-lg-webos-tv.md](002-phase-1-turn-off-example-tv-lg-webos-tv.md), [003-standalone-host-side-cli-to-turn-off-example-tv.md](003-standalone-host-side-cli-to-turn-off-example-tv.md)

---

## 1. Problem & Motivation

During on-device verification of `WebOsTvClient` in the Android app (issue 002), the TV received the `turnOff` command and successfully powered down. However, the app UI remained on "Turning off…" indefinitely instead of resetting the button state to enable further interaction.

In `OkHttpTvSocket.kt`, `OkHttpClient.Builder()` configures `.readTimeout(0, TimeUnit.MILLISECONDS)` for WebSocket persistence, but leaves `connectTimeout` at default and has no handshake/operation timeout or fallback watchdog. When the TV powers off, the connection may drop abruptly without sending a normal WebSocket closure frame, leaving the client waiting for a clean close or response.

## 2. Technical Specification / Findings

- **Missing Connect Timeout**:
  - `OkHttpClient.Builder` in `OkHttpTvSocket.kt` needs an explicit `connectTimeout` (e.g. 5 seconds, matching the Go client's `DialTimeout = 5 * time.Second`).
- **CompletableFuture / Operation Timeout**:
  - `WebOsTvClient.turnOff()` (and other SSAP command methods) should either time out the underlying `CompletableFuture` if no response is received within a reasonable threshold (e.g. 10–15s), or `MainActivity` should apply a timeout / fallback in coroutine or future handling.
  - When the TV turns off immediately, the connection reset must complete exceptionally or complete normally upon socket closure if the turnOff request was already dispatched.
- **Error Propagation**:
  - Ensure any uncaught transport error or timeout in `onFailure` reliably propagates through `onError` and completes the future exceptionally so the UI re-enables the button and presents the appropriate error/status text.

## 3. Implementation & Verification Plan

- [ ] Add explicit `connectTimeout(5, TimeUnit.SECONDS)` to `OkHttpTvSocket`'s `OkHttpClient.Builder`.
- [ ] Add timeout or socket teardown handling when TV powers off immediately after acknowledging `turnOff`.
- [ ] Verify headless unit tests in `core/` (`WebOsTvClientTest.kt`) cover timeout / disconnection scenarios.
- [ ] Verify on physical phone (`adb`) that UI resets cleanly when command finishes or fails.
