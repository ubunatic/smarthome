# 067 — Add debug badge to the debug app launcher icon

**Status**: Closed — Done in 904811b. Debug-only adaptive icon (app/src/debug/res: drawable/ic_launcher_debug_foreground.xml, mipmap-anydpi-v26/ic_launcher.xml and ic_launcher_round.xml) shows an amber DEV disc. Evidence: on MUN5T19509000138 App-Info shows 'Smarthome (dev)' with the badge and 'smarthome' (release) unchanged (/tmp/067-debug-appinfo.png, /tmp/067-release-appinfo.png). Debug APK contains the badge resources. Release: packageReleaseResources UP-TO-DATE, merged ic_launcher.xml references only ic_launcher_foreground, no debug refs. make install ok, make test exit 0 (/tmp/067-make-test.log).
**Closed-By**: claude:haiku:med, session dev067
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: UI / Developer Experience
**Related**: [066-separate-debug-signing-from-release-signing-so-make-install-works-without-the-release-keystore.md](066-separate-debug-signing-from-release-signing-so-make-install-works-without-the-release-keystore.md)

---

## 1. Problem & Motivation

Since 066 the debug build (`com.ubunatic.smarthome.app.debug`, label "Smarthome (dev)") installs side
by side with the release app. Both show the same launcher icon, and the label is often truncated on
the home screen, so the two apps are hard to tell apart.

## 2. Specification

- Debug builds show a visible "debug" (or "DEV") badge/ribbon on the launcher icon; release icon unchanged.
- Implement as debug source-set resources (`app/src/debug/res/mipmap-*`, incl. the adaptive icon in
  `mipmap-anydpi-v26`), e.g. a badge foreground layer or overlay drawable; no build plugin dependency.
- Icon is referenced as `@mipmap/ic_launcher` in `app/src/main/AndroidManifest.xml` (also check `roundIcon`).

## 3. Acceptance

- `make install`: the debug app on the phone shows the badged icon; the release app's icon is unchanged.
- Release APK resources contain no badge (debug-only source set).

/goal Give the debug app a clearly badged launcher icon via debug-only resources, verified on the
device next to the release app, or stop and report when blocked on a user decision or denied permission.
