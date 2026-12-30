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
- The owner played over Waypipe and found it very fluent (2026-12-30), so the
  Pi, the engine and the network can deliver smooth play when frames go out as
  pictures.

Measured on the Pi 4, 2026-12-30, terminal mode, truecolor, player turning
(`loom-doom --debug` readout, one short run each):

| Terminal | Render | tmux, detached | Direct SSH |
|---|---|---|---|
| 100x30 | six | 33 fps | 35 fps |
| 100x30 | half | 34 fps | 35 fps, one reading of 20 |
| 160x50 | six | 12 fps | 5 to 19 fps, falling |
| 160x50 | half | 10 fps | not measured |
| 220x65 | six / half | 6.5 / 6 fps | not measured |

Output stayed near 3 MB/s in tmux and 2.5 MB/s over SSH at 160x50, about
250 KB per frame. The tmux server used up to about one core, but direct SSH was
not clearly faster, so tmux is not shown to be the limit. Not measured: the
browser terminal, Waypipe frame rate, 256-colour output.

## 3. Implementation & Verification Plan
- [ ] Confirm keys and frame rate in the current sidebar terminal
- [ ] Check xterm.js and tmux support for the protocol
- [ ] If supported: ship our own web terminal page with a current xterm.js
- [ ] Verify held keys and measure the frame rate through HA ingress
