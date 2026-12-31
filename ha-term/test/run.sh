#!/bin/sh
# Builds the image, runs it next to a fake Supervisor and checks SSH and the
# web terminal. With "keep" the containers stay up for manual tests.
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
net=ha-term-test
cleanup() {
    docker rm -f ha-term-app ha-term-supervisor > /dev/null 2>&1 || true
    docker network rm "$net" > /dev/null 2>&1 || true
    rm -rf "$tmp"
}
cleanup
mkdir -p "$tmp/data"
trap cleanup EXIT

docker build -q -t ha-term:test . > /dev/null
ssh-keygen -q -t ed25519 -N '' -f "$tmp/key"
printf '{"authorized_keys":["%s"],"password":"","apks":[],"server":{"tcp_forwarding":false},"shell":"%s","screen_reader":%s,"tmux":%s}' \
    "$(cat "$tmp/key.pub")" "${TERM_SHELL:-zsh}" "${SCREEN_READER:-true}" "${TERM_TMUX:-false}" > "$tmp/data/options.json"

docker network create "$net" > /dev/null
docker run -d --name ha-term-supervisor --network "$net" --network-alias supervisor \
    -e OPTIONS=/data/options.json -v "$tmp/data:/data:ro,Z" -v "$PWD/test:/test:ro,z" \
    docker.io/library/python:3.14-alpine python -I /test/supervisor.py > /dev/null
docker run -d --name ha-term-app --network "$net" -e SUPERVISOR_TOKEN=test \
    -v "$tmp/data:/data:Z" -p 127.0.0.1:2222:22 -p 127.0.0.1:8099:8099 ha-term:test > /dev/null

run() {
    timeout 30 ssh -n -i "$tmp/key" -p 2222 -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null \
        -o LogLevel=ERROR -o BatchMode=yes root@127.0.0.1 "$@"
}
for _ in $(seq 30); do
    run true 2> /dev/null && break
    sleep 1
done

if test "${1:-}" = debug; then
    trap - EXIT
    echo "$tmp"
    exit
fi
want=${TERM_SHELL:-zsh}
test "$(run 'echo $0')" = "$want" -o "$(run 'echo $SHELL')" = "/bin/$want"
test "$(run 'echo $LANG $XDG_RUNTIME_DIR')" = "C.UTF-8 /run/user/0"
if test "$want" = zsh; then
    run "zsh -ic 'autoload +X vcs_info compinit'"
    # The official app's Bash prompt must not reach Zsh.
    test "$(run "zsh -lic 'print -r -- \$PROMPT \$PS1'" | grep -cF '\[')" = 0
fi
test -z "$(run "$want -lic true" 2>&1 | grep -iv 'banner\|^ha' | grep -i 'error\|not found\|bad ' || true)"
run 'loom-doom wad list' | grep -F /usr/share/games/doom/doom1.wad > /dev/null
run 'loom-doom --help' > /dev/null
curl -sf http://127.0.0.1:8099/ | grep -c 'Workspace Mono' > /dev/null
if test "${TERM_TMUX:-false}" = true; then
    run 'ps -o args= | grep -q "[t]tyd .* tmux -u new"'
else
    run '! ps -o args= | grep -q "[t]tyd .* tmux -u new"'
fi
if command -v waypipe > /dev/null; then
    test -n "$(timeout 30 waypipe --no-gpu ssh -i "$tmp/key" -p 2222 -o StrictHostKeyChecking=no \
        -o UserKnownHostsFile=/dev/null -o LogLevel=ERROR root@127.0.0.1 printenv WAYLAND_DISPLAY)"
fi
echo "ha-term: all checks passed ($want)"

if test "${1:-}" = keep; then
    trap - EXIT
    echo "Running. Data: $tmp"
fi
