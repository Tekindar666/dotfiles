#!/usr/bin/env bash
set -euo pipefail

if ! command -v sddm &>/dev/null; then
    printf 'SDDM is not installed; skipping the Nord login theme\n'
    exit 0
fi

source_dir="$MODULE_DIR/nord"
theme_dir=/usr/share/sddm/themes/nord-mountains
theme_files=(Main.qml metadata.desktop background.png)
conf_source="$MODULE_DIR/zz-dotfiles-theme.conf"
conf_target=/etc/sddm.conf.d/zz-dotfiles-theme.conf

up_to_date() {
    local name
    for name in "${theme_files[@]}"; do
        cmp -s "$source_dir/$name" "$theme_dir/$name" || return 1
    done
    cmp -s "$conf_source" "$conf_target"
}

if up_to_date; then
    printf 'Nord SDDM theme is up to date\n'
    exit 0
fi

prefix=()
if [[ $EUID -ne 0 ]]; then
    prefix=(sudo)
    if [[ "$DRY_RUN" != 1 ]] && ! command -v sudo &>/dev/null; then
        printf 'sudo is required to install the SDDM theme\n' >&2
        exit 1
    fi
fi

run() {
    if [[ "$DRY_RUN" == 1 ]]; then
        printf 'would run:'
        printf ' %q' "${prefix[@]}" "$@"
        printf '\n'
    else
        "${prefix[@]}" "$@"
    fi
}

run install -d -m 0755 "$theme_dir"
run install -m 0644 "${theme_files[@]/#/$source_dir/}" "$theme_dir/"
run install -D -m 0644 "$conf_source" "$conf_target"
[[ "$DRY_RUN" == 1 ]] || printf 'Installed the Nord SDDM theme\n'
