import { readFileSync } from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";

export function accountPayload(accountId) {
    if (typeof accountId !== "string" || !/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(accountId)) {
        throw new Error("Provide your ChatGPT account UUID, not an access token or email address.");
    }
    return Buffer.from(JSON.stringify({
        "https://api.openai.com/auth": { chatgpt_account_id: accountId },
    })).toString("base64").replace(/=+$/, "");
}

export function accountIdFromPi(auth) {
    const credential = auth["openai-codex"];
    if (credential?.type !== "oauth") {
        throw new Error("No legacy openai-codex login found. Supply CHATGPT_ACCOUNT_ID instead.");
    }
    if (credential.accountId) return credential.accountId;
    try {
        const payload = JSON.parse(Buffer.from(credential.access.split(".")[1], "base64url").toString("utf8"));
        const accountId = payload["https://api.openai.com/auth"]?.chatgpt_account_id;
        if (accountId) return accountId;
    } catch {}
    throw new Error("Could not find the ChatGPT account ID. Supply CHATGPT_ACCOUNT_ID instead.");
}

if (process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href) {
    try {
        const args = process.argv.slice(2);
        let accountId;
        if (args.length === 0) {
            accountId = process.env.CHATGPT_ACCOUNT_ID;
        } else if (args.length === 2 && args[0] === "--from-pi") {
            const auth = JSON.parse(readFileSync(args[1], "utf8"));
            accountId = accountIdFromPi(auth);
        } else {
            throw new Error("Usage: CHATGPT_ACCOUNT_ID=<uuid> node modules/pi/sandbox/codex-account.mjs | node modules/pi/sandbox/codex-account.mjs --from-pi /absolute/path/to/auth.json");
        }
        process.stdout.write(`${accountPayload(accountId)}\n`);
    } catch {
        process.stderr.write("Could not generate account claim. Set CHATGPT_ACCOUNT_ID to your ChatGPT account UUID, or use --from-pi with a valid legacy openai-codex auth file. No token values were printed.\n");
        process.exitCode = 1;
    }
}
