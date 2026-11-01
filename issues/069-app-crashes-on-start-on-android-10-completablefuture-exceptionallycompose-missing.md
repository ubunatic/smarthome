# 069 — App crashes on start on Android 10: CompletableFuture.exceptionallyCompose missing

**Status**: Open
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
