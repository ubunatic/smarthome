# Layers on top of the official app. To update, change the tag and then
# compare the files under rootfs/ with the new upstream versions.
FROM docker.io/library/golang:1.26-alpine AS doom
ARG LOOM_GAMES_VERSION=v0.4.0
RUN CGO_ENABLED=0 go install "ubunatic.com/loom-games/cmd/loom-doom@${LOOM_GAMES_VERSION}" \
    && /go/bin/loom-doom wad fetch doom1

FROM docker.io/library/node:22-alpine AS web
WORKDIR /web
COPY web/package.json web/build.mjs web/index.html web/main.js web/canvas-renderer.js ./
RUN npm install --no-audit --no-fund && npm run build

FROM ghcr.io/home-assistant/app-ssh:10.6.0

RUN apk add --no-cache \
        font-jetbrains-mono-nerd \
        foot \
        ncurses-terminfo \
        soundfont-timgm \
        ttyd \
        waypipe \
        zsh \
        zsh-autosuggestions \
        zsh-completions \
        zsh-syntax-highlighting \
        zsh-vcs

# musl needs no locale files for UTF-8.
ENV LANG=C.UTF-8

COPY rootfs /
COPY --from=web /web/dist/template.html /usr/share/ha-term/template.html
COPY --from=doom /go/bin/loom-doom /usr/libexec/ha-term/loom-doom
# The shareware WAD, fetched at build time and never stored in this repository.
COPY --from=doom /root/.local/share/games/doom/doom1.wad /usr/share/games/doom/doom1.wad

# Zsh would offer its setup wizard if there is no ~/.zshrc.
RUN ln -s /data/.zshrc /root/.zshrc \
    && /usr/share/ha-term/build-index.sh \
    && /usr/libexec/ha-term/loom-doom completion zsh > /usr/share/zsh/site-functions/_loom-doom

LABEL \
    org.opencontainers.image.title="Home Assistant App: Workspace Terminal" \
    org.opencontainers.image.source="https://codeberg.org/ubunatic/smarthome" \
    org.opencontainers.image.licenses="AGPL-3.0-or-later AND Apache-2.0"
