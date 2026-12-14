#!/usr/bin/env bash

set -euo pipefail

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TEST_ROOT="$(mktemp -d)"
trap 'rm -rf "$TEST_ROOT"' EXIT

fail() {
    echo "$1" >&2
    exit 1
}

# macOS ships bash 3.2, so test install.sh with it when available.
BASH_BIN=bash
for candidate in "$HOME/.local/share/bash32/bin/bash" /bin/bash; do
    if [[ -x "$candidate" && "$("$candidate" -c 'echo "${BASH_VERSINFO[0]}.${BASH_VERSINFO[1]}"')" == 3.2 ]]; then
        BASH_BIN="$candidate"
        break
    fi
done
echo "Using $BASH_BIN ($("$BASH_BIN" -c 'echo "$BASH_VERSION"'))"
"$BASH_BIN" -n "$REPO_DIR/install.sh"

# Tests run with a temp HOME; keep Go's caches where they are.
GOMODCACHE="$(go env GOMODCACHE)"
GOCACHE="$(go env GOCACHE)"
GOPATH="$(go env GOPATH)"
export GOMODCACHE GOCACHE GOPATH

dist="$TEST_ROOT/dist"
go -C "$REPO_DIR/tui" build -ldflags "-X main.version=v0.0.0-test" \
    -o "$dist/dotfiles_$(go env GOOS)_$(go env GOARCH)" .
mkdir -p "$TEST_ROOT/empty"

bootstrap() {
    local home="$1" url="$2"
    shift 2
    mkdir -p "$home"
    env -u DOTFILES_DEV HOME="$home" DOTFILES_RELEASE_URL="$url" "$BASH_BIN" "$REPO_DIR/install.sh" "$@"
}

home="$TEST_ROOT/release-home"
[[ "$(bootstrap "$home" "file://$dist" --version)" == v0.0.0-test ]] || fail "release: wrong version"
bin_dir="$home/.local/share/dotfiles/bin"
[[ -x "$bin_dir/dotfiles" ]] || fail "release: binary missing at $bin_dir/dotfiles"
[[ "$(ls -A "$bin_dir")" == dotfiles ]] || fail "release: leftover files in $bin_dir"
bootstrap "$home" "file://$dist" plan --skip-packages --modules all --home "$TEST_ROOT/target" >/dev/null

home="$TEST_ROOT/fallback-home"
[[ "$(bootstrap "$home" "file://$TEST_ROOT/empty" --version 2>/dev/null | tail -n 1)" == dev ]] ||
    fail "fallback: expected the Go build"
[[ -z "$(ls -A "$home/.local/share/dotfiles/bin")" ]] || fail "fallback: leftover download"

# Only the tools install.sh needs before it runs the binary, so `go` is not found.
no_go="$TEST_ROOT/no-go-bin"
mkdir -p "$no_go"
for tool in env uname dirname mktemp mkdir curl chmod mv rm; do
    ln -s "$(command -v "$tool")" "$no_go/$tool"
done
home="$TEST_ROOT/no-go-home"
if output="$(PATH="$no_go" bootstrap "$home" "file://$TEST_ROOT/empty" --version 2>&1)"; then
    fail "no Go: expected a failure"
fi
[[ "$output" == *"No release found"*"Go is not installed"* ]] || fail "no Go: unexpected output: $output"

echo "bootstrap smoke test passed"
