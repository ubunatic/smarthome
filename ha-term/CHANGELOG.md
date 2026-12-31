# Changelog

## 0.4.1

- Added an atlas-free 2D `<canvas>` character-grid renderer as the default
  (avoiding `@xterm/addon-webgl`'s truecolor texture-atlas specks in both
  `half` and `six` modes at 1080p+). `?rendererType=dom` and
  `?rendererType=webgl` remain available.

## 0.4.0

- Replaced `ttyd`'s bundled older web terminal page with our own character-only
  page using `@xterm/xterm` 6.0.0, `@xterm/addon-webgl` 0.19.0, `FitAddon` and
  `Unicode11Addon`, with flow control and automatic DOM fallback. Fixes status
  bar glyph corruption in WebGL and renders `--render-mode half` cleanly at
  35 fps. (Supports `?rendererType=dom` for speck-free `--render-mode six`.)

## 0.3.0

- The web terminal no longer wraps sessions in `tmux` by default, removing its
  ~1.3 MB/s output ceiling on the Pi 4 (up to 5× faster for Loom Doom at
  160×50). Set `tmux: true` to restore persistent sessions across reloads.

## 0.2.0

- Loom Doom 0.4.0 is built in, with the doom1 shareware WAD, a SoundFont and
  Zsh completion. Run `loom-doom`.

## 0.1.0

- First version, on top of Terminal & SSH 10.6.0: `shell` option, Zsh setup,
  Nerd Font in the web terminal, UTF-8, Waypipe, `screen_reader` option.
- Fixes the unreadable Zsh prompt of the official app, which exports a
  Bash-style `PS1`.
