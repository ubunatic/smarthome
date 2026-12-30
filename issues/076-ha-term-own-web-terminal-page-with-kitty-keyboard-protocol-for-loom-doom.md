# 076 — ha-term: own web terminal page with Kitty keyboard protocol for Loom Doom

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Feature
**Related**: 075

---

## 1. Problem & Motivation
Loom Doom should be a smooth demo in the browser terminal. In terminal mode it
needs the Kitty keyboard protocol to see key releases; without it each press is
a 75 ms tap.

## 2. Technical Specification / Findings
- `loom-doom` 0.4.0 is built into `ha-term` 0.2.0; its Loom Doom docs
  (`docs/LoomDoom.md` in `loom-games`) describe the protocol requirement.
- Over SSH without a reply to `CSI ? u` it prints "Terminal not supported over
  SSH". Seen on the Pi in a detached tmux session.
- Unverified: whether the xterm.js in ttyd 1.7.7 lacks the protocol, which
  xterm.js version adds it, and whether tmux passes it through.
- Short run on the Pi, title screen, no browser attached: the game used 29% of
  total CPU. Not a measure of speed in play.
- Unverified: capture mode over Waypipe on the Alpine build.

## 3. Implementation & Verification Plan
- [ ] Confirm keys and frame rate in the current sidebar terminal
- [ ] Check xterm.js and tmux support for the protocol
- [ ] If supported: ship our own web terminal page with a current xterm.js
- [ ] Verify held keys and measure the frame rate through HA ingress
