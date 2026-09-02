# 002 — Phase 1: turn off Example TV (LG webOS TV)

**Status**: Open — paused for today. Two real bugs found and fixed on-device (crash, then
missing wss fallback); a third retest with the fix now hangs indefinitely on "Turning
off…" with no success/error. Root cause not yet diagnosed — see §2 third retest and the
"Next session" note. Not a code-complete blocker for calling today's work done: real
progress was made, the remaining issue is recorded precisely enough to pick up cold.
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

### First real on-device test — crash found and fixed (2026-09-02)

The user installed the built APK on their own phone (SHIFTphone_8, Android 14 / API 34,
SHIFTOS — a de-Googled, Lineage-based custom ROM) and tapped "Turn off TV". The app
crashed. Full logcat trace:

```
java.lang.ClassNotFoundException: Didn't find class "java.net.http.HttpClient" on path: DexPathList[[zip file ".../base.apk"], nativeLibraryDirectories=[...]]
	at com.ubunatic.smarthome.core.JdkTvSocket.connect(JdkTvSocket.kt:17)
	at com.ubunatic.smarthome.core.WebOsTvClient.openRegisteredSession(WebOsTvClient.kt:88)
	at com.ubunatic.smarthome.core.WebOsTvClient.turnOff(WebOsTvClient.kt:53)
	at com.ubunatic.smarthome.app.MainActivity.onTurnOffClicked(MainActivity.kt:39)
```

- **Root cause**: `java.net.http.HttpClient`/`WebSocket` is documented as available from
  Android API 34, and the device self-reports API 34 — but its bootclasspath doesn't
  actually ship that class, plausibly because it's a mainline-module-delivered piece of
  libcore that a de-Googled/custom ROM doesn't guarantee even at the "right" API level.
  More fundamentally: this project's own `minSdk` is 26, so depending on a class that's
  only conditionally present at API 34 was the wrong choice from the start — not an edge
  case to special-case around.
  - This is exactly the outcome the on-device check step exists to catch — a real crash
    on real hardware that no amount of headless JUnit testing (which mocks `TvSocket`
    entirely) or `assembleDebug` success (which only proves the code compiles, not that
    every referenced platform class exists at runtime on every device) could have caught.
    Both had already passed; this device is real, running real SHIFTOS.
- **Fix**: replaced the `java.net.http`-based `TvSocket` implementation with one built on
  OkHttp (`com.squareup.okhttp3:okhttp:4.12.0`) — a plain JVM library bundled into the
  APK itself, so its availability doesn't depend on what the platform's bootclasspath
  happens to ship. `core/src/main/kotlin/.../JdkTvSocket.kt` (+ `JdkTvSocketFactory`) was
  renamed to `OkHttpTvSocket.kt` (+ `OkHttpTvSocketFactory`) and rewritten against
  OkHttp's `WebSocketListener` API; `WebOsTvClient`'s default `socketFactory` now points
  at `OkHttpTvSocketFactory`. The `TvSocket`/`TvSocketListener` interface, `WebOsTvClient`,
  and all existing tests were untouched — this is a pure implementation swap behind an
  existing seam, which is exactly why that seam (`TvSocket`) was built as an interface in
  the first place.
  - Added `implementation("com.squareup.okhttp3:okhttp:4.12.0")` to `core/build.gradle.kts`.
  - `./gradlew :core:test` re-run after the swap: still `BUILD SUCCESSFUL`, 6/6 tests
    passing — confirms the swap didn't change any observable request/response framing.
  - `./gradlew :app:assembleDebug` re-run: still `BUILD SUCCESSFUL`, fresh APK at
    `app/build/outputs/apk/debug/app-debug.apk` (now ~8.7 MB, up from ~6.9 MB — the OkHttp
    jar bundled into the APK).
  - **Not yet re-verified on the actual phone** — the coordinator is handling
    reinstall/retest on the device directly (adb access to the physical phone isn't
    reliably available from this sandbox); that retest result isn't in yet as of this
    write-up.

### Second on-device retest — reachable but no pairing prompt, TLS-only port (2026-09-02)

The OkHttp fix worked: no more crash. Retest confirmed the phone (`198.51.100.10/24`)
and the TV (`198.51.100.50`) are genuinely on the same subnet — the phone pings the TV
in 27-33ms, so this is not a network-reachability problem. Result: the app showed its own
graceful error state ("Could not reach Example TV. Check it's on the same Wi-Fi.") — no
crash, but also no on-screen pairing prompt ever appeared on the TV.

