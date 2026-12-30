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
- [ ] Image build and use on the Pi (arm64)
- [ ] Doom speed on the real setup
- [ ] Upstream pull request for the Zsh prompt
