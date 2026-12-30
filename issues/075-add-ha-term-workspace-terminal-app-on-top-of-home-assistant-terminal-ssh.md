# 075 — Add ha-term: workspace terminal app on top of Home Assistant Terminal & SSH

**Status**: In Progress
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: 074

---

## 1. Problem & Motivation
The official Terminal & SSH app has no login shell option, a Zsh prompt that
prints as raw escape codes, and a slow web terminal for full-screen programs.

## 2. Technical Specification / Findings
- `ha-term/` builds on `ghcr.io/home-assistant/app-ssh:10.6.0` and overrides
  three files: the ttyd service, `sshd_config` and `homeassistant.profile`.
- Zsh reads `/etc/profile`, so it received the Bash `PS1`.
- Headless Chromium, full-screen animation: WebGL 10% busy at 60 fps, DOM
  renderer 75% at 34 fps. Screen reader mode made no measurable difference.
- Not measured: the Pi's CPU load, tmux, the Home Assistant ingress proxy and
  other browsers.

## 3. Implementation & Verification Plan
- [x] App, `shell` and `screen_reader` options, web font, Waypipe
- [x] `make test-term` passes for Zsh and Bash (amd64)
- [x] Image build and use on the Pi (arm64): 0.1.0 and 0.2.0, login over SSH
- [x] 0.2.0 builds in Loom Doom 0.4.0; the game starts on the Pi over SSH
- [ ] Use the sidebar (ingress) terminal and Waypipe on the Pi
- [ ] Doom speed and controls on the real setup (see 076)
- [ ] Upstream pull request for the Zsh prompt
