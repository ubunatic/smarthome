#!/usr/bin/env sh
# Based on home-assistant/app-ssh (Apache-2.0); changed: this file is also read
# by Zsh, so the Bash-only lines are guarded.
if [ -n "$BASH_VERSION" ]; then
    export PS1="\[\e[0;32m\][\h \W]\$ \[\e[m\]"
fi
{{ if .supervisor_socket -}}
export SUPERVISOR_SOCKET={{ .supervisor_socket }}
{{ end -}}
{{ if .supervisor_token -}}
export SUPERVISOR_TOKEN={{ .supervisor_token }}
{{ end }}
ha banner
if [ -n "$BASH_VERSION" ]; then
    # shellcheck disable=SC1090
    source <(ha completion bash)
fi
