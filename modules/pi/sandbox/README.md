# Pi workers sandbox

## Workers sandbox

`pi-workers` is one long-lived sandbox for Orchestrator workers. It shares `~/projects` read-write at the same absolute path, so every worktree and run folder under it is visible to all workers. Interactive Pi sessions stay on the host.

Run once on the host:

```bash
brew trust docker/tap
brew install docker/tap/sbx
sbx login
sbx settings set ssh.agentForwardingEnabled false
sbx daemon restart
sbx policy init balanced
```

On Arch Linux, `sbx` isn't officially supported, but the AUR package `docker-sbx-bin` repackages Docker's official Linux tarball. It needs KVM (`/dev/kvm`) and a Secret Service keyring such as gnome-keyring, where `sbx` stores the Docker login:

```bash
yay -S docker-sbx-bin
```

If the keyring is still locked after a reboot (for example, when you only connect over SSH), `sbx` fails with "keychain is locked" until you log in to the desktop once.

Create the sandbox. Keep the folder name lowercase, `~/projects`, on every machine: the VM is case-sensitive, and git worktrees record the path they were created with.

```bash
sbx create --name pi-workers --skills off --static-mcp none shell "$HOME/projects"
```

The `shell` template has no Node.js, and Balanced blocks `deb.debian.org`, so install Node from nodejs.org. Its `libatomic1` dependency comes from the allowed `dhi.io` repository. Pick the current LTS version from <https://nodejs.org/dist/index.json>; Pi needs 22.19 or newer.

```bash
sbx exec pi-workers bash -lc '
set -e
v=v26.15.1
sudo apt-get update -qq || true
sudo apt-get install -y -qq libatomic1
sudo mkdir -p /opt/node && sudo chown agent:agent /opt/node
arch=$(uname -m | sed "s/x86_64/x64/; s/aarch64/arm64/")
curl -fsSL "https://nodejs.org/dist/$v/node-$v-linux-$arch.tar.gz" | tar -xz -C /opt/node --strip-components=1
echo "export PATH=/opt/node/bin:\$PATH" | sudo tee -a /etc/sandbox-persistent.sh
echo "export PI_CODING_AGENT_DIR=/home/agent/.pi/sandbox-agent" | sudo tee -a /etc/sandbox-persistent.sh'

sbx exec pi-workers bash -lc '
set -e
npm install --global --ignore-scripts pnpm @earendil-works/pi-coding-agent
git clone https://github.com/Tekindar666/dotfiles.git ~/dotfiles
~/dotfiles/install.sh --sandbox-only'
```

`apt-get update` reports errors for the blocked Debian mirrors; that's expected. `/etc/sandbox-persistent.sh` is sourced by every Bash inside the sandbox.

Log in to Pi inside the sandbox: run `sbx exec -it pi-workers bash -lc pi`, then `/login` and choose Anthropic. Check it with `sbx exec pi-workers bash -lc 'pi -p "reply with ok"'`.

Workers commit, push their task branch, and open PRs. Create a fine-grained GitHub token with Contents and Pull requests set to read and write for the repositories workers may use, and store it on the host, scoped to this sandbox. `sbx` prompts for the value; the proxy adds it to GitHub requests, and the VM only sees a placeholder:

```bash
sbx secret set github --sandbox pi-workers
```

There is no SSH inside the VM, so rewrite SSH remotes to HTTPS and set the commit identity:

```bash
sbx exec pi-workers bash -lc '
git config --global user.name "Edward Tan"
git config --global user.email "edwardjtan.dev@gmail.com"
git config --global url."https://github.com/".insteadOf "git@github.com:"'
```

Docker Sandboxes also places an `AGENTS.md` about the sandbox environment above the shared folder (`/Users/<you>/AGENTS.md` inside the VM). Pi loads it as context for workers.

The Pi login is stored inside the VM. A worker could read it, which is an accepted trade-off. It survives `sbx stop`, but `sbx rm` deletes it. Don't copy the host `auth.json` in: refresh tokens can be single-use, and the host and sandbox would invalidate each other. Don't save the sandbox as a template after logging in; templates capture the token.

The Balanced policy blocks destinations outside its baseline and records an approval request; the blocked request fails immediately. Workers don't do web research. Review traffic with `sbx policy log pi-workers` and pending approvals with `sbx policy approval ls`.

Workers pick up configuration only after you push it. Update the sandbox's clone, discarding any local edits made inside the VM:

```bash
sbx exec pi-workers bash -lc 'cd ~/dotfiles && git fetch && git reset --hard origin/main && ./install.sh --sandbox-only'
```

Update Pi itself with `sbx exec pi-workers bash -lc 'npm install --global --ignore-scripts @earendil-works/pi-coding-agent'`. Both updates survive restarts but not `sbx rm`.

Dependencies in a worker's worktree are installed only inside the VM, by the worker. Native packages built there don't run on macOS, and host-built ones don't run in the VM, so a repo's `setup.sh` must not install dependencies. Your main checkout keeps its own host install. To try a worker's result, run it inside the VM, listening on `0.0.0.0`, and publish its port:

```bash
sbx exec -w "$dir" pi-workers bash -lc 'pnpm dev --host 0.0.0.0'
sbx port publish pi-workers 3000:3000  # from another terminal; host:sandbox
```

Installs inside the VM write through the shared folder, which is slower than a local disk.

Untested: Pi's Anthropic login inside the VM, Git worktrees through the shared folder, and `sbx exec` inside rex tabs.

## References

- [Docker Sandboxes usage](https://docs.docker.com/sandboxes-cli/usage/)
- [Security model](https://docs.docker.com/sandboxes/security/)
- [Local network policy](https://docs.docker.com/ai-governance/local/)

## Local checks

```bash
node --test tests/sandbox-*.test.mjs
```
