#!/usr/bin/env node
// Prints the exports that start agent-browser without what tells a page it is automated:
//   eval "$(node <this folder>/stealth.mjs)"          your own app, or any site
//   eval "$(node <this folder>/stealth.mjs --quiet)"  a site that is not yours and looks for bots
// It takes away what automation adds and invents nothing: what the browser says about itself is asked from the browser.
// Soot builds agent-browser with a small open patch (soot-forge, docs/browser-stealth.md) and leaves its path in
// ~/.agent-browser/.soot-agent. With it the detailed version hints are right too, in every frame and worker, and
// --quiet keeps the DevTools client unnoticed. Without it the launch flags do what flags can.
import { execFileSync } from "node:child_process";
import { accessSync, constants, existsSync, mkdtempSync, readFileSync, readdirSync, realpathSync, renameSync, rmSync, statSync, writeFileSync } from "node:fs";
import { homedir, release, tmpdir } from "node:os";
import { delimiter, dirname, isAbsolute, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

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

/** Soot's build of agent-browser on this computer, or null. */
function sootAgent(home) {
  try {
    const path = readFileSync(join(home, ".agent-browser", ".soot-agent"), "utf8").trim();
    if (!isAbsolute(path)) return null;
    accessSync(path, constants.X_OK);
    return path;
  } catch { return null; }
}

/** The environment to browse with. `headed` is a visible window, which already tells the truth. */
export function stealthEnv({ home = homedir(), platform = process.platform, headed = false, quiet = false, path = process.env.PATH ?? "", ask = askChrome } = {}) {
  const chrome = newestChrome(home, platform);
  if (!chrome) throw new Error("Chrome for Testing is missing: run agent-browser install");
  const args = ["--disable-blink-features=AutomationControlled"], env = { AGENT_BROWSER_NO_WEBMCP: "1" }, agent = sootAgent(home);
  if (!headed) {
    const { userAgent, metadata } = identity(home, chrome, ask);
    args.push(`--user-agent=${userAgent}`, `--screen-info={1920x1080 ${platform === "win32" ? "workAreaBottom=48" : "workAreaTop=32"}}`);
    // Without a display Linux has no mouse, and pages take it for a touch screen.
    if (platform === "linux") args.push("--blink-settings=primaryPointerType=4,availablePointerTypes=4,primaryHoverType=2,availableHoverTypes=2");
    // npm's agent-browser would empty the client hints with these two.
    if (agent) Object.assign(env, { AGENT_BROWSER_USER_AGENT: userAgent, AGENT_BROWSER_UA_METADATA: JSON.stringify(metadata) });
  }
  if (agent) {
    if (quiet) env.AGENT_BROWSER_QUIET = "1";
    env.PATH = path.split(delimiter)[0] === dirname(agent) ? path : dirname(agent) + delimiter + path;
  }
  // One flag per line, because the user agent holds a comma.
  return { AGENT_BROWSER_EXECUTABLE_PATH: chrome, AGENT_BROWSER_ARGS: args.join("\n"), ...env };
}

if (process.argv[1] && realpathSync(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const quote = value => `'${value.replaceAll("'", `'\\''`)}'`;
  try {
    const env = stealthEnv({ headed: process.env.AGENT_BROWSER_HEADED === "1", quiet: process.argv.includes("--quiet") });
    // Left from an earlier call in the same shell, they would contradict this one.
    console.log("unset AGENT_BROWSER_QUIET AGENT_BROWSER_USER_AGENT AGENT_BROWSER_UA_METADATA");
    for (const [name, value] of Object.entries(env)) console.log(`export ${name}=${quote(value)}`);
  } catch (error) {
    console.error(`stealth: ${error.message}`);
    process.exitCode = 1;
  }
}
