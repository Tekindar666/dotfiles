import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";

const root = fileURLToPath(new URL("../", import.meta.url));
const installer = path.join(root, "install.sh");

function fixture(t) {
    const temporary = fs.mkdtempSync(path.join(os.tmpdir(), "sandbox-install-"));
    t.after(() => fs.rmSync(temporary, { recursive: true, force: true }));
    const home = path.join(temporary, "home");
    const bin = path.join(temporary, "bin");
    fs.mkdirSync(home);
    fs.mkdirSync(bin);
    const stub = (name, body) => fs.writeFileSync(path.join(bin, name), `#!/bin/sh\n${body}\n`, { mode: 0o755 });
    for (const name of ["npm", "pnpm", "pi", "git", "curl"]) stub(name, "exit 99");
    stub("uname", "printf 'Linux\\n'");
    fs.symlinkSync(process.execPath, path.join(bin, "node"));
    const run = (...args) => spawnSync("/bin/bash", [installer, ...args], {
        cwd: root,
        env: { ...process.env, HOME: home, XDG_CONFIG_HOME: path.join(home, ".config"), PATH: `${bin}:/usr/bin:/bin` },
        encoding: "utf8",
    });
    return { home, bin, stub, run, agent: path.join(home, ".pi/sandbox-agent") };
}

function succeeds(result) {
    assert.equal(result.status, 0, result.stdout + result.stderr);
}

test("sandbox setup links only the selected configuration without installing tools", (t) => {
    const f = fixture(t);
    const result = f.run("--sandbox-only");
    succeeds(result);
    assert.match(result.stdout, /PI_CODING_AGENT_DIR=/);
    const settings = JSON.parse(fs.readFileSync(path.join(f.agent, "settings.json"), "utf8"));
    const shared = JSON.parse(fs.readFileSync(path.join(root, "modules/pi/files/.pi/agent/settings.json"), "utf8"));
    assert.equal(settings.defaultModel, shared.defaultModel);
    assert.deepEqual(settings.packages, shared.packages);
    assert.deepEqual(settings.extensions, ["-builtin:mcp"]);
    assert.equal(settings.deviceId, undefined);
    assert.equal(settings.lastChangelogVersion, undefined);
    assert.deepEqual(fs.readdirSync(path.join(f.agent, "extensions")), ["custom-header.ts", "exit.ts", "handoff.ts"]);
    assert.deepEqual(fs.readdirSync(path.join(f.agent, "prompts")), ["doc.md", "review.md"]);
    for (const name of ["AGENTS.md", "keybindings.json", "zentui.json", "themes/nordic.json", "skills/grill-me"]) {
        assert.ok(fs.lstatSync(path.join(f.agent, name)).isSymbolicLink());
        assert.ok(fs.existsSync(path.join(f.agent, name)));
    }
    for (const name of ["mcp.json", "auth.json", "models.json"]) assert.ok(!fs.existsSync(path.join(f.agent, name)));
    for (const name of [".config", ".zshrc", ".gitconfig", ".pi/agent"]) assert.ok(!fs.existsSync(path.join(f.home, name)));
});

test("reruns preserve runtime state and the normal Pi profile", (t) => {
    const f = fixture(t);
    const normal = path.join(f.home, ".pi/agent");
    fs.mkdirSync(normal, { recursive: true });
    fs.writeFileSync(path.join(normal, "settings.json"), "personal settings");
    succeeds(f.run("--sandbox-only"));
    for (const name of ["auth.json", "trust.json", "sessions/session.jsonl"]) {
        const target = path.join(f.agent, name);
        fs.mkdirSync(path.dirname(target), { recursive: true });
        fs.writeFileSync(target, `local ${name}`);
    }
    const before = fs.readdirSync(f.agent);
    succeeds(f.run("--sandbox-only"));
    assert.deepEqual(fs.readdirSync(f.agent), before);
    for (const name of ["auth.json", "trust.json", "sessions/session.jsonl"]) {
        assert.equal(fs.readFileSync(path.join(f.agent, name), "utf8"), `local ${name}`);
    }
    assert.equal(fs.readFileSync(path.join(normal, "settings.json"), "utf8"), "personal settings");
});

