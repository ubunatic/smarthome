# 072 — Configure the FRITZ!Box PC device in the app and CLI after removing the built-in entry

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Major
**Category**: Feature / UX
**Related**: 061 (second device), 064 (removed the hardcoded PC MAC/IP)

## Problem

064 removed the built-in PC device (MAC/IP in `internal/webos/config.go` and the Android defaults). Now `smarthome fritzbox --device <pc>` needs the device saved in config, and the app's PC target is blank with no screen to set it, so parental-control actions for the PC fail.

## Goal

/goal Let the owner pick or enter the PC device (name, MAC, IP; ideally chosen from the FRITZ!Box host list) in the app settings and the CLI, persist it, and include it in the FRITZ!Box QR share; stop and report on a design question that needs the owner.

## Acceptance

- App: settings entry for the PC device; picking from the FRITZ!Box host list or manual entry; persisted.
- CLI: a documented way to save the device (e.g. `smarthome fritzbox device set`), and a clear hint when none is configured.
- No real MAC/IP in code or tests (`make secret-scan` working tree clean).
- Verified on the phone: PC budget/status shows after setup.
