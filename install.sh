#!/usr/bin/env bash

set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

log_info() { printf "%b[INFO]%b %s\n" "$BLUE" "$NC" "$1"; }
log_success() { printf "%b[SUCCESS]%b %s\n" "$GREEN" "$NC" "$1"; }
log_warning() { printf "%b[WARNING]%b %s\n" "$YELLOW" "$NC" "$1"; }
log_error() { printf "%b[ERROR]%b %s\n" "$RED" "$NC" "$1" >&2; }

usage() {
    cat <<'EOF'
Usage: ./install.sh [--skip-packages | --pi-only | --sandbox-only]

Options:
  --skip-packages  Link configuration without installing system packages.
  --pi-only        Link only Pi and its global Git ignore; no package installs.
  --sandbox-only   Configure a reduced Pi profile inside an existing Linux sandbox.
                   Requires preinstalled tools; does not install system packages.
  -h, --help       Show this help message.
EOF
}

SKIP_PACKAGES=false
PI_ONLY=false
SANDBOX_ONLY=false
while [[ $# -gt 0 ]]; do
    case "$1" in
        --skip-packages)
            SKIP_PACKAGES=true
            ;;
        --pi-only)
            PI_ONLY=true
            ;;
        --sandbox-only)
            SANDBOX_ONLY=true
            ;;
        -h | --help)
            usage
            exit 0
            ;;
        *)
            log_error "Unknown option: $1"
            usage >&2
            exit 1
            ;;
    esac
    shift
done

if [[ "$SANDBOX_ONLY" == true && ( "$PI_ONLY" == true || "$SKIP_PACKAGES" == true ) ]]; then
    log_error "--sandbox-only cannot be combined with --pi-only or --skip-packages."
    exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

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

install_formula() {
    local package="$1"
    if brew list --formula "$package" &>/dev/null; then
        log_success "$package already installed"
        return
    fi

    log_info "Installing $package..."
    brew install "$package"
}

install_cask() {
    local package="$1"
    if brew list --cask "$package" &>/dev/null; then
        log_success "$package already installed"
        return
    fi

    log_info "Installing $package..."
    brew install --cask "$package"
}

install_macos_packages() {
    if ! command -v brew &>/dev/null; then
        log_info "Installing Homebrew..."
        /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
    else
        log_success "Homebrew already installed"
    fi

    if [[ -x /opt/homebrew/bin/brew ]]; then
        eval "$(/opt/homebrew/bin/brew shellenv)"
    elif [[ -x /usr/local/bin/brew ]]; then
        eval "$(/usr/local/bin/brew shellenv)"
    fi

    local formulae=(
        bat
        fastfetch
        fd
        fzf
        gh
        git-delta
        git-lfs
        jq
        lazygit
        lsd
        neovim
        node@22
        openjdk@17
        pnpm
        ripgrep
        starship
        tmux
        tree
        raine/workmux/workmux
        zoxide
        zsh-autosuggestions
        zsh-syntax-highlighting
    )
    local casks=(
        font-jetbrains-mono-nerd-font
        ghostty
    )

    local package
    for package in "${formulae[@]}"; do
        install_formula "$package"
    done
    for package in "${casks[@]}"; do
        install_cask "$package"
    done
}

install_arch_packages() {
    local packages=(
        base-devel
        bat
        fastfetch
        fd
        fzf
        ghostty
        git
        git-delta
        github-cli
        jq
        lazygit
        lsd
        neovim
        nodejs-lts-jod
        noto-fonts-cjk
        noto-fonts-emoji
        pnpm
        ripgrep
        starship
        tmux
        tree
        ttf-jetbrains-mono-nerd
        unzip
        wl-clipboard
        zoxide
        zsh
        zsh-autosuggestions
        zsh-syntax-highlighting
    )
    local pacman_command=(pacman)

    if [[ $EUID -ne 0 ]]; then
        if ! command -v sudo &>/dev/null; then
            log_error "sudo is required to install Arch packages."
            exit 1
        fi
        pacman_command=(sudo pacman)
    fi

    log_info "Updating Arch and installing required packages..."
    "${pacman_command[@]}" -Syu --needed "${packages[@]}"

    if ! command -v workmux &>/dev/null; then
        log_warning "Install workmux-bin from the AUR separately to enable Workmux."
    fi

    local product_name=""
    if [[ -r /sys/class/dmi/id/product_name ]]; then
        product_name="$(</sys/class/dmi/id/product_name)"
    fi
    if [[ "$product_name" == MacBookPro* ]]; then
        log_warning "T2 MacBook Pro Touch Bar support is not covered by pacman packages. Install the t2linux kernel stack plus apple-ib-drv-dkms-git from the AUR, then reboot."
    fi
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
            if [[ "$source" == "$SCRIPT_DIR/.pi/agent/$retired" ||
                  ( -n "$previous_agent_dir" && "$source" == "$previous_agent_dir/$retired" ) ]]; then
                unlink "$target"
            fi
        fi
    done

    for item in AGENTS.md keybindings.json mcp.json settings.json zentui.json extensions prompts skills themes; do
        link_path "$SCRIPT_DIR/.pi/agent/$item" "$agent_dir/$item"
    done
    link_path "$SCRIPT_DIR/.pi/web-search.json" "$HOME/.pi/web-search.json"
    link_path "$SCRIPT_DIR/.config/git/ignore" "${XDG_CONFIG_HOME:-$HOME/.config}/git/ignore"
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
    if ! node - "$SCRIPT_DIR/.pi/agent/settings.json" > "$settings_tmp" <<'NODE'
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
        link_path "$SCRIPT_DIR/.pi/agent/$item" "$agent_dir/$item"
    done
    for item in custom-header.ts exit.ts handoff.ts; do
        link_path "$SCRIPT_DIR/.pi/agent/extensions/$item" "$agent_dir/extensions/$item"
    done
    for item in review.md doc.md; do
        link_path "$SCRIPT_DIR/.pi/agent/prompts/$item" "$agent_dir/prompts/$item"
    done
    for item in codebase-research grill-me retro system-design; do
        link_path "$SCRIPT_DIR/.pi/agent/skills/$item" "$agent_dir/skills/$item"
    done
    link_path "$SCRIPT_DIR/.pi/agent/themes/nordic.json" "$agent_dir/themes/nordic.json"

    log_success "Sandbox Pi profile configured; no system packages or credentials were installed."
    printf '  Start Pi with: PI_CODING_AGENT_DIR="%s" pi\n' "$agent_dir"
    log_warning "This profile is not an isolation boundary. Keep secrets and host sockets outside the sandbox."
}

