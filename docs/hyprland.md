# Hyprland desktop

The Arch desktop session is split into modules:

| module | what it does |
|---|---|
| hyprland | links `~/.config/hypr` (Hyprland, Hyprpaper, wallpapers); requires ags, fcitx5, and vicinae |
| ags | links `~/.config/ags` (bar, panels, notification daemon and center) |
| vicinae | installs the Vicinae launcher |
| sddm | installs the Nord login theme into system folders |
| handy | installs Handy speech-to-text (both platforms) |

## Session

The session expects Hyprland with Lua configuration support plus Hyprpaper, AGS (Astal), Vicinae,
NetworkManager Applet, Blueman, Fcitx5 with Rime (the `rime` module), Handy, and the GNOME PolicyKit agent.
AGS provides the notification daemon and center. Reload or restart the session after changes.

The display uses the connected monitor's preferred mode and 1.5× scaling, which suits single-monitor
desktops and laptops. Keep machine-specific display settings in
`modules/hyprland/files/.config/hypr/modules/monitors.lua`; the tracked file is the default.

## Services and hardware

- On a fresh machine, enable the `NetworkManager` and `bluetooth` services if needed
  (`sudo systemctl enable --now NetworkManager bluetooth`). Don't enable a competing network manager.
- PipeWire and WirePlumber provide audio.
- Laptop screen brightness uses `brightnessctl`. Desktop monitors use `ddcutil`, which needs
  compatible hardware and I2C permissions.

## Wallpaper

The wallpaper is `modules/hyprland/files/.config/hypr/assets/ign_unsplash44.png`, set in
`hyprpaper.conf`. The SDDM theme uses `assets/nord_mountains.png` as its background.

## Shortcuts and apps

- Vicinae starts with Hyprland. `Super+Space` toggles the launcher and `Super+V` opens clipboard history.
  Vicinae keeps its own clipboard history. `wl-clipboard` (in `core`) stays available for terminal commands.
- `Super+R` toggles Handy transcription.
- `Super+B` opens Zen Browser, which is a manual install.

## SDDM theme

The `sddm` module has no links. Its step installs `Main.qml`, `metadata.desktop`, and `background.png` into
`/usr/share/sddm/themes/nord-mountains/` and `zz-dotfiles-theme.conf` into `/etc/sddm.conf.d/` with
`sudo install`. It skips when SDDM is not installed, and does nothing (and never calls `sudo`) when the
installed files already match. `./install.sh apply --dry-run --modules sddm` prints the commands without
running them. The module doesn't install the `sddm` package or enable its service.

## Migrating from hyprland-dotfiles

Existing `~/.config/hypr` and `~/.config/ags` links point into `~/hyprland-dotfiles`, not this repo. The
TUI doesn't preselect these modules, so turn hyprland (and sddm if wanted) on by hand on the first run.
The old links show as conflicts: the installer renames them to `<path>.backup.<timestamp>`, then links
into this repo. Old Waybar, Dunst, and Rofi links are left alone; remove them by hand if you like.
