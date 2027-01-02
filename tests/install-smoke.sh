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
MODULES="$REPO_DIR/modules"
TEST_ROOT="$(mktemp -d)"
trap 'rm -rf "$TEST_ROOT"' EXIT
TEST_HOME="$TEST_ROOT/home"
DRY_HOME="$TEST_ROOT/dry"
OLD_HOME="$TEST_ROOT/old"
mkdir -p "$TEST_HOME" "$DRY_HOME" "$OLD_HOME"

# HOME stays real so Go keeps its module cache, and DOTFILES_DEV=1 builds tui/ instead of
# downloading a release into the real home; the installer gets --home instead.
command -v go &>/dev/null || { echo "Go is required for the install smoke test" >&2; exit 1; }
# A stub mise keeps the mise step from downloading runtimes into the test home.
STUB_BIN="$TEST_ROOT/stub-bin"
MISE_LOG="$TEST_ROOT/mise.log"
mkdir -p "$STUB_BIN"
printf '#!/usr/bin/env bash\necho "$*" >>"%s"\n' "$MISE_LOG" >"$STUB_BIN/mise"
chmod +x "$STUB_BIN/mise"
install() {
    PATH="$STUB_BIN:$PATH" DOTFILES_DEV=1 "$REPO_DIR/install.sh" apply --skip-packages "$@"
}

fail() {
    echo "$1" >&2
    exit 1
}

expect_link() {
    local target="$1"
    local source="$2"
    if [[ ! -L "$target" || "$(readlink "$target")" != "$source" ]]; then
        fail "Invalid link: $target"
    fi
}

expect_missing() {
    local path="$1"
    if [[ -e "$path" || -L "$path" ]]; then
        fail "Unexpected path: $path"
    fi
}

expect_real_dir() {
    [[ -d "$1" && ! -L "$1" ]] || fail "Expected a real directory: $1"
}

available() {
    local platforms
    platforms="$(grep -E '^platforms *=' "$MODULES/$1/module.toml" || true)"
    [[ -z "$platforms" || "$platforms" == *"\"$EXPECTED_PLATFORM\""* ]]
}

links_files() {
    grep -qE '^link *= *"files"' "$MODULES/$1/module.toml"
}

expect_no_backups() {
    if find "$1" -name '*.backup.*' -print -quit | grep -q .; then
        fail "Unexpected backups in $1"
    fi
}

bash -n "$REPO_DIR/install.sh"
for file in \
    "$MODULES/zsh/files/.config/zsh"/*.zsh \
    "$MODULES/zsh/files/.config/zsh/platform"/*.zsh \
    "$MODULES/zsh/files-macos/.zshrc" \
    "$MODULES/zsh/files-arch/.zshrc"; do
    zsh -n "$file"
done

install --dry-run --modules all --home "$DRY_HOME" >/dev/null
if [[ -n "$(find "$DRY_HOME" -mindepth 1 -print -quit)" ]]; then
    fail "apply --dry-run changed the home directory"
fi

# sddm writes to /usr and /etc and rime clones rime-ice, so real applies leave them out.
apply_modules=""
for module_dir in "$MODULES"/*/; do
    name="$(basename "$module_dir")"
    case "$name" in
        sddm | rime) continue ;;
    esac
    available "$name" || continue
    apply_modules="${apply_modules:+$apply_modules,}$name"
done

install --yes --modules "$apply_modules" --home "$TEST_HOME"
install --yes --modules "$apply_modules" --home "$TEST_HOME"

