# Pi configuration

Personal Pi configuration lives in the `pi` module: `modules/pi/files/.pi/agent/`; `modules/pi/files/.pi/web-search.json` disables the web search curator. This is a cleaned snapshot from the private `pi-config` repository, not an import of its history. Former-company integrations, skills, the QA prompt, and the inactive learner profile are excluded.

## Install or migrate

Install the Pi CLI separately (see <https://pi.dev>), then run:

```bash
./install.sh --pi-only
```

The `pi` module of the normal installer creates the same Pi links (the global Git ignore comes from the `git` module). `--pi-only` skips system packages, terminal configuration, and TPM. It links individual configuration files and resource directories into `~/.pi`, and the global Git ignore into `${XDG_CONFIG_HOME:-~/.config}/git/ignore`. Existing regular files/directories get timestamped backups; existing symlinks are repointed. Retired `APPEND_SYSTEM.md` and `subagents.json` links are removed only when owned by this checkout or the previous linked agent directory. Local files and unrelated links remain untouched.

Credentials, sessions, trust decisions, installed packages, and other runtime state remain local. Existing installed packages are not deleted, but only configured packages are loaded. Pi restores missing configured packages using `pnpm`; authenticate using `/login` on a new machine. MCP credentials remain machine-local.

Restart Pi after migration so previously loaded integrations are unloaded. Do not delete the previous checkout or archive its remote until the new configuration has been verified. The old repository should remain private because its history contains company-specific material.

## Inside a Docker sandbox

Host-side sandbox installation and the Dockerfile are separate from this installer. Inside an existing Linux sandbox, with this checkout available, run:

```bash
./install.sh --sandbox-only
PI_CODING_AGENT_DIR="$HOME/.pi/sandbox-agent" pi
```

The Dockerfile must provide Bash, Node.js 22.19 or newer, npm, pnpm, Pi, Git, and curl on `PATH`. The flag checks these prerequisites before changing configuration. It does not install packages, create a VM, configure networking, or prove that the current machine is isolated. Do not run it on the host expecting it to create isolation.

This mode configures a separate profile at `~/.pi/sandbox-agent`, leaving `~/.pi/agent` and host dotfiles untouched. Set `PI_CODING_AGENT_DIR` to that absolute path in the sandbox environment to use plain `pi`; without it, Pi uses its normal profile. Run the installer as the same user that will run Pi, not as root on behalf of that user.

The profile includes:

- Shared model, UI, and pinned package preferences, with device/changelog state omitted.
- Shared instructions, keybindings, Zentui preferences, and the Nordic theme.
- The custom header, exit, and handoff extensions; no host tmux or Workmux integration.
- The review and documentation prompts; no automatic PR workflow.
- The codebase-research, grill-me, retro, and system-design skills.

`settings.json` is generated from the shared settings on each installer run; edit the shared configuration rather than this generated file. Selected resources are symlinked individually, so the checkout must remain accessible at the same path inside the sandbox. Changed regular configuration files are backed up before replacement. Unchanged settings do not produce extra backups. Credentials, sessions, and trust decisions in the sandbox profile survive reruns.

Personal MCP configuration is not linked, and built-in MCP is disabled by default. Trusted project settings or later configuration changes can enable integrations; this profile is a convenience, not a security policy. Extra resources already present in the profile are not deleted. Use a fresh sandbox and profile rather than copying a personal Pi home directory.

Keep Neovim, tmux, and authenticated Git operations on the homelab host. Share only the project checkout with the sandbox; run Pi, project commands, tests, and preview servers inside. Disable SSH-agent forwarding in the host's Docker Sandbox configuration, and do not share host sockets, credential directories, or project secrets. This flag cannot enforce those host-side boundaries. Git is available inside for inspecting changes, but host-only Git authentication does not prevent the agent from modifying a shared `.git` directory.

Provider authentication and preview port publishing are not configured by this mode. Do not bake credentials into an image. Any credentials placed inside the VM are readable there. See the [Codex host-side proxy experiment](../modules/pi/sandbox/README.md) for the kit, account-claim helper, and live verification steps. Its offline checks pass; real proxy requests and refresh still require verification.

Validate the installer without running Docker or authenticating:

```bash
node --test tests/sandbox-install.test.mjs
```

These tests use temporary homes and stubbed prerequisites. They cover configuration selection, reruns, preservation of local state, early failures, and the existing `--pi-only` path. They do not validate a real Docker Sandbox, provider connection, or preview server.

## Personal workflow

- `AGENTS.md` owns pairing, safety, validation, and delivery rules.
- Local skills cover codebase research, workflow retrospectives, Workmux, and worktrees. The web-access package also provides the librarian skill.
- `/auto` delegates the agreed implementation through a draft PR without relaxing those rules.
- Quickfix is the guided-reading default; Harpoon remains personal bookmarks unless explicitly requested.
- `session-workflow.ts` mirrors session names into tmux and sends completion notifications; Workmux owns its status integration.
- Theme, keybindings, Zentui preferences, and general MCP connections are retained.

## Neovim bridge

The Neovim companion extension has been removed. Restart Pi to unload the bridge from existing sessions.

## Validation

```bash
bash tests/pi-install-smoke.sh
node --test tests/*.test.mjs
nvim --headless -u NONE -l tests/nvim-pi.lua
```

The Pi extension tests require the globally installed `@earendil-works/pi-coding-agent` and its dependencies. If the shell sets a different npm prefix, use the prefix containing that installation, e.g. `npm_config_prefix="$HOME/.local" node --test tests/*.test.mjs`.

Installer tests use temporary homes, exercise migration and reruns, and check that private state survives. Extension tests cover fork quoting, bridge communication, and tmux session behavior; they do not authenticate providers or exercise live external MCP services. The full dotfiles install tests also run the Pi installer checks on macOS and Arch.
