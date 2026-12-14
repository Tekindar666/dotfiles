# Dotfiles

## Branch Strategy

- **main** — active shared configuration for macOS and Arch Linux
- **macos** — historical macOS snapshot; do not add new work
- **hyprland** — historical Hyprland snapshot retained for reference; active desktop configuration belongs in `Tekindar666/hyprland-dotfiles`

## Structure

- `modules/<name>/` — one module per app: `module.toml`, `files/`, `files-macos/`, `files-arch/`, `steps/*.sh`
- `modules/zsh/files-<platform>/.zshrc` — platform Zsh entrypoints; `modules/zsh/files/.config/zsh/platform/` — platform shell paths
- `modules/pi/sandbox/` — Pi sandbox image and Codex proxy kit
- `tui/` — Go TUI and CLI (`dotfiles`): module selection, packages, links, steps
- `install.sh` — downloads the release binary (or builds with Go) and runs it; `--pi-only` and `--sandbox-only` stay plain Bash
- `.github/workflows/release.yml` — on `v*` tags, builds `dotfiles_{darwin,linux}_{amd64,arm64}` and uploads them to a GitHub release
- `tests/run-local.sh` — Go checks, sandbox tests, the bootstrap smoke test, and the install smoke test

## Module conventions

- Put files under `files/` with their path relative to `$HOME`; use `files-macos/` or `files-arch/` only for platform differences.
- Prefer `link = "dirs"`; use `link = "files"` when the app writes local state beside its config.
- Packages go in `module.toml`, not in `install.sh`; list only what the module needs.
- Non-link work goes in idempotent `steps/*.sh` that honor `DRY_RUN=1`.
- Test installs only with a temporary home (`--home "$(mktemp -d)"`).

## Rules

1. Follow existing patterns and keep platform differences isolated.
2. Reuse shared functions and prefer minimal configuration.
3. Keep private and machine-local application state outside this repository.
4. Keep Hyprland, Hyprpaper, Dunst, Rofi, Waybar, and SDDM configuration in `Tekindar666/hyprland-dotfiles`.
5. Track only Fcitx5 appearance settings; keep dictionaries, history, caches, and input state local.
