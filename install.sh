#!/usr/bin/env bash

set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_success() { printf "%b[SUCCESS]%b %s\n" "$GREEN" "$NC" "$1"; }
log_warning() { printf "%b[WARNING]%b %s\n" "$YELLOW" "$NC" "$1"; }
log_error() { printf "%b[ERROR]%b %s\n" "$RED" "$NC" "$1" >&2; }

usage() {
    cat <<'EOF'
Usage:
  ./install.sh [plan | apply] [options]
  ./install.sh --pi-only | --sandbox-only

Module TUI and CLI (the dotfiles binary, run from your cwd with --repo here):
  ./install.sh                     Pick modules in the TUI, review the plan, then apply.
  ./install.sh plan  [options]     Print package commands, link actions, and steps.
  ./install.sh apply [options]     Apply the plan; asks to confirm unless --yes.
  ./install.sh --version           Print the binary's version.

  --modules a,b|all  Replace the saved module picks for this run.
  --dry-run          apply only: print the plan and run steps with DRY_RUN=1.
  --yes              apply only: do not ask for confirmation.
  --home DIR         Link into DIR instead of $HOME.
  --skip-packages    Do not install system packages.

Binary:
  Downloads the latest release for this OS and CPU to ~/.local/share/dotfiles/bin/dotfiles.
  If no release is found and Go is installed, builds tui/ into a temp dir instead.
  DOTFILES_DEV=1             Build tui/ with Go instead of downloading.
  DOTFILES_RELEASE_URL=URL   Download from URL/dotfiles_<os>_<arch> (default: latest GitHub
                             release; file:// URLs work).

Plain bash (no binary, no Go):
  --pi-only          Link only Pi and its global Git ignore; no package installs.
  --sandbox-only     Configure a reduced Pi profile inside an existing Linux sandbox.
                     Requires preinstalled tools; does not install system packages.
  -h, --help         Show this help message.
EOF
}

has_arg() {
    local wanted="$1" arg
    shift
    for arg in "$@"; do
        [[ "$arg" == "$wanted" ]] && return 0
    done
    return 1
}

case "${1:-}" in
    -h | --help)
        usage
        exit 0
        ;;
esac

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PI_SOURCE_DIR="$SCRIPT_DIR/modules/pi/files/.pi"
GIT_IGNORE_SOURCE="$SCRIPT_DIR/modules/git/files/.config/git/ignore"

backup_if_exists() {
    local path="$1"
    if [[ -e "$path" && ! -L "$path" ]]; then
        local backup_path="${path}.backup.$(date +%Y%m%d_%H%M%S)"
        log_warning "Backing up $path to $backup_path"
        mv "$path" "$backup_path"
    fi
}

link_path() {
    local source="$1"
    local target="$2"

    if [[ ! -e "$source" && ! -L "$source" ]]; then
        log_error "Missing source: $source"
        exit 1
    fi

    mkdir -p "$(dirname "$target")"
    backup_if_exists "$target"
    ln -sfn "$source" "$target"
    log_success "Linked $target"
}

install_pi_config() {
    local agent_dir="$HOME/.pi/agent"
    local previous_agent_dir=""
    local retired target source item

    # Capture the old checkout before replacing its links. Never remove local files.
    if [[ -L "$agent_dir/AGENTS.md" ]]; then
        previous_agent_dir="$(dirname "$(readlink "$agent_dir/AGENTS.md")")"
    fi
    for retired in APPEND_SYSTEM.md subagents.json; do
        target="$agent_dir/$retired"
        if [[ -L "$target" ]]; then
            source="$(readlink "$target")"
            if [[ "$source" == "$PI_SOURCE_DIR/agent/$retired" ||
                  ( -n "$previous_agent_dir" && "$source" == "$previous_agent_dir/$retired" ) ]]; then
                unlink "$target"
            fi
        fi
    done

    for item in AGENTS.md keybindings.json mcp.json settings.json zentui.json extensions prompts skills themes; do
        link_path "$PI_SOURCE_DIR/agent/$item" "$agent_dir/$item"
    done
    link_path "$PI_SOURCE_DIR/web-search.json" "$HOME/.pi/web-search.json"
    link_path "$GIT_IGNORE_SOURCE" "${XDG_CONFIG_HOME:-$HOME/.config}/git/ignore"
}

