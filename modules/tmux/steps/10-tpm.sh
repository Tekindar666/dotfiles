#!/usr/bin/env bash
set -euo pipefail

tpm="$HOME/.config/tmux/plugins/tpm"

if [[ "$DRY_RUN" == 1 ]]; then
    [[ -d "$tpm" ]] || printf 'would run: git clone https://github.com/tmux-plugins/tpm %s\n' "$tpm"
    printf 'would run: %s/bin/install_plugins\n' "$tpm"
    exit 0
fi

if [[ ! -d "$tpm" ]]; then
    printf 'Installing Tmux Plugin Manager...\n'
    git clone https://github.com/tmux-plugins/tpm "$tpm"
fi
printf 'Installing tmux plugins...\n'
"$tpm/bin/install_plugins"
