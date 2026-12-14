import assert from "node:assert/strict";
import { mkdtempSync, mkdirSync, realpathSync, writeFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { spawnSync } from "node:child_process";
import { test } from "node:test";

const aliases = path.resolve("modules/zsh/files/.config/zsh/aliases.zsh");

test("pi-sandbox creates once, reuses by path, and stops on failures", () => {
    // pi-sandbox resolves symlinks; macOS tmpdir is under the /var -> /private/var link.
    const root = realpathSync(mkdtempSync(path.join(tmpdir(), "sandbox-shell-")));
    try {
        const home = path.join(root, "home");
        const workspace = path.join(root, "project with spaces");
        mkdirSync(path.join(home, ".pi/agent"), { recursive: true });
        mkdirSync(workspace);
        writeFileSync(path.join(home, ".pi/agent/auth.json"), JSON.stringify({
            "openai-codex": { type: "oauth", accountId: "12345678-1234-1234-1234-123456789abc" },
        }));
        const run = (mode, cwd = workspace) => spawnSync("zsh", ["-f", "-c", `
            source "$ALIASES"
            sbx() {
                case "$1" in
                    ls)
                        [[ "$MODE" == list-fail ]] && return 8
                        [[ "$MODE" == reuse ]] && print -r -- "$EXPECTED"
                        return 0 ;;
                    create)
                        print -r -- "CREATE:$argv[-1]"
                        [[ "$MODE" == create-fail ]] && return 9
                        return 0 ;;
                    run) print -r -- "RUN:$3" ;;
                esac
            }
            pi-sandbox
        `], { cwd, encoding: "utf8", env: { ...process.env, HOME: home, PI_CODING_AGENT_DIR: "", ALIASES: aliases, MODE: mode, EXPECTED: expected } });
        let expected = "";
        const created = run("create");
        assert.equal(created.status, 0, created.stderr);
        assert.ok(created.stdout.includes(`CREATE:${workspace}`));
        expected = created.stdout.match(/RUN:(.+)/)[1];
        const reused = run("reuse");
        assert.equal(reused.status, 0, reused.stderr);
        assert.equal(reused.stdout.trim(), `RUN:${expected}`);
        for (const mode of ["list-fail", "create-fail"]) {
            const failed = run(mode);
            assert.notEqual(failed.status, 0);
            assert.doesNotMatch(failed.stdout, /RUN:/);
        }
        assert.notEqual(run("create", home).status, 0);
        assert.notEqual(run("create", "/").status, 0);
    } finally {
        rmSync(root, { recursive: true, force: true });
    }
});
