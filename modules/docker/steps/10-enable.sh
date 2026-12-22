#!/usr/bin/env bash
set -euo pipefail

[[ "$PLATFORM" == arch ]] || exit 0

if ! command -v systemctl &>/dev/null || ! systemctl cat docker.service &>/dev/null; then
    printf 'docker.service not found; skipping\n'
    exit 0
fi

run() {
    if [[ "$DRY_RUN" == 1 ]]; then
        printf 'would run:'
        printf ' %q' "$@"
        printf '\n'
    else
        "$@"
    fi
}

if systemctl is-enabled --quiet docker.service && systemctl is-active --quiet docker.service; then
    printf 'docker.service is enabled and running\n'
else
    run sudo systemctl enable --now docker.service
fi

if id -nG "$USER" | tr ' ' '\n' | grep -qx docker; then
    printf '%s is in the docker group\n' "$USER"
else
    run sudo usermod -aG docker "$USER"
    [[ "$DRY_RUN" == 1 ]] || printf 'Log out and back in for the docker group to apply\n'
fi
