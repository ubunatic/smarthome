# Android App: Compatibility, Setup and Pitfalls

Durable notes for the Android app (`app/`) and its shared Kotlin library (`core/`).
Release signing and debug/release side-by-side builds: [Release.md](Release.md).
Wire protocol: [WebOsProtocol.md](WebOsProtocol.md).

## API level compatibility

- `minSdk` is 26 (Android 8.0). The owner's phone runs Android 10 (API 29).
- Android's Java runtime is not a full JDK. Java 9+ APIs exist only from the API
  level that added them. Example: `CompletableFuture.exceptionallyCompose`
  (Java 12) exists only from API 33; calling it crashed the app on start (069).
- Guards (069):
  - `make lint` runs `:app:lintDebug` with `NewApi` as an error; `make check`
    depends on it.
  - `core/` is plain JVM, so lint does not see it. It compiles with
    `-Xjdk-release=8` (Java 8 bytecode), so newer JDK APIs fail at compile time.
- For future-style error recovery, use `recoverWithFuture` in
  `core/.../FutureRecovery.kt` (`handle` + `thenCompose`).
- Kotlin stdlib calls such as `isBlank()` or `lines()` are safe; they are not
  the Java methods of the same name.
- Lint needs the Android SDK and JDK 17 (`make setup-android-sdk`,
  `make setup-java`), so `make check` now needs them too.

## First-time device setup

No device identifiers ship in code (064). A fresh install, including the debug
app `com.ubunatic.smarthome.app.debug`, starts empty:

1. **TV MACs**: run discovery with the TV fully on (standby TVs do not answer
   SSDP), or import them by scanning a TV QR share from another device.
   The URI and JSON share forms carry both wired and Wi-Fi MAC; the compact
   `tv1:` form only the primary one.
   CLI: `smarthome tv discover`, or `smarthome tv config --mac <mac>`.
   Without a MAC, Turn On and `smarthome tv on` stop with a hint.
2. **TV pairing**: each app id is its own webOS client with its own client key.
   QR sharing copies host and MACs, not the pairing. On first connect the TV
   shows an "allow this device" prompt; accept it with the remote.
3. **FRITZ!Box**: import the account by QR. The PC device for parental control
   has no built-in default any more; see ticket 072.

## Network pitfall

The phone must be on the same LAN as the TV and the FRITZ!Box. On a guest
network or a repeater with its own subnet (seen: `198.18.0.x`), TR-064 on
`fritz.box:49000` times out and the TV cannot be reached, which looks like an
app bug. Check the phone's Wi-Fi first (2026-11-01, during 069).

## Crash diagnosis

```
adb -s <serial> logcat -d -b crash
```

Compare crash timestamps with the install time; old FATALs stay in the buffer.
