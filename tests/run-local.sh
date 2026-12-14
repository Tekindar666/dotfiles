#!/usr/bin/env bash

set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_DIR"

step() { printf '\n== %s\n' "$1"; }

step "Go checks"
(
    cd tui
    unformatted="$(gofmt -l .)"
    if [[ -n "$unformatted" ]]; then
        printf 'gofmt needed:\n%s\n' "$unformatted" >&2
        exit 1
    fi
    go vet ./...
    go test ./...
)

step "Sandbox tests"
bash -n install.sh
node --test tests/sandbox-*.test.mjs

step "Bootstrap smoke test"
tests/bootstrap-smoke.sh

step "Rime step test"
tests/rime-step.sh

case "$(uname -s)" in
    Darwin)
        step "macOS install smoke test"
        tests/install-smoke.sh macos
        ;;
    Linux)
        step "Arch install smoke test"
        tests/install-smoke.sh arch
        exit 0
        ;;
esac

step "Arch install smoke test (Docker)"
if ! docker info &>/dev/null; then
    printf 'Skipped: Docker is not running.\n'
    exit 0
fi
# archlinux:latest is amd64-only; Apple Silicon runs it under emulation.
docker run --rm --platform linux/amd64 \
    --volume "$REPO_DIR:/workspace:ro" \
    archlinux:latest \
    bash -c '
        set -euo pipefail
        pacman -Syu --needed --noconfirm git go tmux zsh >/dev/null
        mkdir /tmp/dotfiles
        cd /workspace
        # Copy tracked and new files only, so ignored local state (Pi auth, tmux plugins) stays out.
        git -c safe.directory=/workspace ls-files -z --cached --others --exclude-standard \
            | xargs -0 cp --parents -P -t /tmp/dotfiles
        cd /tmp/dotfiles
        tests/install-smoke.sh arch
    '