if [[ "$SANDBOX_ONLY" == true ]]; then
    install_sandbox_config
    exit 0
fi

if [[ "$PI_ONLY" == true ]]; then
    install_pi_config
    log_success "Pi configuration installed. Restart Pi to unload old integrations."
    exit 0
fi

case "$(uname -s)" in
    Darwin)
        PLATFORM="macos"
        ;;
    Linux)
        if [[ ! -f /etc/arch-release ]] || ! command -v pacman &>/dev/null; then
            log_error "Linux support currently requires Arch Linux and pacman."
            exit 1
        fi
        PLATFORM="arch"
        ;;
    *)
        log_error "Unsupported operating system: $(uname -s)"
        exit 1
        ;;
esac

log_info "Detected platform: $PLATFORM"
if [[ "$SKIP_PACKAGES" == true ]]; then
    log_warning "Skipping package installation"
elif [[ "$PLATFORM" == "macos" ]]; then
    install_macos_packages
else
    install_arch_packages
fi

log_info "Linking dotfiles from $SCRIPT_DIR..."
install_pi_config
for item in "$SCRIPT_DIR/.config"/*; do
    [[ -e "$item" ]] || continue
    # Git may contain machine-local files; link only ignore via install_pi_config.
    [[ "$item" == "$SCRIPT_DIR/.config/git" ]] && continue
    # Fcitx writes its own state beside these files; link only tracked files.
    [[ "$item" == "$SCRIPT_DIR/.config/fcitx5" ]] && continue
    link_path "$item" "$HOME/.config/$(basename "$item")"
done

link_path "$SCRIPT_DIR/.config/zsh/entrypoints/$PLATFORM.zsh" "$HOME/.zshrc"
link_path "$SCRIPT_DIR/.gitconfig" "$HOME/.gitconfig"

if [[ "$PLATFORM" == "arch" ]]; then
    link_path "$SCRIPT_DIR/.config/fcitx5/conf/classicui.conf" "$HOME/.config/fcitx5/conf/classicui.conf"
    link_path "$SCRIPT_DIR/.local/share/fcitx5/themes/nordic" "$HOME/.local/share/fcitx5/themes/nordic"
fi

if [[ "$PLATFORM" == "macos" ]]; then
    link_path "$SCRIPT_DIR/.config/lazygit/config.yml" "$HOME/Library/Application Support/lazygit/config.yml"
    link_path "$SCRIPT_DIR/.config/fcitx5/conf/webpanel.conf" "$HOME/.config/fcitx5/conf/webpanel.conf"
fi

if [[ ! -d "$HOME/.config/tmux/plugins/tpm" ]]; then
    log_info "Installing Tmux Plugin Manager..."
    git clone https://github.com/tmux-plugins/tpm "$HOME/.config/tmux/plugins/tpm"
else
    log_success "Tmux Plugin Manager already installed"
fi

log_info "Installing tmux plugins..."
"$HOME/.config/tmux/plugins/tpm/bin/install_plugins"

log_success "Installation complete."
printf "  1. Restart your terminal or run: source ~/.zshrc\n"
if [[ "$PLATFORM" == "arch" ]] && command -v zsh &>/dev/null; then
    printf "  2. To make Zsh your login shell, run: chsh -s \"$(command -v zsh)\"\n"
fi
