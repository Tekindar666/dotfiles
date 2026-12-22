# Dotfiles

My personal dotfiles for macOS and Arch Linux. Each app is one module in `modules/<name>/`, installed by `install.sh` and the `dotfiles` Go TUI.

```bash
git clone https://github.com/Tekindar666/dotfiles.git ~/dotfiles && ~/dotfiles/install.sh
```

## Shared

- core: base command-line tools and fonts
- zsh, starship: shell and prompt
- git, lazygit, gh-dash: Git config, Lazygit, GitHub dashboard
- nvim, zed: editors
- ghostty, kitty: terminals
- tmux, workmux, worktrunk: terminal multiplexer and worktree managers
- lsd, fastfetch, btop: `ls` replacement, system info, and resource monitor
- mise: runtime versions (Node.js, Go, Rust, Python)
- pi: Pi coding agent
- docker: Docker and Docker Sandboxes (`sbx`) for agent workers
- rex: Rex terminal multiplexer config
- tailscale, localsend: VPN and local file sharing
- handy: speech-to-text
- fcitx5, rime: input method with rime-ice (packages on Arch only; install Fcitx5 by hand on macOS)

## macOS-only

- none

## Arch-only

- hyprland: Hyprland desktop and Hyprpaper
- ags: bar, panels, and notifications
- vicinae: launcher and clipboard history
- sddm: Nord login theme
