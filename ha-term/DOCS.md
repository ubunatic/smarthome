# Workspace Terminal

The official Terminal & SSH app with a few additions: Zsh as login shell, a
Nerd Font in the web terminal, UTF-8 and Waypipe.

## Configuration

- `authorized_keys`: public keys for SSH login.
- `shell`: `zsh` or `bash`.
- `screen_reader`: makes the web terminal readable by screen readers. It is on,
  as in the official app. In a test with Chromium, turning it off made no
  measurable difference in speed.
- `tmux`: wrap the web terminal in a persistent `tmux` session (`homeassistant`).
  Off by default because `tmux` caps fast full-screen output at ~1.3 MB/s on a
  Pi 4. Turn it on if you want sessions to survive browser reloads, or run
  `tmux` manually inside the shell.
- `apks`: more Alpine packages, installed on every start.

Zsh settings of your own go into `~/.zshrc`, which is kept across restarts, as
is the history.

## Loom Doom

Run `loom-doom`. It starts in terminal mode, the only mode that works on Alpine.
The doom1 shareware WAD is downloaded when the image is built.

## SSH and Waypipe

SSH listens on port 2222, so the official app can stay installed.

```sh
ssh -p 2222 root@homeassistant.local
waypipe --no-gpu ssh -p 2222 root@homeassistant.local foot
```

## Differences in access

The app only gets the `share` folder and the default Supervisor role. It can
not read the Home Assistant configuration, backups or certificates.

## Speed of the web terminal

The app ships its own character-only web terminal page built on
`@xterm/xterm` 6.0.0 with an atlas-free 2D `<canvas>` renderer by default
(avoiding WebGL texture-atlas specks on rapid truecolor block updates).
`?rendererType=dom` and `?rendererType=webgl` are available as overrides.
