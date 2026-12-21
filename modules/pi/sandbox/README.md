# Pi sandbox image and workers sandbox

Build from the repository root:

```bash
docker build --pull --no-cache -t pi-sandbox:verify -f modules/pi/sandbox/Dockerfile .
docker save pi-sandbox:verify -o /tmp/pi-sandbox.tar
sbx template load /tmp/pi-sandbox.tar
```

The image clones the public dotfiles repository from GitHub (`--build-arg DOTFILES_REF=<branch>` picks another branch) and runs `install.sh --sandbox-only`, so it holds pushed configuration only. It contains no authentication. `.dockerignore` excludes the whole build context. Docker Sandboxes has its own image store, so rebuild and reload when changing the image. Existing sandboxes do not pick up image or kit changes.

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

Build and load the image as above, then create the sandbox and log in to Pi inside it:

```bash
sbx create --name pi-workers -t pi-sandbox:verify --pull never \
  --skills off --static-mcp none \
  shell "$HOME/projects"
sbx run --name pi-workers
# inside: run `pi`, then `/login` and choose Anthropic; exit when done
```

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
