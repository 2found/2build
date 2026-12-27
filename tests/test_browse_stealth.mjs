// The browse skill's stealth.mjs, against a home folder with browsers in it; the browser itself is not started.
//   node --test tests/test_browse_stealth.mjs
import { test } from "node:test";
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { chmodSync, mkdtempSync, mkdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { newestChrome, readIdentity, stealthEnv } from "../.claude/skills/browse/stealth.mjs";

const UA = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/157.0.0.0 Safari/537.36";
const v = { brands: [{ brand: "HeadlessChrome", version: "157" }], fullVersionList: [{ brand: "HeadlessChrome", version: "157.0.8103.78" }], platform: "Linux", architecture: "x86", mobile: false };
const dumped = `<pre id="id">${Buffer.from(JSON.stringify({ userAgent: UA, v })).toString("base64")}</pre>`;

function withHome(run) {
  const home = mkdtempSync(join(tmpdir(), "browse-stealth-"));
  try {
    for (const version of ["99.0.1.1", "157.0.8103.78", "148.0.7778.1"]) {
      const dir = join(home, ".agent-browser", "browsers", `chrome-${version}`);
      mkdirSync(dir, { recursive: true });
      writeFileSync(join(dir, "chrome"), "x", { mode: 0o755 });
    }
    return run(home);
  } finally {
    rmSync(home, { recursive: true, force: true });
  }
}

test("npm's agent-browser gets the launch flags alone: it would empty the client hints", () => withHome(home => {
  let asked = 0;
  const options = { home, platform: "linux", quiet: true, path: "/bin", ask: () => { asked++; return readIdentity(dumped); } };
  const env = stealthEnv(options);
  assert.match(env.AGENT_BROWSER_EXECUTABLE_PATH, /chrome-157\.0\.8103\.78/);
  const args = env.AGENT_BROWSER_ARGS.split("\n");
  assert.deepEqual(args.slice(0, 2), ["--disable-blink-features=AutomationControlled", `--user-agent=${UA.replace("Headless", "")}`]);
  assert.match(args[2], /^--screen-info=\{1920x1080 /);
  for (const name of ["AGENT_BROWSER_QUIET", "AGENT_BROWSER_USER_AGENT", "AGENT_BROWSER_UA_METADATA", "PATH"]) assert.equal(env[name], undefined, name);
  stealthEnv(options);
  assert.equal(asked, 1, "the browser is asked once");
}));

test("Soot's agent-browser is put first and told who the browser is; --quiet is asked for", () => withHome(home => {
  const agent = join(home, "soot tools", "agent-browser");
  mkdirSync(dirname(agent));
  writeFileSync(agent, "x", { mode: 0o755 });
  writeFileSync(join(home, ".agent-browser", ".soot-agent"), `${agent}\n`);
  const options = { home, platform: "linux", path: "/bin", ask: () => readIdentity(dumped) };
  const env = stealthEnv(options);
  assert.equal(env.PATH, dirname(agent) + delimiter + "/bin");
  assert.equal(stealthEnv({ ...options, path: env.PATH }).PATH, env.PATH, "a second run does not grow PATH");
  assert.equal(JSON.parse(env.AGENT_BROWSER_UA_METADATA).fullVersionList[0].brand, "Chromium");
  assert.doesNotMatch(JSON.stringify(env), /Headless/);
  assert.equal(env.AGENT_BROWSER_QUIET, undefined);
  assert.equal(stealthEnv({ ...options, quiet: true }).AGENT_BROWSER_QUIET, "1");
  // A visible window already tells the truth.
  const headed = stealthEnv({ ...options, headed: true });
  assert.equal(headed.AGENT_BROWSER_ARGS, "--disable-blink-features=AutomationControlled");
  assert.equal(headed.AGENT_BROWSER_USER_AGENT, undefined);
  // Soot was removed.
  chmodSync(agent, 0o600);
  assert.equal(stealthEnv(options).PATH, undefined);
}));

test("without a browser it says how to get one, and prints nothing to eval", () => {
  const home = mkdtempSync(join(tmpdir(), "browse-stealth-"));
  try {
    assert.equal(newestChrome(home, "linux"), null);
    const script = fileURLToPath(new URL("../.claude/skills/browse/stealth.mjs", import.meta.url));
    assert.throws(() => execFileSync(process.execPath, [script], { env: { ...process.env, HOME: home, USERPROFILE: home }, stdio: "pipe" }), error => error.stdout.length === 0 && /agent-browser install/.test(error.stderr));
  } finally {
    rmSync(home, { recursive: true, force: true });
  }
});
