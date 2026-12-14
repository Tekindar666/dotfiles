import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { accountIdFromPi, accountPayload } from "../modules/pi/sandbox/codex-account.mjs";

const root = fileURLToPath(new URL("../", import.meta.url));
const accountId = "00000000-0000-4000-8000-000000000000";
const helper = path.join(root, "modules/pi/sandbox/codex-account.mjs");

function decode(payload) {
    return JSON.parse(atob(payload));
}

test("account claim contains only the account ID, not token material", () => {
    assert.deepEqual(decode(accountPayload(accountId)), {
        "https://api.openai.com/auth": { chatgpt_account_id: accountId },
    });
    assert.match(accountPayload(accountId), /^[A-Za-z0-9+/]+$/);
});

test("account claim rejects tokens, emails, missing IDs, and shell/YAML input", () => {
    for (const value of [undefined, "", "user@example.com", "header.payload.signature", "a\ncommand: bad", "$(whoami)"]) {
        assert.throws(() => accountPayload(value));
    }
});

test("optional Pi import extracts only the legacy account ID", () => {
    assert.equal(accountIdFromPi({ "openai-codex": { type: "oauth", accountId, access: "real-access", refresh: "real-refresh" } }), accountId);
    const token = `header.${accountPayload(accountId)}.private-signature`;
    assert.equal(accountIdFromPi({ "openai-codex": { type: "oauth", access: token } }), accountId);
    assert.throws(() => accountIdFromPi({ openai: { type: "oauth" } }));
    assert.throws(() => accountIdFromPi({ "openai-codex": { type: "oauth", access: "invalid" } }));
});

test("helper prints no token values or source JSON on success or failure", (t) => {
    const temporary = fs.mkdtempSync(path.join(os.tmpdir(), "pi-codex-account-"));
    t.after(() => fs.rmSync(temporary, { recursive: true, force: true }));
    const source = path.join(temporary, "auth.json");
    fs.writeFileSync(source, JSON.stringify({ "openai-codex": { type: "oauth", accountId, access: "secret-access", refresh: "secret-refresh" } }));
    const result = spawnSync(process.execPath, [helper, "--from-pi", source], { encoding: "utf8" });
    assert.equal(result.status, 0);
    assert.deepEqual(decode(result.stdout.trim()), decode(accountPayload(accountId)));
    assert.doesNotMatch(result.stdout + result.stderr, /secret-access|secret-refresh/);
    fs.writeFileSync(source, "malformed-secret-access");
    const failed = spawnSync(process.execPath, [helper, "--from-pi", source], { encoding: "utf8" });
    assert.equal(failed.status, 1);
    assert.equal(failed.stdout, "");
    assert.doesNotMatch(failed.stderr, /malformed-secret-access/);
});

test("environment input works without opening an auth file", () => {
    const result = spawnSync(process.execPath, [helper], { env: { ...process.env, CHATGPT_ACCOUNT_ID: accountId }, encoding: "utf8" });
    assert.equal(result.status, 0);
    assert.equal(result.stdout.trim(), accountPayload(accountId));
});

test("kit uses OAuth-only sentinel credentials at the sandbox profile path", () => {
    const spec = fs.readFileSync(path.join(root, "modules/pi/sandbox/codex-proxy/spec.yaml"), "utf8");
    assert.match(spec, /service: openai/);
    assert.match(spec, /path: \/home\/agent\/\.pi\/sandbox-agent\/auth.json/);
    assert.match(spec, /eyJhbGciOiJub25lIn0\.\$\{\{ kit\.args\.account_payload \}\}\.proxy-managed/);
    assert.match(spec, /access: "\{\{\.AccessToken\}\}"/);
    assert.match(spec, /refresh: "\{\{\.RefreshToken\}\}"/);
    assert.match(spec, /expires: "\{\{\.ExpiresAt\}\}"/);
    assert.doesNotMatch(spec, /--transport/);
    assert.doesNotMatch(spec, /passthrough: true|apiKey:|OPENAI_API_KEY|accountId:/);
});

test("sbx validates the kit and rejects missing or malformed arguments", (t) => {
    if (spawnSync("sbx", ["--version"]).error?.code === "ENOENT") {
        t.skip("sbx is not installed");
        return;
    }
    const args = ["kit", "validate", path.join(root, "modules/pi/sandbox/codex-proxy"), "--offline"];
    const valid = spawnSync("sbx", [...args, "--kit-arg", `account_payload=${accountPayload(accountId)}`], { encoding: "utf8" });
    assert.equal(valid.status, 0, valid.stdout + valid.stderr);
    assert.notEqual(spawnSync("sbx", args).status, 0);
    assert.notEqual(spawnSync("sbx", [...args, "--kit-arg", "account_payload=invalid.payload"]).status, 0);
});
