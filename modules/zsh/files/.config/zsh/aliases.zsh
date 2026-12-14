# Aliases and functions (non-project-specific)

alias lg='lazygit'
alias wm='workmux'

# This file lives in modules/zsh/files/.config/zsh/; the sandbox lives in modules/pi/sandbox/.
_PI_SANDBOX_DIR="${${(%):-%x}:A:h:h:h:h:h}/pi/sandbox"

pi-sandbox() {
    if (( $# )); then
        print -u2 'Usage: pi-sandbox (shares the current directory)'
        return 1
    fi
    local workspace="${PWD:A}" name payload existing
    if [[ "$workspace" == / || "$workspace" == "${HOME:A}" ]]; then
        print -u2 'Refusing to share your home directory or filesystem root.'
        return 1
    fi
    name=$(node -e 'const c = require("node:crypto"); const p = process.argv[1]; const label = require("node:path").basename(p).toLowerCase().replace(/[^a-z0-9-]/g, "-").slice(0, 32); console.log("pi-" + label + "-" + c.createHash("sha256").update(p).digest("hex").slice(0, 16));' "$workspace") || return
    existing=$(sbx ls -q) || return
    if ! print -r -- "$existing" | command grep -Fxq -- "$name"; then
        payload=$(node "$_PI_SANDBOX_DIR/codex-account.mjs" \
            --from-pi "${PI_CODING_AGENT_DIR:-$HOME/.pi/agent}/auth.json") || return
        print -r -- "Creating $name with read/write access to $workspace"
        sbx create --name "$name" --pull never \
            --skills off --static-mcp none \
            --kit-arg "account_payload=$payload" \
            "$_PI_SANDBOX_DIR/codex-proxy" "$workspace" || return
    fi
    sbx run --name "$name"
}
