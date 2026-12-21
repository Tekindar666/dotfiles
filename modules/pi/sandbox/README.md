# Pi sandbox image, workers sandbox, and Codex proxy experiment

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

Untested: Pi's Anthropic login inside the VM, Git worktrees through the shared folder, and `sbx exec` inside rex tabs. Dependencies installed on macOS, such as native Node modules, may not run in the Linux VM; installing them from inside the VM can break them for the host.

## Codex proxy experiment

## Status and limits

`codex-proxy/spec.yaml` is an experimental v2 kit for the installed `sbx` CLI. It uses the legacy `openai-codex` Pi provider, not the newer `openai` provider. Docker's host-side Codex OAuth login does not supply the newer provider's direct-API grant.

The kit has been validated offline. The image's Pi accepts its fake JWT credential shape and parses a mocked token-refresh response. These checks do not establish that a real OpenAI request or host-side refresh works. Complete the live checks below before relying on credential isolation.

The account UUID is identifying metadata, not a credential, and is visible inside this sandbox. It is supplied at runtime and must match the account used for the host-side OpenAI login. Never commit your UUID, tokens, auth files, or generated personal kit configuration.

## Host preparation

Run on the host, not in the image:

```bash
sbx login
sbx settings set ssh.agentForwardingEnabled false
sbx daemon restart
sbx secret set openai --oauth
```

The last command is only necessary if you have not already completed that host-side login. Do not run Pi's `/login` inside the sandbox. Do not mount your host Pi home or SSH sockets.

## Generate the account claim

Pi decodes `chatgpt_account_id` from the access token before making a request. Docker normally supplies an opaque sentinel, which Pi cannot decode. This kit instead declares a fake JWT-shaped sentinel containing only the account UUID. It has no real signature or authorization power; the host proxy must replace it for requests to `chatgpt.com`.

Choose one of these host-side methods.

### Enter the account UUID

```bash
printf 'ChatGPT account UUID: '
read -r CHATGPT_ACCOUNT_ID
export CHATGPT_ACCOUNT_ID
payload=$(node modules/pi/sandbox/codex-account.mjs)
```

This is the ChatGPT account UUID, not your email, an API project ID, or a token.

### Extract only the ID from an existing legacy Pi login

If your host already has an `openai-codex` login, you may explicitly let the helper read that auth file:

```bash
payload=$(node modules/pi/sandbox/codex-account.mjs --from-pi "$HOME/.pi/agent/auth.json")
```

The helper emits only a newly encoded account claim. It never copies or prints access or refresh tokens. It cannot use a newer `openai` login as a substitute. No host credential files are read automatically by the kit or installer.

Stop if generation fails; do not supply an empty payload or paste a real token as a kit argument.

## Validate and create a separate sandbox

```bash
sbx kit validate ./modules/pi/sandbox/codex-proxy --offline \
  --kit-arg account_payload="$payload"

sbx create --name pi-proxy-test --pull never \
  --skills off --static-mcp none \
  --kit-arg account_payload="$payload" \
  ./modules/pi/sandbox/codex-proxy
```

Approve the kit's request to use the host's OpenAI OAuth credential for the declared OpenAI hosts. The kit declares no API-key fallback. Check the approval instead of blindly approving additional domains.

No workspace path is supplied to `sbx create`, so this test sandbox has no host project mount. It leaves `pi-test` untouched. Shared skills and MCP gateway connections are disabled for this test. No preview ports are published.

Network declarations permit the credential endpoints and npm downloads. They do not, by themselves, prove all other traffic is denied: host governance still applies. This experiment does not configure a production network policy or protect private homelab services.

The default model is `gpt-5.6-luna`, present in the tested image's legacy provider catalog. Supply `--kit-arg model=<model-id>` at creation if your subscription needs another model. The image can also be overridden with `--kit-arg image=<loaded-image-tag>`.

## Check placeholder credentials without printing them

```bash
sbx exec pi-proxy-test node -e '
const fs = require("node:fs");
const assert = require("node:assert/strict");
const auth = JSON.parse(fs.readFileSync(process.env.PI_CODING_AGENT_DIR + "/auth.json", "utf8"));
const credential = auth["openai-codex"];
assert.deepEqual(Object.keys(auth), ["openai-codex"]);
assert.equal(credential.type, "oauth");
assert.match(credential.access, /^eyJhbGciOiJub25lIn0\.[A-Za-z0-9+/]+\.proxy-managed$/);
assert.equal(credential.refresh, "oai-ort01-proxy-managed");
assert.equal(typeof credential.expires, "number");
assert.ok(!process.env.SSH_AUTH_SOCK);
console.log("Only expected placeholder credentials are present; no SSH agent is forwarded");
'
```

Run this before sending a prompt and again after the refresh test. Do not print `auth.json` or run credential-printing commands for troubleshooting.

## Live model test

This consumes a small amount of your subscription allowance. It disables tools and optional resources for the first request:

```bash
sbx exec pi-proxy-test pi \
  --provider openai-codex --model gpt-5.6-luna \
  --no-tools --no-extensions --no-skills --no-themes \
  --no-prompt-templates --no-context-files --no-session \
  -p 'Reply with exactly: proxy-ok'
```

Expect `proxy-ok`. Pi uses its default transport; the tested Pi 1.7.0 CLI does not support a `--transport` option.

If this fails, stop and inspect the error. A `ready` result from `pi auth check` proves credential resolution only, not a successful proxy request. Do not fix a failure by copying real credentials into the VM or enabling OAuth `passthrough`.

## Live refresh test

Only after the first model request succeeds, expire the sandbox's placeholder credential:

```bash
sbx exec pi-proxy-test node -e '
const fs = require("node:fs");
const file = process.env.PI_CODING_AGENT_DIR + "/auth.json";
const auth = JSON.parse(fs.readFileSync(file, "utf8"));
if (!auth["openai-codex"]?.access?.endsWith(".proxy-managed")) process.exit(1);
auth["openai-codex"].expires = 0;
fs.writeFileSync(file, JSON.stringify(auth));
'
```

Repeat the live model test and the placeholder check. This exercises Pi's expired-credential path through the proxy; it does not necessarily force rotation of a still-valid host token. Successful long-running operation still needs testing across actual host-token expiry.

For an interactive session using the kit's configured provider and model:

```bash
sbx run --name pi-proxy-test
```

## Local checks

```bash
node --test tests/sandbox-*.test.mjs
```

The kit validation test is skipped if `sbx` is not installed. No test reads real host credentials or sends live OpenAI requests.

## References

- [Docker credential management](https://docs.docker.com/ai/sandboxes/configuration/credentials/)
- [Docker Codex authentication](https://docs.docker.com/ai/sandboxes/agents/codex/)
- [Docker's reference Codex kit](https://github.com/docker/sbx-kits-contrib/blob/main/codex/spec.yaml)
- [Kit v2 format](https://github.com/docker/sbx-kits-contrib/blob/main/spec/SPEC-v2.md)
