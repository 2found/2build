// The browser-use skill's stealth.mjs, against a home folder with browsers in it; the browser itself is not started.
//   node --test tests/test_browser_use_stealth.mjs
import { test } from "node:test";
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { createServer } from "node:http";
import { existsSync, mkdtempSync, mkdirSync, readFileSync, rmSync, utimesSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, dirname, join } from "node:path";
import { gzipSync } from "node:zlib";
import { fileURLToPath } from "node:url";
import { exportLines, newestChrome, patchedAgent, readIdentity, stealthEnv } from "../.claude/skills/browser-use/stealth.mjs";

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
  const options = { home, platform: "linux", quiet: true, ask: () => { asked++; return readIdentity(dumped); } };
  const env = stealthEnv(options);
  assert.match(env.AGENT_BROWSER_EXECUTABLE_PATH, /chrome-157\.0\.8103\.78/);
  const args = env.AGENT_BROWSER_ARGS.split("\n");
  assert.deepEqual(args.slice(0, 2), ["--disable-blink-features=AutomationControlled", `--user-agent=${UA.replace("Headless", "")}`]);
  assert.match(args[2], /^--screen-info=\{1920x1080 /);
  for (const name of ["AGENT_BROWSER_QUIET", "AGENT_BROWSER_USER_AGENT", "AGENT_BROWSER_UA_METADATA", "PATH"]) assert.equal(env[name], undefined, name);
  stealthEnv(options);
  assert.equal(asked, 1, "the browser is asked once");
}));

test("2build's agent-browser is told who the browser is; --quiet is asked for", () => withHome(home => {
  const options = { home, platform: "linux", agent: "/a/agent-browser", ask: () => readIdentity(dumped) };
  const env = stealthEnv(options);
  assert.equal(JSON.parse(env.AGENT_BROWSER_UA_METADATA).fullVersionList[0].brand, "Chromium");
  assert.doesNotMatch(JSON.stringify(env), /Headless/);
  assert.equal(env.AGENT_BROWSER_QUIET, undefined);
  assert.equal(stealthEnv({ ...options, quiet: true }).AGENT_BROWSER_QUIET, "1");
  // A visible window already tells the truth.
  const headed = stealthEnv({ ...options, headed: true });
  assert.equal(headed.AGENT_BROWSER_ARGS, "--disable-blink-features=AutomationControlled");
  assert.equal(headed.AGENT_BROWSER_USER_AGENT, undefined);
  // What is asked for by name is what the patch reads.
  const patch = readFileSync(new URL("../browser/agent-browser.patch", import.meta.url), "utf8");
  for (const name of ["AGENT_BROWSER_QUIET", "AGENT_BROWSER_UA_METADATA"]) assert.ok(patch.includes(name), name);
}));

test("the lines survive a shell, and its agent-browser comes first once", () => {
  const agent = "/it's here/agent-browser", path = lines => execFileSync("bash", ["-c", `PATH=/bin; ${lines.join("\n")}\nprintf '%s|%s' "$PATH" "$A"`], { encoding: "utf8" });
  assert.equal(path(exportLines({ A: "--x 'y'\n--z" }, agent, "/bin")), "/it's here:/bin|--x 'y'\n--z");
  assert.doesNotMatch(exportLines({}, agent, `/it's here${delimiter}/bin`).join(), /PATH/);
  assert.doesNotMatch(exportLines({}, null, "/bin").join(), /PATH/);
});

test("the build is downloaded once, checked, and done without when it cannot be had", async () => {
  const home = mkdtempSync(join(tmpdir(), "browse-stealth-")), program = "#!/bin/sh\necho agent-browser 1\n";
  const files = { "/good.gz": gzipSync(program), "/bad.gz": gzipSync("#!/bin/sh\nexit 1\n") };
  let asked = 0;
  const server = createServer((request, response) => { asked++; const file = files[request.url]; response.writeHead(file ? 200 : 404); response.end(file); });
  await new Promise(resolve => server.listen(0, "127.0.0.1", resolve));
  const sha256 = name => createHash("sha256").update(files[name]).digest("hex");
  const get = (version, file, sum, extra = {}) => patchedAgent({ home, platform: "linux", arch: "x64", warn: text => said.push(text), pin: { version, base_url: `http://127.0.0.1:${server.address().port}/`, platforms: { linux_amd64: { file, sha256: sum } } }, ...extra });
  const said = [];
  try {
    const path = await get("1", "good.gz", sha256("/good.gz"));
    assert.equal(readFileSync(path, "utf8"), program);
    assert.equal(await get("1", "good.gz", "-"), path);
    assert.equal(asked, 1, "a second run does not download");
    assert.equal(await get("1", "good.gz", "-", { arch: "riscv64", home: join(home, "other") }), null, "a system without a build");
    assert.deepEqual(said, []);

    assert.equal(await get("2", "good.gz", sha256("/bad.gz")), null);
    assert.match(said.pop(), /checksum/);
    assert.ok(!existsSync(join(home, ".agent-browser", "2build", "2", "agent-browser")));
    assert.equal(await get("3", "gone.gz", "-"), null);
    assert.match(said.pop(), /404/);
    assert.equal(await get("4", "bad.gz", sha256("/bad.gz")), null, "a build that does not run here is not kept");
    const before = asked;
    assert.equal(await get("3", "gone.gz", "-"), null);
    assert.equal(asked, before, "no second try right away");
    utimesSync(join(home, ".agent-browser", "2build", "3", "failed"), 0, 0);
    await get("3", "gone.gz", "-");
    assert.equal(asked, before + 1, "but one later");
  } finally {
    server.close();
    rmSync(home, { recursive: true, force: true });
  }
});

test("the pin names a file for each platform, or none before the first release", () => {
  const pin = JSON.parse(readFileSync(new URL("../.claude/skills/browser-use/agent-browser.json", import.meta.url), "utf8"));
  const source = JSON.parse(readFileSync(new URL("../browser/agent-browser.json", import.meta.url), "utf8"));
  const names = Object.keys(pin.platforms).sort();
  if (names.length) assert.deepEqual(names, ["darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64", "windows_amd64"]);
  else assert.equal(pin.version, `${source.version}-${source.revision}`);
});

test("without a browser it says how to get one, and prints nothing to eval", () => {
  const home = mkdtempSync(join(tmpdir(), "browse-stealth-"));
  try {
    assert.equal(newestChrome(home, "linux"), null);
    const script = fileURLToPath(new URL("../.claude/skills/browser-use/stealth.mjs", import.meta.url));
    assert.throws(() => execFileSync(process.execPath, [script], { env: { ...process.env, HOME: home, USERPROFILE: home }, stdio: "pipe" }), error => error.stdout.length === 0 && /agent-browser install/.test(error.stderr));
  } finally {
    rmSync(home, { recursive: true, force: true });
  }
});