test("missing prerequisites fail before changing HOME", (t) => {
    const f = fixture(t);
    fs.unlinkSync(path.join(f.bin, "pi"));
    const result = f.run("--sandbox-only");
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /Install these tools.*pi/);
    assert.deepEqual(fs.readdirSync(f.home), []);
});

test("old Node fails before changing HOME", (t) => {
    const f = fixture(t);
    fs.unlinkSync(path.join(f.bin, "node"));
    f.stub("node", "exit 1");
    const result = f.run("--sandbox-only");
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /Node.js 22.19/);
    assert.deepEqual(fs.readdirSync(f.home), []);
});

test("unsupported platforms and conflicting flags fail before changing HOME", (t) => {
    const f = fixture(t);
    for (const flag of ["--pi-only", "--skip-packages"]) {
        assert.notEqual(f.run("--sandbox-only", flag).status, 0);
        assert.notEqual(f.run(flag, "--sandbox-only").status, 0);
    }
    f.stub("uname", "printf 'Darwin\\n'");
    const result = f.run("--sandbox-only");
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /existing Linux sandbox/);
    assert.deepEqual(fs.readdirSync(f.home), []);
});

test("sandbox setup refuses resource-directory symlinks", (t) => {
    const f = fixture(t);
    fs.mkdirSync(f.agent, { recursive: true });
    fs.symlinkSync(path.join(root, "modules/pi/files/.pi/agent/extensions"), path.join(f.agent, "extensions"));
    const result = f.run("--sandbox-only");
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /Refusing to modify linked sandbox directory/);
    assert.deepEqual(fs.readdirSync(f.agent), ["extensions"]);
});

test("sandbox setup refuses a profile symlink into another directory", (t) => {
    const f = fixture(t);
    const other = path.join(f.home, "personal-agent");
    fs.mkdirSync(other);
    fs.mkdirSync(path.dirname(f.agent), { recursive: true });
    fs.symlinkSync(other, f.agent);
    const result = f.run("--sandbox-only");
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /Refusing to modify linked sandbox profile/);
    assert.deepEqual(fs.readdirSync(other), []);
});

test("changed generated settings are backed up without touching linked sources", (t) => {
    const f = fixture(t);
    succeeds(f.run("--sandbox-only"));
    fs.writeFileSync(path.join(f.agent, "settings.json"), "custom configuration");
    succeeds(f.run("--sandbox-only"));
    const backup = fs.readdirSync(f.agent).find((name) => name.startsWith("settings.json.backup."));
    assert.ok(backup);
    assert.equal(fs.readFileSync(path.join(f.agent, backup), "utf8"), "custom configuration");
    fs.unlinkSync(path.join(f.agent, "settings.json"));
    const source = path.join(f.home, "other-settings.json");
    fs.writeFileSync(source, "do not overwrite");
    fs.symlinkSync(source, path.join(f.agent, "settings.json"));
    succeeds(f.run("--sandbox-only"));
    assert.equal(fs.readFileSync(source, "utf8"), "do not overwrite");
    assert.ok(!fs.lstatSync(path.join(f.agent, "settings.json")).isSymbolicLink());
});

test("pi-only still links the complete personal configuration", (t) => {
    const f = fixture(t);
    succeeds(f.run("--pi-only"));
    const normal = path.join(f.home, ".pi/agent");
    for (const name of ["settings.json", "mcp.json", "extensions"]) {
        assert.equal(fs.readlinkSync(path.join(normal, name)), path.join(root, "modules/pi/files/.pi/agent", name));
    }
    assert.ok(!fs.existsSync(f.agent));
});

test("help documents sandbox-only without changing HOME", (t) => {
    const f = fixture(t);
    const result = f.run("--help");
    succeeds(result);
    assert.match(result.stdout, /--sandbox-only/);
    assert.deepEqual(fs.readdirSync(f.home), []);
});
