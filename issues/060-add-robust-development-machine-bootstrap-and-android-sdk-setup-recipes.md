# 060 — Add robust development machine bootstrap and Android SDK setup recipes

**Status**: Closed — dev machine bootstrap and doctor recipes verified
**Closed-By**: agy:flash38:low, session 4e210442-a892-4b6e-8aff-620e18baa979
**Priority**: P2 (Medium)
**Severity**: Normal
**Category**: Tooling / Developer Experience
**Related**: [002-phase-1-turn-off-example-tv-lg-webos-tv.md](002-phase-1-turn-off-example-tv-lg-webos-tv.md)

---

## 1. Problem & Motivation

Setting up a second development machine to work on the Android mobile app and Go companion CLI requires specific toolchains (JDK 17, Android SDK commandline-tools, platform-tools/adb, platform `android-34`, build-tools `34.0.0`, and `local.properties`). Currently, `Makefile` has individual partial targets (`setup`, `setup-java`, `setup-android-sdk`), but:
- `local.properties` is not automatically initialized pointing to the installed `ANDROID_SDK_ROOT` (`sdk.dir=...`), causing Gradle builds to fail on fresh checkouts unless manually authored.
- The `setup` target only prints Fedora/DNF packages (`sudo dnf install -y ...`), offering no hint or recipe for Debian/Ubuntu (`apt`) or Arch-based distributions.
- There is no single target (e.g. `make setup-dev` or `make doctor`) to verify whether all required dependencies (Java 17, Android SDK, adb, Go) are present and working end-to-end, or to guide the developer through bootstrapping a pristine machine.

## 2. Technical Specification

1. **Automatic `local.properties` generation**: Ensure `setup-android-sdk` or a dedicated setup target creates `local.properties` with `sdk.dir=$(ANDROID_SDK_ROOT)` if it does not already exist.
2. **Comprehensive dependency install recipe**:
   - Provide clear system package install hints across common package managers (DNF, APT, Pacman) for system tools (`adb`, `unzip`, `curl`).
   - Retain user-space zero-sudo fallbacks (`setup-java` and `setup-android-sdk`) so machines without root can build and test.
3. **Environment verification target (`doctor` / `check-dev`)**:
   - Verify `java` version (17+ required), `javac`, `go`, `adb`, `ANDROID_SDK_ROOT`, and presence of required build-tools/platforms.
   - Report missing components clearly with actionable instructions to resolve them.
4. **Documentation**: Document the 2nd machine bootstrap flow in `docs/` or `README.md`.

## 3. Implementation & Verification Plan

- [x] Audit existing `setup`, `setup-java`, and `setup-android-sdk` targets in `Makefile`.
- [x] Add `local.properties` generation when missing so Gradle picks up the Android SDK out of the box (`setup-local-properties`).
- [x] Add a `doctor` / `setup-dev` recipe to test end-to-end toolchain readiness (`scripts/check-dev.sh`).
- [x] Update `setup` target / documentation with multi-distro setup instructions (DNF, APT, Pacman).
- [x] Verify clean execution with `make help` and test dry-run / doctor checks.

---

**Goal**:
`/goal Implement and verify the dev-machine bootstrap and Android SDK recipes in Makefile, or stop and report when blocked on environment requirements.`
