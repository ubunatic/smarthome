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

Later on 2026-12-30, the owner tested `waypipe -> tmux -> loom-doom` and found
it slow too (unlike direct `waypipe -> loom-doom`, which was fast). Controlled
fast-draining PTY benchmark on the Pi 4 (`--render-mode six --color truecolor`,
no browser, no network, isolated `tmux -L bench`):

| Terminal | Direct PTY | `tmux` | Speedup without tmux |
|---|---:|---:|---:|
| 100x30 | 2.56 MB/s | 1.20 MB/s | 2.1× |
| 160x50 | 6.71 MB/s | 1.33 MB/s | 5.0× |

`tmux` hits a ~1.2–1.3 MB/s ceiling independent of grid size, whereas direct
output scales linearly with cell count. (`ha-term` 0.3.0 makes `tmux` optional
and defaults it to `false`.)

Local Chromium mid-movement captures (2026-12-31, direct `:8099`):
- `ttyd 1.7.7` old WebGL + `six`: corrupted viewport blocks and plain ASCII
  status line (`HP 100%...`) turned into block glyphs.
- `ha-term 0.4.0` (`@xterm/xterm 6.0.0` + `@xterm/addon-webgl 0.19.0`) + `half`
  at 35 fps: clean.
- `ha-term 0.4.0` WebGL + `six` at 35 fps: status line clean, but still shows
  scattered stale/wrong specks and a horizontal mid-frame tear.
- `ha-term 0.4.0` WebGL + `half` at 1920×1080: same scattered specks
  (`@xterm/addon-webgl` texture-atlas exhaustion under rapid truecolor blocks).
- `ha-term 0.4.0` DOM + `half` and `six` at 1920×1080: zero specks.
- `ha-term 0.4.1` atlas-free 2D `<canvas>` renderer at 1920×1080 (`half` and
  `six`, 35 fps): zero specks, zero garbling; `CLIENT_PAUSE`/`CLIENT_RESUME`
  removed after triggering a 15 s `ttyd` idle disconnect under burst output.
- `loom-doom 0.4.0` emits zero `CSI ? 2026` synchronized-output sequences.

## 3. Implementation & Verification Plan
- [x] Confirm `tmux` is a bottleneck in a controlled PTY benchmark
- [x] Make `tmux` optional in `ha-term` (default `false`, v0.3.0)
- [x] Ship our own character-only web terminal page with `@xterm/xterm 6.0.0` (v0.4.0)
- [x] Add atlas-free 2D `<canvas>` renderer as default with `?rendererType=dom|webgl` overrides (v0.4.1)
- [ ] Deploy `ha-term` 0.4.1 and confirm clean output, speed and keys in the HA sidebar
- [ ] Check xterm.js support for the Kitty keyboard protocol
- [ ] Verify held keys and measure the frame rate through HA ingress
- [ ] Consider `CSI ? 2026` synchronized output in `loom-doom` to eliminate mid-frame tearing
