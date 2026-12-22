#!/usr/bin/env bash
set -euo pipefail

[[ "$PLATFORM" == arch ]] || exit 0

if ! command -v systemctl &>/dev/null || ! systemctl cat tailscaled.service &>/dev/null; then
    printf 'tailscaled.service not found; skipping\n'
    exit 0
fi

if systemctl is-enabled --quiet tailscaled.service && systemctl is-active --quiet tailscaled.service; then
    printf 'tailscaled is enabled and running\n'
elif [[ "$DRY_RUN" == 1 ]]; then
    printf 'would run: sudo systemctl enable --now tailscaled.service\n'
else
    sudo systemctl enable --now tailscaled.service
    printf 'Run "sudo tailscale up" to log in\n'
fi