for module_dir in "$MODULES"/*/; do
    name="$(basename "$module_dir")"
    links_files "$name" && continue
    available "$name" || continue
    for source in "$module_dir"files/.config/*; do
        [[ -e "$source" ]] || continue
        expect_link "$TEST_HOME/.config/$(basename "$source")" "$source"
    done
done

expect_link "$TEST_HOME/.zshrc" "$MODULES/zsh/files-$EXPECTED_PLATFORM/.zshrc"
expect_link "$TEST_HOME/.gitconfig" "$MODULES/git/files/.gitconfig"
expect_link "$TEST_HOME/.config/git/ignore" "$MODULES/git/files/.config/git/ignore"
expect_real_dir "$TEST_HOME/.config/git"
expect_link "$TEST_HOME/.config/worktrunk/config.toml" "$MODULES/worktrunk/files/.config/worktrunk/config.toml"
expect_real_dir "$TEST_HOME/.config/worktrunk"
expect_link "$TEST_HOME/.config/btop/btop.conf" "$MODULES/btop/files/.config/btop/btop.conf"
expect_real_dir "$TEST_HOME/.config/btop"
expect_link "$TEST_HOME/.pi/agent/settings.json" "$MODULES/pi/files/.pi/agent/settings.json"
expect_link "$TEST_HOME/.pi/agent/skills" "$MODULES/pi/files/.pi/agent/skills"
expect_link "$TEST_HOME/.pi/web-search.json" "$MODULES/pi/files/.pi/web-search.json"
expect_real_dir "$TEST_HOME/.pi/agent"

fcitx_conf="$TEST_HOME/.config/fcitx5/conf"
nordic="$TEST_HOME/.local/share/fcitx5/themes/nordic"
if [[ "$EXPECTED_PLATFORM" == "macos" ]]; then
    expect_link "$TEST_HOME/Library/Application Support/lazygit/config.yml" "$MODULES/lazygit/files/.config/lazygit/config.yml"
    expect_link "$fcitx_conf/webpanel.conf" "$MODULES/fcitx5/files-macos/.config/fcitx5/conf/webpanel.conf"
    expect_missing "$fcitx_conf/classicui.conf"
    expect_missing "$TEST_HOME/.local/share/fcitx5"
    expect_missing "$TEST_HOME/.config/hypr"
    expect_missing "$TEST_HOME/.config/ags"
else
    expect_link "$fcitx_conf/classicui.conf" "$MODULES/fcitx5/files-arch/.config/fcitx5/conf/classicui.conf"
    expect_real_dir "$nordic"
    expect_link "$nordic/theme.conf" "$MODULES/fcitx5/files-arch/.local/share/fcitx5/themes/nordic/theme.conf"
    expect_missing "$fcitx_conf/webpanel.conf"
    expect_missing "$TEST_HOME/Library"
    expect_link "$TEST_HOME/.config/hypr" "$MODULES/hyprland/files/.config/hypr"
    expect_link "$TEST_HOME/.config/ags" "$MODULES/ags/files/.config/ags"
    [[ -f "$TEST_HOME/.config/hypr/assets/wallpaper.png" ]] || fail "Wallpaper asset is missing"
    for retired in waybar dunst rofi; do
        expect_missing "$TEST_HOME/.config/$retired"
    done
fi
# Fcitx writes its own state here, so the folder itself must stay local.
expect_real_dir "$TEST_HOME/.config/fcitx5"
[[ -f "$TEST_HOME/.config/dotfiles/state.toml" ]] || fail "apply did not save state"

expect_no_backups "$TEST_HOME"
grep -qx install "$MISE_LOG" || fail "mise step did not run mise install"

HOME="$TEST_HOME" zsh -fc 'source "$HOME/.zshrc"; [[ "$EDITOR" == "nvim" ]]'

# Links from the pre-module layout are repointed without backups.
ln -s "$REPO_DIR/.config/zsh/entrypoints/$EXPECTED_PLATFORM.zsh" "$OLD_HOME/.zshrc"
old_modules=zsh
if [[ "$EXPECTED_PLATFORM" == "arch" ]]; then
    mkdir -p "$OLD_HOME/.local/share/fcitx5/themes"
    ln -s "$REPO_DIR/.local/share/fcitx5/themes/nordic" "$OLD_HOME/.local/share/fcitx5/themes/nordic"
    old_modules=zsh,fcitx5
fi
install --yes --modules "$old_modules" --home "$OLD_HOME"
expect_link "$OLD_HOME/.zshrc" "$MODULES/zsh/files-$EXPECTED_PLATFORM/.zshrc"
if [[ "$EXPECTED_PLATFORM" == "arch" ]]; then
    expect_real_dir "$OLD_HOME/.local/share/fcitx5/themes/nordic"
    expect_link "$OLD_HOME/.local/share/fcitx5/themes/nordic/theme.conf" "$MODULES/fcitx5/files-arch/.local/share/fcitx5/themes/nordic/theme.conf"
fi
expect_no_backups "$OLD_HOME"

if [[ "$EXPECTED_PLATFORM" == "arch" ]]; then
    SDDM_HOME="$TEST_ROOT/sddm-home"
    mkdir -p "$SDDM_HOME"
    sddm_output="$(install --dry-run --modules sddm --home "$SDDM_HOME")"
    if ! grep -Eq 'would run: (sudo )?install -d -m 0755 /usr/share/sddm/themes/nord-mountains|Nord SDDM theme is up to date|SDDM is not installed' <<<"$sddm_output"; then
        fail "Unexpected SDDM dry run output: $sddm_output"
    fi
    if [[ -n "$(find "$SDDM_HOME" -mindepth 1 -print -quit)" ]]; then
        fail "SDDM dry run changed the home directory"
    fi

    # A changed theme copy forces the install branch; sudo and install must not run in a dry run.
    sddm_copy="$TEST_ROOT/sddm-module"
    sddm_bin="$TEST_ROOT/sddm-bin"
    cp -RL "$MODULES/sddm" "$sddm_copy"
    echo changed >>"$sddm_copy/nord/Main.qml"
    mkdir -p "$sddm_bin"
    printf '#!/usr/bin/env bash\nexit 0\n' >"$sddm_bin/sddm"
    printf '#!/usr/bin/env bash\necho "unexpected call: $0" >&2\nexit 1\n' >"$sddm_bin/sudo"
    cp "$sddm_bin/sudo" "$sddm_bin/install"
    chmod +x "$sddm_bin"/*
    sddm_output="$(DRY_RUN=1 MODULE_DIR="$sddm_copy" PATH="$sddm_bin:$PATH" bash "$MODULES/sddm/steps/10-theme.sh")"
    for expected in \
        "install -d -m 0755 /usr/share/sddm/themes/nord-mountains" \
        "install -m 0644 $sddm_copy/nord/Main.qml $sddm_copy/nord/metadata.desktop $sddm_copy/nord/background.png /usr/share/sddm/themes/nord-mountains/" \
        "install -D -m 0644 $sddm_copy/zz-dotfiles-theme.conf /etc/sddm.conf.d/zz-dotfiles-theme.conf"; do
        grep -Eq "^would run: (sudo )?$expected\$" <<<"$sddm_output" || fail "Missing SDDM dry run command: $expected"
    done
fi

echo "$EXPECTED_PLATFORM install smoke test passed"
