#!/usr/bin/env bash

set -euo pipefail

if [[ $# -ne 1 ]]; then
    echo "Usage: $0 <macos|arch>" >&2
    exit 1
fi

EXPECTED_PLATFORM="$1"
case "$(uname -s)" in
    Darwin) ACTUAL_PLATFORM="macos" ;;
    Linux) ACTUAL_PLATFORM="arch" ;;
    *)
        echo "Unsupported test platform: $(uname -s)" >&2
        exit 1
        ;;
esac

if [[ "$EXPECTED_PLATFORM" != "$ACTUAL_PLATFORM" ]]; then
    echo "Expected $EXPECTED_PLATFORM but detected $ACTUAL_PLATFORM" >&2
    exit 1
fi

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TEST_HOME="$(mktemp -d)"
trap 'rm -rf "$TEST_HOME"' EXIT
export XDG_CONFIG_HOME="$TEST_HOME/.config"

expect_link() {
    local target="$1"
    local source="$2"
    if [[ ! -L "$target" || "$(readlink "$target")" != "$source" ]]; then
        echo "Invalid link: $target" >&2
        exit 1
    fi
}

expect_missing() {
    local path="$1"
    if [[ -e "$path" || -L "$path" ]]; then
        echo "Unexpected path: $path" >&2
        exit 1
    fi
}

bash -n "$REPO_DIR/install.sh"
for file in \
    "$REPO_DIR/.config/zsh"/*.zsh \
    "$REPO_DIR/.config/zsh/entrypoints"/*.zsh \
    "$REPO_DIR/.config/zsh/platform"/*.zsh; do
    zsh -n "$file"
done

HOME="$TEST_HOME" "$REPO_DIR/install.sh" --skip-packages
HOME="$TEST_HOME" "$REPO_DIR/install.sh" --skip-packages

for source in "$REPO_DIR/.config"/*; do
    case "$(basename "$source")" in
        git | fcitx5) continue ;;
    esac
    expect_link "$TEST_HOME/.config/$(basename "$source")" "$source"
done

expect_link "$TEST_HOME/.zshrc" "$REPO_DIR/.config/zsh/entrypoints/$EXPECTED_PLATFORM.zsh"
expect_link "$TEST_HOME/.gitconfig" "$REPO_DIR/.gitconfig"
expect_link "$TEST_HOME/.config/git/ignore" "$REPO_DIR/.config/git/ignore"
expect_link "$TEST_HOME/.pi/agent/settings.json" "$REPO_DIR/.pi/agent/settings.json"
expect_link "$TEST_HOME/.pi/web-search.json" "$REPO_DIR/.pi/web-search.json"

fcitx_conf="$TEST_HOME/.config/fcitx5/conf"
if [[ "$EXPECTED_PLATFORM" == "macos" ]]; then
    expect_link "$TEST_HOME/Library/Application Support/lazygit/config.yml" "$REPO_DIR/.config/lazygit/config.yml"
    expect_link "$fcitx_conf/webpanel.conf" "$REPO_DIR/.config/fcitx5/conf/webpanel.conf"
    expect_missing "$fcitx_conf/classicui.conf"
    expect_missing "$TEST_HOME/.local/share/fcitx5"
else
    expect_link "$fcitx_conf/classicui.conf" "$REPO_DIR/.config/fcitx5/conf/classicui.conf"
    expect_link "$TEST_HOME/.local/share/fcitx5/themes/nordic" "$REPO_DIR/.local/share/fcitx5/themes/nordic"
    expect_missing "$fcitx_conf/webpanel.conf"
    expect_missing "$TEST_HOME/Library"
fi
# Fcitx writes its own state here, so the folder itself must stay local.
[[ -d "$TEST_HOME/.config/fcitx5" && ! -L "$TEST_HOME/.config/fcitx5" ]] || {
    echo "Fcitx5 config folder should not be a link" >&2
    exit 1
}

if find "$TEST_HOME" -name '*.backup.*' -print -quit | grep -q .; then
    echo "Second install created unexpected backups" >&2
    exit 1
fi

HOME="$TEST_HOME" zsh -fc 'source "$HOME/.zshrc"; [[ "$EDITOR" == "nvim" ]]'

echo "$EXPECTED_PLATFORM install smoke test passed"
