# Dotfiles

## Goal

Every app, tool, or service added to a machine must be reinstallable from this repo through `install.sh`. Add it as a module (or to an existing one): packages in `module.toml`, config under `files*/`, and any other setup, such as enabling a systemd or launchd service, in an idempotent step. Don't leave setup that only exists as manual commands; if a part truly can't be automated (like signing in), say so in the module's `description`.

## Branch Strategy

- **main** — active shared configuration for macOS and Arch Linux
- **macos** — historical macOS snapshot; do not add new work
- **hyprland** — historical Hyprland snapshot retained for reference; active desktop configuration lives in the Arch-only modules on `main`

## Structure

- `modules/<name>/` — one module per app: `module.toml`, `files/`, `files-macos/`, `files-arch/`, `steps/*.sh`
- `modules/zsh/files-<platform>/.zshrc` — platform Zsh entrypoints; `modules/zsh/files/.config/zsh/platform/` — platform shell paths
- `modules/pi/sandbox/` — `pi-workers` sandbox setup for Orchestrator workers
- `modules/{hyprland,ags,vicinae,sddm}/` — Arch-only desktop session; `modules/sddm/` holds the theme its step installs into `/usr` and `/etc`
- `modules/rime/` — Fcitx5 Rime package and a step that clones rime-ice into `~/.local/share/fcitx5/rime`
- `tui/` — Go TUI and CLI (`dotfiles`): module selection, packages, links, steps
- `install.sh` — downloads the release binary (or builds with Go) and runs it; `--pi-only` and `--sandbox-only` stay plain Bash
- `.github/workflows/release.yml` — on `v*` tags, builds `dotfiles_{darwin,linux}_{amd64,arm64}` and uploads them to a GitHub release
- `tests/run-local.sh` — Go checks, sandbox tests, the bootstrap smoke test, the Rime step test, and the install smoke test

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
4. Hyprland, Hyprpaper, AGS, Vicinae, and SDDM live in their own Arch-only modules. Dunst, Rofi, and Waybar are retired; don't add them back.
5. Track only Fcitx5 appearance settings; keep dictionaries, history, caches, and input state local.
6. Keep machine-specific display settings in `modules/hyprland/files/.config/hypr/modules/monitors.lua`.
7. Keep steps that change system files (like SDDM) in their own module, so linking never needs system changes.
8. Don't put shared terminal configuration or credentials in desktop modules.
9. Don't vendor rime-ice; the `rime` step clones it from upstream. Keep Rime user dictionaries (`*.userdb`), `user.yaml`, `installation.yaml`, `sync/`, and `build/` local.
10. Keep the Rime step idempotent; it must never clone over or overwrite an existing Rime user folder.
