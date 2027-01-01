#!/usr/bin/env node
// Prints the exports that start agent-browser without what tells a page it is automated:
//   eval "$(node <this folder>/stealth.mjs)"          your own app, or any site
//   eval "$(node <this folder>/stealth.mjs --quiet)"  a site that is not yours and looks for bots
// It takes away what automation adds and invents nothing: what the browser says about itself is asked from the browser.
// The first run downloads 2factory's build of agent-browser, pinned by checksum in agent-browser.json beside this file: the
// upstream release with a small open patch (browser/ in github.com/2found/2build). With it the detailed version hints are
// right too, in every frame and worker, and --quiet keeps the DevTools client unnoticed. Where it cannot be had, npm's
// agent-browser gets the launch flags, which do what flags can.
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, realpathSync, renameSync, rmSync, statSync, writeFileSync } from "node:fs";
import { homedir, release, tmpdir } from "node:os";
import { delimiter, dirname, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { gunzipSync } from "node:zlib";

const EXE = { darwin: ["Google Chrome for Testing.app", "Contents", "MacOS", "Google Chrome for Testing"], linux: ["chrome"], win32: ["chrome.exe"] };
const PAGE = `<!doctype html><body><script>navigator.userAgentData.getHighEntropyValues(['architecture','bitness','formFactors','fullVersionList','model','platformVersion','wow64']).then(v=>{const o=document.createElement('pre');o.id='id';o.textContent=btoa(JSON.stringify({userAgent:navigator.userAgent,v}));document.body.append(o)})</script>`;

/** The newest installed Chrome for Testing, or null. */
export function newestChrome(home, platform = process.platform) {
  const dir = join(home, ".agent-browser", "browsers");
  const names = existsSync(dir) ? readdirSync(dir).filter(n => /^chrome-\d+(\.\d+){3}$/.test(n)) : [];
  names.sort((a, b) => b.localeCompare(a, "en", { numeric: true }));
  return names.map(n => join(dir, n, ...(EXE[platform] ?? []))).find(existsSync) ?? null;
}

/** What Chrome says about itself, without the word Headless. */
export function readIdentity(html) {
  const { userAgent, v } = JSON.parse(Buffer.from(/<pre id="id">([^<]+)<\/pre>/.exec(html)[1], "base64").toString("utf8"));
  const plain = list => list.map(({ brand, version }) => ({ brand: brand.replace("HeadlessChrome", "Chromium"), version }));
  return { userAgent: userAgent.replace("HeadlessChrome/", "Chrome/"), metadata: { ...v, brands: plain(v.brands), fullVersionList: plain(v.fullVersionList) } };
}

function askChrome(chrome) {
  const dir = mkdtempSync(join(tmpdir(), "browse-id-"));
  try {
    writeFileSync(join(dir, "id.html"), PAGE);
    return readIdentity(execFileSync(chrome, ["--headless=new", "--no-sandbox", "--disable-dev-shm-usage", "--disable-gpu", "--no-first-run", "--use-mock-keychain", "--password-store=basic", `--user-data-dir=${join(dir, "p")}`, "--virtual-time-budget=2000", "--dump-dom", pathToFileURL(join(dir, "id.html")).href], { encoding: "utf8", timeout: 60000, stdio: ["ignore", "pipe", "ignore"] }));
  } finally {
    try { rmSync(dir, { recursive: true, force: true, maxRetries: 5, retryDelay: 200 }); } catch { /* Chrome may still be writing there. */ }
  }
}

// Asked once per Chrome and system: it takes a second or three.
function identity(home, chrome, ask) {
  const path = join(home, ".agent-browser", ".browse-identity.json"), key = `1 ${chrome} ${statSync(chrome).mtimeMs} ${release()}`;
  try { const saved = JSON.parse(readFileSync(path, "utf8")); if (saved.key === key && saved.value.userAgent) return saved.value; } catch { /* Ask again. */ }
  const value = ask(chrome), tmp = `${path}.${process.pid}.tmp`;
  writeFileSync(tmp, JSON.stringify({ key, value }), { mode: 0o600 });
  renameSync(tmp, path);
  return value;
}

const OS = { darwin: "darwin", linux: "linux", win32: "windows" }, ARCH = { arm64: "arm64", x64: "amd64" }, RETRY = 60 * 60_000;

/** 2factory's agent-browser, downloaded once per version, or null when this computer cannot have it. */
export async function patchedAgent({ home = homedir(), platform = process.platform, arch = process.arch, warn = () => {}, pin = JSON.parse(readFileSync(new URL("./agent-browser.json", import.meta.url), "utf8")) } = {}) {
  const dir = join(home, ".agent-browser", "2build", pin.version), path = join(dir, platform === "win32" ? "agent-browser.exe" : "agent-browser");
  if (existsSync(path)) return path;
  const asset = pin.platforms[`${OS[platform]}_${ARCH[arch]}`], failed = join(dir, "failed");
  // Offline, or a system it does not run on: do not make every call wait for the same answer.
  if (!asset || (existsSync(failed) && Date.now() - statSync(failed).mtimeMs < RETRY)) return null;
  const tmp = join(dir, `${process.pid}.tmp${platform === "win32" ? ".exe" : ""}`);
  mkdirSync(dir, { recursive: true });
  try {
    const response = await fetch(pin.base_url + asset.file, { signal: AbortSignal.timeout(90_000) });
    if (!response.ok) throw new Error(`the server answers ${response.status}`);
    const bytes = Buffer.from(await response.arrayBuffer());
    if (createHash("sha256").update(bytes).digest("hex") !== asset.sha256) throw new Error("the file does not match its checksum");
    writeFileSync(tmp, gunzipSync(bytes), { mode: 0o755 });
    execFileSync(tmp, ["--version"], { timeout: 20_000, stdio: "ignore" });
    renameSync(tmp, path);
    rmSync(failed, { force: true });
    return path;
  } catch (error) {
    writeFileSync(failed, "");
    warn(`could not get 2factory's agent-browser (${error.cause?.code ?? error.message}); using npm's with launch flags alone, next try in an hour`);
    return null;
  } finally {
    rmSync(tmp, { force: true });
  }
}

/** The environment to browse with. `agent` is patchedAgent's answer; `headed` is a visible window, which already tells the truth. */
export function stealthEnv({ home = homedir(), platform = process.platform, agent = null, headed = false, quiet = false, ask = askChrome } = {}) {
  const chrome = newestChrome(home, platform);
  if (!chrome) throw new Error("Chrome for Testing is missing: run agent-browser install");
  const args = ["--disable-blink-features=AutomationControlled"], env = { AGENT_BROWSER_NO_WEBMCP: "1" };
  if (!headed) {
    const { userAgent, metadata } = identity(home, chrome, ask);
    args.push(`--user-agent=${userAgent}`, `--screen-info={1920x1080 ${platform === "win32" ? "workAreaBottom=48" : "workAreaTop=32"}}`);
    // Without a display Linux has no mouse, and pages take it for a touch screen.
    if (platform === "linux") args.push("--blink-settings=primaryPointerType=4,availablePointerTypes=4,primaryHoverType=2,availableHoverTypes=2");
    // npm's agent-browser would empty the client hints with these two.
    if (agent) Object.assign(env, { AGENT_BROWSER_USER_AGENT: userAgent, AGENT_BROWSER_UA_METADATA: JSON.stringify(metadata) });
  }
  if (agent && quiet) env.AGENT_BROWSER_QUIET = "1";
  // One flag per line, because the user agent holds a comma.
  return { AGENT_BROWSER_EXECUTABLE_PATH: chrome, AGENT_BROWSER_ARGS: args.join("\n"), ...env };
}

const quote = value => `'${value.replaceAll("'", `'\\''`)}'`;

/** The lines to eval. */
export function exportLines(env, agent, path = process.env.PATH ?? "") {
  // Left from an earlier call in the same shell, these would contradict this one.
  const lines = ["unset AGENT_BROWSER_QUIET AGENT_BROWSER_USER_AGENT AGENT_BROWSER_UA_METADATA", ...Object.entries(env).map(([name, value]) => `export ${name}=${quote(value)}`)];
  if (agent && path.split(delimiter)[0] !== dirname(agent)) {
    // Git Bash writes C:\Users as /c/Users.
    const dir = dirname(agent).replace(/^([A-Za-z]):\\/, (_, drive) => `/${drive.toLowerCase()}/`);
    lines.push(`export PATH=${quote(dir === dirname(agent) ? dir : dir.replaceAll("\\", "/"))}:"$PATH"`);
  }
  return lines;
}

if (process.argv[1] && realpathSync(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const warn = text => console.error(`stealth: ${text}`);
  try {
    const agent = await patchedAgent({ warn });
    const env = stealthEnv({ agent, headed: process.env.AGENT_BROWSER_HEADED === "1", quiet: process.argv.includes("--quiet") });
    console.log(exportLines(env, agent).join("\n"));
  } catch (error) {
    warn(error.message);
    process.exitCode = 1;
  }
}
