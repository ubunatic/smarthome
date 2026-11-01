# 069 — App crashes on start on Android 10: CompletableFuture.exceptionallyCompose missing

**Status**: Closed — Fixed in 5a42cbd (recoverWithFuture replaces exceptionallyCompose) + guard 5e64da7 (lint NewApi error in make check, core -Xjdk-release=8; fails on old code). On MUN5T19509000138 (API 29) debug app runs without FATAL; owner confirmed FRITZ!Box status shows on home Wi-Fi. make test exit 0.
**Priority**: P0 (Critical)
**Severity**: Critical
**Category**: Bug / Android compatibility
**Related**: 061 (introduced the call in 067571f), 064

## Problem

The debug app crashes on every start on the owner's phone (MUN5T19509000138, Android 10, API 29) once FRITZ!Box credentials are present (imported by QR):

```
java.lang.NoSuchMethodError: No virtual method exceptionallyCompose(Ljava/util/function/Function;)...CompletableFuture
  at MainActivity.refreshFritzStatus(MainActivity.kt:792)
  at MainActivity.onResume(MainActivity.kt:252)
```

`CompletableFuture.exceptionallyCompose` is Java 12 and not in Android's runtime below API 33. minSdk is 26. Android lint did not flag it.

## Goal

/goal The app starts and refreshes FRITZ!Box status on API 26-32 without the crash, and the build fails if a Java API above minSdk is used again; stop and report if a fix needs a minSdk change or an owner decision.

## Acceptance

- No `exceptionallyCompose` (or other API>26 java.util.concurrent/java.* call) in app/core; equivalent error handling kept (fallback behaviour unchanged).
- A guard: Android lint `NewApi` (or equivalent) enabled as an error in `make check` for app and core, proven by it failing on the old code.
- Unit test for the fallback path if feasible.
- On MUN5T19509000138 the debug app opens with FRITZ!Box credentials present and shows status; `adb logcat -b crash` has no new FATAL from the app.

## Delivery notes

- Guard: `make lint` (`:app:lintDebug`, NewApi as error via `lint { error += "NewApi" }`) is now part of `make check`. On the old code it failed with four `CompletableFuture#exceptionallyCompose` NewApi errors (MainActivity.kt:792/828/863/894).
- Core: `core/` is pure JVM, so lint does not see it. It now compiles with `-Xjdk-release=8` and a Java 8 bytecode target; a probe calling `exceptionallyCompose` failed to compile.
- Fix: `recoverWithFuture` in `core/FutureRecovery.kt` (handle + thenCompose) replaces the four calls with the same fallback semantics. `FutureRecoveryTest` covers pass-through, recovery, upstream failure, and failing fallback (4/4 pass).
- Commits: 5a42cbd (fix), 5e64da7 (guard).
- `make test`: exit 0, no `--- FAIL` lines; final line `?   	github.com/ubunatic/smarthome/scripts/canary_discover	[no test files]`.
- Device (MUN5T19509000138, API 29): after `make install`, `monkey` launch, the app stays alive (PID 25721 after 10 s) and the crash buffer has no FATAL after the start time (last FATAL 22:45:35, from the old APK). Screenshot: /tmp/069-app.png.
- **Still open:** the status card stays empty. The refresh runs, but the phone cannot reach `fritz.box:49000` (TCP connect timeout after 10 s per attempt, MAC then IP fallback, error shown). Phone ping to 198.18.0.1 works; the phone is on 198.18.0.2. The acceptance line "shows status" needs a reachable FRITZ!Box from the phone's network.