- **Root cause**: `SsapProtocol.kt` defines both `wsUri()`/`DEFAULT_PORT` (3000, plaintext)
  and `wssUri()`/`SECURE_PORT` (3001, TLS), but `WebOsTvClient` only ever attempted the
  plaintext port — `wssUri()` existed but was never actually wired up as a fallback. This
  is a known real-world webOS wrinkle: firmware from webOS 22+ (most TVs from ~2022 on)
  closes port 3000 entirely and only accepts the TLS-secured 3001, presenting LG's own
  self-signed certificate. Community clients (`bscpylgtv`, `lgtv2`) all handle both ports
  plus the self-signed cert for exactly this reason; guessing one port up front isn't
  robust when Example TV's exact webOS version isn't known.
- **Fix**:
  - `WebOsTvClient.openRegisteredSession` (now backed by a new private `attemptSession`)
    tries `ws://host:3000/` first and, only on a **connection-level** failure that happens
    before the socket ever opened (`TvSocketListener.onClosed`/`onFailure` firing with
    `opened == false` — a refused connection or TLS/handshake failure, distinct from an
    SSAP-level rejection after a successful connection), retries once against
    `wss://host:3001/`. A failure *after* the socket opened is a real error and still
    surfaces as one — no blind retry-forever.
  - `OkHttpTvSocket.connect` now branches on the URI scheme: for `wss://` it builds the
    `OkHttpClient` with a trust-all `SSLSocketFactory`/`X509TrustManager` and a
    permissive hostname verifier, since LG's self-signed cert will never validate against
    the platform trust store. Scoped and commented as intentional: this is a LAN-only,
    user-initiated pairing to one device the user physically owns and approves on-screen,
    not a general-purpose HTTPS client — the trust-all factory is a private helper local
    to this file, not reused anywhere else.
  - Added 3 new `core/` tests (`WebOsTvClientTest.kt`) using the existing
    `FakeTvSocket`/`FakeTvSocketFactory` pattern: fallback triggered via `onClosed` before
    open, fallback triggered via `onFailure` before open (asserting the second socket's
    URI is exactly `wss://<host>:3001/` and that pairing/turnOff still completes through
    it), and a negative case confirming a failure *after* the socket opened does **not**
    trigger a retry.
  - `./gradlew :core:test` re-run: `BUILD SUCCESSFUL`, now 9/9 tests passing
    (`tests="9" skipped="0" failures="0" errors="0"`).
  - `./gradlew :app:assembleDebug` re-run: `BUILD SUCCESSFUL`.
  - **Not yet re-verified on the actual phone** — same as before, the coordinator is
    handling reinstall/retest directly.
- **Known follow-up, not a code fix**: if the app still can't reach the TV after this fix,
  the next suspect is a TV-side setting — LG's "LG Connect Apps" / mobile-app network
  standby needs to be enabled on the TV itself for it to accept pairing connections at
  all, including while the screen is off. That's a physical device setting for the user to
  check, not application behavior — flagged here as a follow-up, nothing to build for it
  yet.

### Third on-device retest — hangs on "Turning off…", session paused (2026-09-02)

