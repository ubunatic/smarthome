# 047 — Quiet `make install` output and install Go binary

**Status**: Closed
**Priority**: P3 (Low)
**Severity**: Minor
**Category**: Developer Experience / Hygiene
**Related**: [041-unify-go-cli-into-smarthome-companion-app-with-cobra.md](041-unify-go-cli-into-smarthome-companion-app-with-cobra.md)

---

## 1. Problem & Motivation

1. **Noisy output**: Running `make install` currently emits dozens of verbose Gradle task execution lines (`> Task :app:... UP-TO-DATE`), warnings, and problem report URLs that clutter the terminal and consume unnecessary context/token budget for AI agents and developers.
2. **Go binary installation**: Developers and users using the Go companion app (`smarthome`) benefit from having `make install` or `make build` compile and install `smarthome` (e.g. into `$(GOBIN)` / `$(GOPATH)/bin` or local binary) alongside installing the Android APK to connected devices.

## 2. Technical Specification / Findings

1. **Gradle Quiet Output in `make install`**:
   - Add `-q` / `--quiet` or `--console=plain -q` to Gradle invocations in `make install` (or prefix with `@` and concise status echoes: `Building APK...`, `Installed to device SP...`).
2. **Install Go Binary**:
   - Add `go install ./cmd/smarthome` (or `go build -o smarthome ./cmd/smarthome`) to `make install` / `make build-go` target.
3. **Sub-targets**:
   - `install-app`: installs the Android APK quietly.
   - `install-go`: installs the Go binary quietly (`go install ./cmd/smarthome`).
   - `install`: runs both `install-go` and `install-app` with clean, informative one-line summary outputs.

## 3. Implementation & Verification Plan

- [x] Update `Makefile` `install`, `install-app`, and `install-go` recipes with `--quiet` flags and clean status output.
- [x] Test `make install` and verify concise output.
- [x] Run `make check`.
