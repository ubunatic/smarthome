#!/usr/bin/with-contenv bashio
# shellcheck shell=bash
# ==============================================================================
# Login shell and runtime directory
# ==============================================================================
shell="/bin/$(bashio::config 'shell')"
test -x "${shell}" || bashio::exit.nok "Unknown shell: ${shell}"
sed -i "s|^\(root:.*:\)[^:]*$|\1${shell}|" /etc/passwd

mkdir -p /run/user/0
chmod 700 /run/user/0

touch /data/.zshrc /data/.zsh_history
chmod 600 /data/.zshrc /data/.zsh_history
