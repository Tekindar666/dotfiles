#!/usr/bin/env bash
set -euo pipefail

# A fresh Homebrew install is not on PATH yet in this process.
mise_bin="$(command -v mise || true)"
for candidate in /opt/homebrew/bin/mise /usr/local/bin/mise; do
    [[ -z "$mise_bin" && -x "$candidate" ]] && mise_bin="$candidate"
done

if [[ -z "$mise_bin" ]]; then
    printf 'mise is not installed; skipping runtime installs. Install it, then run: mise install\n'
    exit 0
fi

# Run from HOME so only the global config is installed, not a project mise.toml.
cd "$HOME"

if [[ "$DRY_RUN" == 1 ]]; then
    printf 'would run: %s install\n' "$mise_bin"
    exit 0
fi

printf 'Installing mise runtimes...\n'
"$mise_bin" install
