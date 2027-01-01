// Builds agent-browser with agent-browser.patch for the browser-use skill and for Soot, and publishes it (README.md here).
//
//   node browser/build.mjs [platform ...]   build into browser/dist/<version>/; no name builds all five
//   node browser/build.mjs --publish        put the five built files on a GitHub release and pin them in the browser-use skill
//   node browser/build.mjs --check          the pinned files can be downloaded and are the ones built from this patch
//
// Runs on a Mac; about 6 minutes and 1 GB of disk per platform. Needs git, a Rust toolchain with every target below, uv
// (cargo-zigbuild, for Linux), cargo-xwin (Windows) and, to publish, gh.
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { gunzipSync, gzipSync } from "node:zlib";

const here = fileURLToPath(new URL(".", import.meta.url)), root = join(here, "..");
const skillPin = join(root, ".claude", "skills", "browser-use", "agent-browser.json");
// The Rust target and the command that links for it from a Mac. glibc 2.28 is what agent-browser's own builds ask for.
const zig = ["uvx", "--with", "ziglang==0.17.1", "cargo-zigbuild@0.25.1", "zigbuild"];
const PLATFORMS = {
  darwin_arm64: ["aarch64-apple-darwin", ["cargo", "build"]],
  darwin_amd64: ["x86_64-apple-darwin", ["cargo", "build"]],
  linux_amd64: ["x86_64-unknown-linux-gnu", zig, ".2.28"],
  linux_arm64: ["aarch64-unknown-linux-gnu", zig, ".2.28"],
  windows_amd64: ["x86_64-pc-windows-msvc", ["cargo", "xwin", "build"]],
};
const run = (cmd, argv, options = {}) => execFileSync(cmd, argv, { stdio: "inherit", ...options });
const output = (cmd, argv, options = {}) => execFileSync(cmd, argv, { encoding: "utf8", ...options }).trim();
const sha256 = bytes => createHash("sha256").update(bytes).digest("hex");
const json = path => JSON.parse(readFileSync(path, "utf8"));
const save = (path, value) => writeFileSync(path, JSON.stringify(value, null, 2) + "\n");

const { version: upstream, revision, commit, repository } = json(join(here, "agent-browser.json"));
const version = `${upstream}-${revision}`, tag = `agent-browser-v${version}`;
const patch = join(here, "agent-browser.patch"), patchHash = sha256(readFileSync(patch));
const dist = join(here, "dist", version), manifestPath = join(dist, "manifest.json");
const base_url = `https://github.com/2found/2build/releases/download/${tag}/`;

function build(wanted) {
  mkdirSync(dist, { recursive: true });
  const work = mkdtempSync(join(tmpdir(), "agent-browser-build-")), checkout = join(work, "agent-browser");
  try {
    run("git", ["clone", "-q", "--depth", "1", "-b", `v${upstream}`, "-c", "advice.detachedHead=false", repository, checkout]);
    if (output("git", ["-C", checkout, "rev-parse", "HEAD"]) !== commit) throw new Error(`agent-browser v${upstream} is no longer commit ${commit}`);
    run("git", ["-C", checkout, "apply", patch]);
    cpSync(join(checkout, "LICENSE"), join(dist, "LICENSE"));
    for (const platform of wanted) {
      const [target, [cmd, ...cargo], glibc = ""] = PLATFORMS[platform], exe = platform.startsWith("windows") ? ".exe" : "";
      run(cmd, [...cargo, "--release", "--locked", "--bin", "agent-browser", "--target", target + glibc], { cwd: join(checkout, "cli") });
      const out = join(checkout, "cli", "target", target), file = `agent-browser_${version}_${platform}.gz`;
      const bytes = gzipSync(readFileSync(join(out, "release", `agent-browser${exe}`)), { level: 9 });
      writeFileSync(join(dist, file), bytes);
      rmSync(out, { recursive: true, force: true }); // about 1 GB each
      // One platform at a time may be built; files of another patch do not mix with these.
      const old = existsSync(manifestPath) ? json(manifestPath) : null;
      const platforms = { ...(old?.patch === patchHash ? old.platforms : {}), [platform]: { file, sha256: sha256(bytes), size: bytes.length } };
      save(manifestPath, { version, base_url, patch: patchHash, platforms });
      console.log(`${file}  ${(bytes.length / 1048576).toFixed(1)} MB`);
    }
  } finally {
    rmSync(work, { recursive: true, force: true });
  }
}

async function served({ file, sha256: want }) {
  const response = await fetch(base_url + file);
  if (!response.ok) throw new Error(`${base_url}${file} answers ${response.status}`);
  const bytes = Buffer.from(await response.arrayBuffer());
  if (sha256(bytes) !== want) throw new Error(`${file} as served does not match its pin`);
  gunzipSync(bytes);
}

function complete(manifest, what) {
  if (manifest.version !== version || manifest.patch !== patchHash) throw new Error(`${what} is not from this patch (${version})`);
  const missing = Object.keys(PLATFORMS).filter(name => !manifest.platforms[name]);
  if (missing.length) throw new Error(`${what} has no ${missing.join(", ")}`);
  return manifest;
}

async function publish() {
  if (output("git", ["-C", root, "status", "--porcelain", "--", "browser"])) throw new Error("browser/ has uncommitted changes; commit and push them first, so the release names the source it was built from");
  const manifest = complete(json(manifestPath), "browser/dist"), files = Object.values(manifest.platforms);
  for (const { file, sha256: want } of files) if (sha256(readFileSync(join(dist, file))) !== want) throw new Error(`${file} changed after it was built`);
  // Not the latest release: that one is bbs. A tag that exists fails here, so a published file is never replaced.
  run("gh", ["release", "create", tag, "--repo", "2found/2build", "--target", output("git", ["-C", root, "rev-parse", "HEAD"]), "--latest=false", "--title", `agent-browser ${version}`,
    "--notes", `agent-browser ${upstream} (Apache-2.0, ${repository.replace(/\.git$/, "")}) with agent-browser.patch. The 2factory browser-use skill and Soot download it. What the patch changes: https://github.com/2found/2build/tree/main/browser`,
    ...files.map(({ file }) => join(dist, file)), join(dist, "LICENSE"), patch]);
  for (const entry of files) await served(entry);
  save(skillPin, manifest);
  run("python3", [join(root, "scripts", "build-2build-pack.py")]);
  console.log("Published. Commit the pin in .claude/skills/browser-use/agent-browser.json and plugins/2build.");
}

const args = process.argv.slice(2);
if (args.includes("--publish")) await publish();
else if (args.includes("--check")) {
  for (const entry of Object.values(complete(json(skillPin), "The browser-use skill's pin").platforms)) await served(entry);
  console.log(`agent-browser ${version}: all five files are published and pinned`);
} else {
  const unknown = args.filter(name => !PLATFORMS[name]);
  if (unknown.length) throw new Error(`Unknown: ${unknown.join(", ")}. Platforms: ${Object.keys(PLATFORMS).join(", ")}`);
  build(args.length ? args : Object.keys(PLATFORMS));
}