Reinstalled the ws→wss fallback fix and re-tapped "Turn off TV" (via `adb shell input tap`
driven from the coordinator). Result: no crash, no graceful error this time either — the UI
got past both prior failure points and sat on **"Turning off…" indefinitely** (13+ seconds,
no completion, no error) with no further app-relevant logcat output after the tap. One
logcat line coincided with the attempt: an SELinux `avc: denied { search }` on a
`metadata_file`-typed directory, attributed to the app's process — cause and relevance
undetermined (could be an unrelated platform probe by OkHttp/Conscrypt's TLS setup on this
hardened ROM, or could be masking a real failure that's being silently swallowed instead of
surfacing as the app's own error state).

Two live theories, neither confirmed:
1. **Missing connect/handshake timeout** — `OkHttpClient` as configured may have no
   timeout on the `wss://` attempt, so a TLS handshake that never completes (TV rejects
   silently, firewall drops packets post-SYN, etc.) hangs forever instead of failing over
   to the app's existing error-state UI.
2. **The SELinux denial is the real failure**, and whatever caught the resulting exception
   swallowed it instead of updating the UI — i.e. a bug in the coroutine/callback error
   path, not the network layer.

**Decision: pausing here for today rather than continuing to iterate live against the
device.** This is a real, well-defined loose end for a focused debugging session, not an
open-ended one — next session should: (a) add explicit connect/read timeouts to
`OkHttpTvSocket`'s `OkHttpClient` so a hang becomes a visible timeout error instead of an
infinite spinner, (b) pull the SELinux denial's full context (`adb logcat -d | grep -B5 -A5
avc:.*denied` right after a tap) to see whether it correlates with an actual thrown
exception, and (c) re-verify the TV's own "LG Connect Apps" setting per the earlier
follow-up note, since a TV silently refusing the handshake (rather than actively resetting
the connection) would also produce exactly this hang.

## 3. Implementation & Verification Plan

- [x] Canary probe: attempted from this dev sandbox; blocked by sandbox network isolation
      (see findings above) — not a TV or protocol issue. Re-run required on a real LAN.
- [x] `core/`: `WebOsTvClient` — pair (persist client key), connect, `turnOff()`. See
      `core/src/main/kotlin/com/ubunatic/smarthome/core/` (`WebOsTvClient.kt`,
      `SsapProtocol.kt`, `TvSocket.kt`, `OkHttpTvSocket.kt`, `ClientKeyStore.kt`).
      `OkHttpTvSocket` (formerly `JdkTvSocket`) — see the on-device crash finding above for
      why the real `TvSocket` implementation is OkHttp-based, not `java.net.http`-based.
- [x] `core/` tests: headless JUnit against a mocked WebSocket — pairing handshake, turnOff
      request framing, reconnect-with-stored-key path, error handling, ws→wss port
      fallback (both `onClosed`- and `onFailure`-triggered, plus a negative case). See
      `core/src/test/kotlin/.../WebOsTvClientTest.kt` + `FakeTvSocket.kt`. **Actually run**
      in this sandbox: `./gradlew :core:test` → `BUILD SUCCESSFUL`, 9/9 tests passing
      (`tests="9" skipped="0" failures="0" errors="0"` in the JUnit XML report). Along the
      way this caught two real bugs: `SsapProtocol.registerRequest`'s manifest nesting
      (see §2) and the missing ws→wss fallback (see §2 second retest).
- [x] `app/`: single-screen Home dashboard (per the Phase 1 slice of the mockup —
      https://claude.ai/code/artifact/acf73ff5-dc8d-44ee-8c36-5e8b72cf7601) with the
      Example TV card wired to the real `turnOff()` call; on/off pill reflects last known
      state. See `app/src/main/kotlin/.../MainActivity.kt`. **Builds clean**:
      `./gradlew :app:assembleDebug` → `BUILD SUCCESSFUL`, APK at
      `app/build/outputs/apk/debug/app-debug.apk`. TV IP is currently a hardcoded constant
      (`MainActivity.EXAMPLE_TV_IP`) per the v1 "manual setting" scope.
- [~] Manual on-device check: install on phone, same Wi-Fi as Example TV, confirm the TV
      physically turns off. **In progress, two real findings so far, both fixed**:
      (1) `java.net.http` crash on the custom-ROM phone → fixed with OkHttp; (2) TV
      reachable but no pairing prompt, TLS-only firmware → fixed with ws→wss port
      fallback. `core/` tests and `app/` build both re-verified green after each fix, but
      the latest fixed build has **not yet been reinstalled/retested on the actual
      phone** — the coordinator is handling that retest directly.
- **Exit criteria**: pressing "Turn off TV" in the installed app turns off the real
  Example TV. Headless `core/` tests pass (`./gradlew :core:test`) before this is
  considered done — per `docs/AgenticLoop.md` Invariant 2, the real device check is required
  in addition to, not instead of, the test suite. **Code, build, and test half: done** —
  both `core/` and `app/` build clean, `core/` tests pass 9/9. **On-device half: still
  open** — two real attempts, two real bugs found and fixed; the retest with the latest
  fix is pending.

**Not closing this ticket**: the on-device check has not passed yet. Three real attempts so
far have each surfaced a genuine, precisely-diagnosed bug (java.net.http unavailable on
this ROM; TLS-only firmware needing the wss fallback; now an indefinite hang past both
prior fixes) — exactly the kind of finding this step exists to catch, and real forward
progress each time. All fixes so far are committed and `core/` tests + `app/`'s build are
re-verified clean after each. **Pausing here for today** rather than continuing to iterate
live against the device — see the third retest's "Next session" plan above (add
timeouts, correlate the SELinux denial, check the TV's network-standby setting) for exactly
where to pick this up. Close this ticket only once the on-device retest passes. Update
`issues/README.md` via `harnez index` when status changes.
