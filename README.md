# Dotfiles

My personal dotfiles for macOS and Arch Linux. Each app is one module in `modules/<name>/`, installed by `install.sh` and the `dotfiles` Go TUI.

```bash
git clone https://github.com/Tekindar666/dotfiles.git ~/dotfiles && ~/dotfiles/install.sh
```

## Screenshots

Zsh with the Starship prompt and `lsd`:

![Zsh with the Starship prompt showing the folder, Go version, git changes and branch](docs/images/shell.png)

Neovim (LazyVim) with the Nordic theme, the file explorer and git blame:

![Neovim editing a Go file with the explorer open](docs/images/nvim.png)

The `dotfiles` TUI: pick modules, then check the plan before anything is linked.

![dotfiles TUI module list with link and package status](docs/images/tui-modules.png)

![dotfiles TUI plan listing the links and steps to apply](docs/images/tui-plan.png)

Fastfetch:

![Fastfetch system info with the Nord colors](docs/images/fastfetch.png)

## Shared

- core: base command-line tools and fonts
- zsh, starship: shell and prompt
- git, lazygit, diffbandit, gh-dash: Git config, Lazygit, its DiffBandit diff view, GitHub dashboard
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
