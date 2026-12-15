# Dotfiles

Shared configuration for macOS and Arch Linux.

## Branches

- **main** — active cross-platform configuration
- **macos** — historical macOS snapshot
- **hyprland** — historical Hyprland snapshot retained for reference; active desktop configuration lives in the Arch-only modules on `main`

New work belongs on `main`. The historical branches are retained for reference.

## Tracked configuration

- Ghostty
- Kitty
- Neovim
- tmux
- Zsh and Starship
- Fastfetch
- gh-dash
- LazyGit
- lsd (Nordic colors and file icons matched to Oil/Yazi)
- Git
- Workmux
- Worktrunk (`wt`; a user `pre-start` hook runs a repo's `./setup.sh <main worktree>` when present)
- mise (Node.js, Go, Rust, and Python versions; see below)
- Pi (personal settings, skills, extensions, and theme)
- Hyprland desktop on Arch: Hyprland, Hyprpaper, AGS, Vicinae, and the Nord SDDM theme (see [Hyprland desktop](docs/hyprland.md))
- Handy (speech-to-text)
- Fcitx5 appearance and Rime with [rime-ice (雾凇拼音)](https://github.com/iDvel/rime-ice) (see [Rime](#rime))

mise sets the default runtime versions in `~/.config/mise/config.toml`; the `mise` module's step runs
`mise install`, and Zsh runs `mise activate zsh` when mise is installed. `mise use -g node@24` updates the
tracked file. Projects pin their own versions with a `mise.toml`. Installs, caches, and trust
decisions stay outside the repo.

Karabiner, OpenCode, Zed, and Claude configuration are managed outside this public repository. Pi credentials and runtime state remain machine-local.

## Install

```bash
git clone git@github.com:Tekindar666/dotfiles.git ~/dotfiles
cd ~/dotfiles
./install.sh
```

A bare macOS or Arch machine needs only `git`, `bash`, and `curl`. `install.sh` downloads the
`dotfiles` binary for your OS and CPU from the latest GitHub release to
`~/.local/share/dotfiles/bin/dotfiles`, then runs it from your current directory with
`--repo <this checkout>` and passes every argument through. The TUI lists the
modules with their package and link status. Space turns a module on or off, enter shows the plan,
and confirming quits the TUI and applies the plan in the normal terminal, so `sudo` and pacman
prompts work.

- If no release is found and [Go](https://go.dev/dl/) is installed, `install.sh` warns and
  builds `tui/` into a temporary folder instead.
- `DOTFILES_DEV=1 ./install.sh` always builds `tui/` with Go, so you run your local changes.
- `DOTFILES_RELEASE_URL=<url>` downloads `<url>/dotfiles_<os>_<arch>` instead of the latest
  release; `file://` URLs work, which the tests use.
- `./install.sh --version` prints the binary's version (`dev` for a local build).

The same tool has a non-interactive CLI:

```bash
./install.sh plan                          # print package commands, link actions, and steps
./install.sh apply                         # print the plan, ask, then apply
./install.sh apply --dry-run               # print the plan, run steps with DRY_RUN=1, change nothing
./install.sh apply --yes --modules zsh,nvim
./install.sh apply --yes --modules all --skip-packages --home /tmp/test-home
```

- `--modules a,b|all` replaces the picked modules for this run (`all` = every module for this platform).
  Without it, the picks saved in `~/.config/dotfiles/state.toml` are used. On the first run, modules
  that already have links into this checkout are preselected.
- `--home DIR` links into `DIR` instead of `$HOME`; `--skip-packages` skips package installs.
- Apply runs packages, then links, then steps, then saves the picks. It stops at the first error.

`--pi-only` and `--sandbox-only` stay plain Bash and don't need Go or the binary; see [Pi](#pi).

### Skills

The Pi skills tracked here live in `modules/pi/files/.pi/agent/skills/<folder>/SKILL.md`. To deprecate
one, delete it; git history keeps it.

- TUI: press `s` on the modules screen. `d` marks a skill for removal, `enter` asks to remove the
  marked skills, and `esc` goes back.
- CLI: `./install.sh skills` lists names and descriptions. `./install.sh skills rm <name>... [--yes]`
  removes them (a folder name or the `name` from the frontmatter), asking first without `--yes`.

Removal deletes the folders from this checkout and runs no git commands; review and commit it
yourself. A skill with uncommitted or untracked files is refused, as is any skill when `git status`
fails. The `skills` folder is one link, so nothing needs relinking.

### Packages

- macOS: installs Homebrew when missing, then `brew install` missing formulae and
  `brew install --cask` missing casks.
- Arch: `sudo pacman -Syu --needed <packages>` (a full upgrade avoids an unsupported partial
  upgrade). AUR packages use `yay -S --needed`; `yay-bin` is bootstrapped from the AUR when missing.
- Packages always track the latest version and are never uninstalled.

### Links

Every planned link target is in one of these states:

| state | meaning | action |
|---|---|---|
| ok | already links to the module file | nothing |
| missing | nothing there | link |
| old | links somewhere else in this checkout (for example the pre-module layout) | repoint, no backup |
| conflict | a real file or folder, or a link outside this checkout | move to `<path>.backup.<timestamp>`, then link |

If a parent folder is an old link into this checkout, it is replaced with a real folder first.
Turning a module off removes only its links that point into this checkout.

## Modules

```text
install.sh
.github/workflows/
  release.yml           # builds release binaries on v* tags
tui/                    # Go TUI and CLI (binary: dotfiles)
modules/<name>/
  module.toml
  files/                # linked into $HOME on every platform
  files-macos/          # linked only on macOS
  files-arch/           # linked only on Arch
  steps/*.sh            # extra work, run in name order after linking
```

`core` is always on. Current modules: core, zsh, git, nvim, tmux, lazygit, starship, lsd,
fastfetch, ghostty, kitty, zed, gh-dash, workmux, worktrunk, mise, pi, fcitx5, rime, handy, and the Arch-only desktop
modules hyprland, ags, vicinae, and sddm.

`module.toml` (every field is optional):

```toml
description = "Lazygit terminal UI for Git"
platforms   = ["macos", "arch"]   # omit for both
requires    = ["git"]             # turning this module on also turns these on
link        = "dirs"              # default; or "files"

[packages]
brew   = ["lazygit"]
cask   = []
pacman = ["lazygit"]
aur    = []

[[extra_link]]                    # link the same source to a second place
source   = "files/.config/lazygit/config.yml"                  # relative to the module
target   = "Library/Application Support/lazygit/config.yml"    # relative to home
platform = "macos"                                             # optional
```

- `link = "dirs"` links each entry as a whole, but walks into the container folders `.config`,
  `.local/share`, and `.pi/agent` (and their parents). So `files/.config/nvim` links
  `~/.config/nvim`, and `files/.pi/agent/skills` links `~/.pi/agent/skills`.
- `link = "files"` creates real folders and links each file. Use it for apps that write
  state beside their configuration (Git, Fcitx5).
- Two sources for the same target, or a target inside another target, is an error.
- Steps run with `bash` after all links, required modules first. They get `DOTFILES_DIR`,
  `MODULE_DIR`, `PLATFORM`, `DRY_RUN=1|0`, and `HOME`. They must be idempotent and change
  nothing when `DRY_RUN=1`.

## Releases

To release, push a `v*` tag (for example `git tag v0.1.0 && git push origin v0.1.0`).
`.github/workflows/release.yml` builds `dotfiles_{darwin,linux}_{amd64,arm64}` with the tag as the
version and uploads them to a new GitHub release with generated notes. There is no other workflow.

## Tests

There is no CI. Run the tests locally before merging installer changes:

```bash
tests/run-local.sh
```

It runs `gofmt`, `go vet`, and `go test` in `tui/`, the sandbox tests, the bootstrap smoke test (release download and Go fallback with a temporary `HOME`, under Bash 3.2 when available), the Rime step test (with a stub `git`), and the install smoke test with a temporary home. On macOS it also runs the Arch smoke test in Docker when Docker is running.

## Pi

The Neovim bridge is no longer loaded by this configuration. Restart Pi to unload it from existing sessions.

To migrate only Pi without reinstalling terminal or system packages, run `./install.sh --pi-only`. Inside an existing Linux Docker sandbox with the development tools already installed, use `./install.sh --sandbox-only` for a reduced, separate Pi profile. This does not install Docker or create a VM. See [Pi setup and validation](docs/pi.md). Credentials, sessions, and installed packages are not copied into this repository.

## Rime

The `rime` module requires `fcitx5` and installs `fcitx5-rime` on Arch. Its step clones
[rime-ice](https://github.com/iDvel/rime-ice) with `git clone --depth 1` into
`~/.local/share/fcitx5/rime` (override with `RIME_DIR`). Run it before first switching to Rime, then
add Rime as an input method and redeploy (重新部署).

- If rime-ice is already there, the step only prints the update command.
- If the folder is a different Git checkout or already has files, the step warns and skips it, so a
  hand-made Rime folder and its user dictionary are never touched.

To update:

```bash
git -C ~/.local/share/fcitx5/rime pull --ff-only
```

Then redeploy Rime.

On macOS, Fcitx5 is not in Homebrew. Download the Rime edition `Fcitx5-Rime.zip` from
[fcitx5-macos-installer releases](https://github.com/fcitx-contrib/fcitx5-macos-installer/releases)
and install it by hand. The step prints this note while `/Library/Input Methods/Fcitx5.app` is missing.

## Tmux navigation

The prefix is **Ctrl-A**:

- **prefix+s**: tmux-fzf session switcher (includes open Workmux sessions).
- **prefix+F**: full tmux-fzf menu for sessions, windows, panes, and other actions.
- **prefix+b**: toggle the Workmux agent sidebar across all sessions.

The picker uses the Nord/cyan theme, a 70% × 45% popup, and hidden previews.
Workmux owns worktree creation/opening; the picker navigates existing sessions.
Reload tmux configuration with **prefix+r** after changes.

## Workmux

Global defaults live in `modules/workmux/files/.config/workmux/config.yaml`, symlinked to
`~/.config/workmux/config.yaml` through the configuration directory. Pi is the default agent.
Keep project-specific hooks, file operations, and pane layouts in each repository's
`.workmux.yaml` (`workmux init` creates it).

Existing Worktrunk installations and worktrees are not removed by the installer.

## Zsh layout

```text
modules/zsh/
├── files/.config/zsh/
│   ├── platform/
│   │   ├── arch.zsh
│   │   └── macos.zsh
│   ├── shared.zsh
│   └── shared modules
├── files-arch/.zshrc
└── files-macos/.zshrc
```

The installer links the platform's `.zshrc` to `~/.zshrc`; shell startup does not need to detect the operating system.

## lsd

Configuration lives in `modules/lsd/files/.config/lsd`, symlinked to `~/.config/lsd` by the installer.
`colors.yaml` styles metadata; Zsh loads `ls-colors` for file-type colors.
`icons.yaml` uses the Nordic icon mappings from the local Yazi theme, with folder
mappings taking priority where lsd cannot distinguish a file name from a directory name.
These are static copies, not an automatic sync with Oil or Yazi.

lsd colors each icon together with its filename, rather than coloring icons separately.
Run `lsd` directly; no `ls` alias is installed.

## Notes

- Credentials and environment variables belong in `~/.env`, which is not tracked.
- Local application state should not be added to this repository.