install_sandbox_config() {
    local agent_dir="$HOME/.pi/sandbox-agent"
    local tool item settings_tmp
    local missing=()

    if [[ "$(uname -s)" != Linux ]]; then
        log_error "--sandbox-only must run inside an existing Linux sandbox."
        return 1
    fi
    for tool in node npm pnpm pi git curl; do
        command -v "$tool" &>/dev/null || missing+=("$tool")
    done
    if [[ ${#missing[@]} -gt 0 ]]; then
        log_error "Install these tools in your sandbox image first: ${missing[*]}"
        return 1
    fi
    if ! node -e 'const [major, minor] = process.versions.node.split(".").map(Number); process.exit(major > 22 || (major === 22 && minor >= 19) ? 0 : 1)'; then
        log_error "Pi requires Node.js 22.19 or newer. Update your sandbox image."
        return 1
    fi

    if [[ -L "$agent_dir" ]]; then
        log_error "Refusing to modify linked sandbox profile: $agent_dir"
        return 1
    fi
    for item in extensions prompts skills themes; do
        if [[ -L "$agent_dir/$item" ]]; then
            log_error "Refusing to modify linked sandbox directory: $agent_dir/$item"
            return 1
        fi
    done
    mkdir -p "$agent_dir"
    settings_tmp="$(mktemp "$agent_dir/settings.json.XXXXXX")"
    if ! node - "$PI_SOURCE_DIR/agent/settings.json" > "$settings_tmp" <<'NODE'
const fs = require("node:fs");
const settings = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));
for (const key of ["deviceId", "lastChangelogVersion", "extensions", "skills", "prompts", "themes", "sessionDir"]) {
    delete settings[key];
}
settings.extensions = ["-builtin:mcp"];
process.stdout.write(`${JSON.stringify(settings, null, 2)}\n`);
NODE
    then
        rm -f "$settings_tmp"
        return 1
    fi
    if [[ -f "$agent_dir/settings.json" ]] && cmp -s "$settings_tmp" "$agent_dir/settings.json"; then
        rm -f "$settings_tmp"
    else
        backup_if_exists "$agent_dir/settings.json"
        mv -f "$settings_tmp" "$agent_dir/settings.json"
    fi

    for item in AGENTS.md keybindings.json zentui.json; do
        link_path "$PI_SOURCE_DIR/agent/$item" "$agent_dir/$item"
    done
    for item in custom-header.ts exit.ts handoff.ts; do
        link_path "$PI_SOURCE_DIR/agent/extensions/$item" "$agent_dir/extensions/$item"
    done
    for item in review.md doc.md; do
        link_path "$PI_SOURCE_DIR/agent/prompts/$item" "$agent_dir/prompts/$item"
    done
    for item in codebase-research grill-me retro system-design; do
        link_path "$PI_SOURCE_DIR/agent/skills/$item" "$agent_dir/skills/$item"
    done
    link_path "$PI_SOURCE_DIR/agent/themes/nordic.json" "$agent_dir/themes/nordic.json"

    log_success "Sandbox Pi profile configured; no system packages or credentials were installed."
    printf '  Start Pi with: PI_CODING_AGENT_DIR="%s" pi\n' "$agent_dir"
    log_warning "This profile is not an isolation boundary. Keep secrets and host sockets outside the sandbox."
}

if has_arg --sandbox-only "$@"; then
    if [[ $# -ne 1 ]]; then
        log_error "--sandbox-only cannot be combined with other options."
        exit 1
    fi
    install_sandbox_config
    exit 0
fi

if has_arg --pi-only "$@"; then
    for arg in "$@"; do
        if [[ "$arg" != --pi-only && "$arg" != --skip-packages ]]; then
            log_error "--pi-only cannot be combined with $arg."
            exit 1
        fi
    done
    install_pi_config
    log_success "Pi configuration installed. Restart Pi to unload old integrations."
    exit 0
fi

case "$(uname -s)" in
    Darwin) os=darwin ;;
    Linux) os=linux ;;
    *)
        log_error "Unsupported OS: $(uname -s). Only macOS and Arch Linux are supported."
        exit 1
        ;;
esac
case "$(uname -m)" in
    x86_64 | amd64) arch=amd64 ;;
    arm64 | aarch64) arch=arm64 ;;
    *)
        log_error "Unsupported CPU: $(uname -m). Only amd64 and arm64 are supported."
        exit 1
        ;;
esac

RELEASE_URL="${DOTFILES_RELEASE_URL:-https://github.com/Tekindar666/dotfiles/releases/latest/download}/dotfiles_${os}_${arch}"
BIN_DIR="$HOME/.local/share/dotfiles/bin"
bin=""
build_dir=""
download_tmp=""
cleanup() {
    if [[ -n "$build_dir" ]]; then rm -rf "$build_dir"; fi
    if [[ -n "$download_tmp" ]]; then rm -f "$download_tmp"; fi
}
trap cleanup EXIT

# Build outside tui/ so the binary runs from the caller's cwd and relative --home and --repo work.
build_with_go() {
    build_dir="$(mktemp -d)"
    go -C "$SCRIPT_DIR/tui" build -o "$build_dir/dotfiles" .
    bin="$build_dir/dotfiles"
}

# Download beside the final path and rename, so a failed download never leaves a broken binary.
download_release() {
    mkdir -p "$BIN_DIR" || return 1
    download_tmp="$(mktemp "$BIN_DIR/dotfiles.XXXXXX")" || return 1
    curl -fsSL "$RELEASE_URL" -o "$download_tmp" || return 1
    chmod +x "$download_tmp" || return 1
    mv -f "$download_tmp" "$BIN_DIR/dotfiles" || return 1
    bin="$BIN_DIR/dotfiles"
}

has_go() { command -v go &>/dev/null; }

if [[ "${DOTFILES_DEV:-}" == 1 ]] && ! has_go; then
    log_warning "DOTFILES_DEV=1 but Go is not installed; downloading the release instead."
fi
if [[ "${DOTFILES_DEV:-}" == 1 ]] && has_go; then
    build_with_go
elif download_release; then
    :
elif has_go; then
    log_warning "No release found at $RELEASE_URL; building tui/ with Go instead."
    build_with_go
else
    log_error "No release found at $RELEASE_URL, and Go is not installed to build tui/. Install Go (https://go.dev/dl/), or use --pi-only / --sandbox-only."
    exit 1
fi

"$bin" --repo "$SCRIPT_DIR" "$@"
