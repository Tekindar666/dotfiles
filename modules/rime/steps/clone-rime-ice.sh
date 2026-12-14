#!/usr/bin/env bash
set -euo pipefail

rime_ice_url="https://github.com/iDvel/rime-ice.git"
rime_dir="${RIME_DIR:-$HOME/.local/share/fcitx5/rime}"

warn() { printf 'warning: %s\n' "$1" >&2; }

if [[ "$PLATFORM" == macos && ! -d "/Library/Input Methods/Fcitx5.app" ]]; then
    printf 'Fcitx5 is not in Homebrew. Download the Rime edition (Fcitx5-Rime.zip) from\n'
    printf 'https://github.com/fcitx-contrib/fcitx5-macos-installer/releases, install it, then rerun.\n'
fi

if [[ -d "$rime_dir/.git" ]]; then
    origin="$(git -C "$rime_dir" remote get-url origin 2>/dev/null || true)"
    if [[ "$origin" != "$rime_ice_url" ]]; then
        warn "$rime_dir is a different Git checkout (${origin:-no origin}); skipping rime-ice."
        exit 0
    fi
    printf 'rime-ice is already installed in %s\n' "$rime_dir"
    printf 'To update: git -C "%s" pull --ff-only, then redeploy Rime.\n' "$rime_dir"
    exit 0
fi

# Never clone over an existing user folder; it may hold the user dictionary.
if [[ -e "$rime_dir" && ( ! -d "$rime_dir" || -n "$(ls -A "$rime_dir")" ) ]]; then
    warn "$rime_dir already has files; skipping rime-ice. Move it aside, then rerun."
    exit 0
fi

if [[ "$DRY_RUN" == 1 ]]; then
    printf 'would run: git clone --depth 1 %s %s\n' "$rime_ice_url" "$rime_dir"
    exit 0
fi

command -v git &>/dev/null || { printf 'git is required to install rime-ice\n' >&2; exit 1; }
mkdir -p "$(dirname "$rime_dir")"
rmdir "$rime_dir" 2>/dev/null || true
git clone --depth 1 "$rime_ice_url" "$rime_dir"
printf 'Installed rime-ice in %s. Redeploy Rime to use it.\n' "$rime_dir"
