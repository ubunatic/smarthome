# Layers on top of the official app. To update, change the tag and then
# compare the files under rootfs/ with the new upstream versions.
FROM ghcr.io/home-assistant/app-ssh:10.6.0

RUN apk add --no-cache \
        font-jetbrains-mono-nerd \
        foot \
        ncurses-terminfo \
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

# Zsh would offer its setup wizard if there is no ~/.zshrc.
RUN ln -s /data/.zshrc /root/.zshrc \
    && /usr/share/ha-term/build-index.sh

LABEL \
    org.opencontainers.image.title="Home Assistant App: Workspace Terminal" \
    org.opencontainers.image.source="https://codeberg.org/ubunatic/smarthome" \
    org.opencontainers.image.licenses="AGPL-3.0-or-later AND Apache-2.0"
