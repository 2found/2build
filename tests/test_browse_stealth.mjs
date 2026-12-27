// The stealth export of the browse skill, run as an agent runs it: in bash, against a home folder with browsers in it.
//   node --test tests/test_browse_stealth.mjs
import { test } from "node:test";
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtempSync, mkdirSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const skill = readFileSync(new URL("../.claude/skills/browse/SKILL.md", import.meta.url), "utf8");
const block = /\*\*Stealth is the default\.\*\*[\s\S]*?```bash\n([\s\S]*?)```/.exec(skill)?.[1];

test("the stealth export names the newest installed Chrome for Testing, one flag per line", () => {
  const home = mkdtempSync(join(tmpdir(), "browse-stealth-"));
  try {
    for (const v of ["99.0.1.1", "157.0.8103.78", "148.0.7778.1"]) mkdirSync(join(home, ".agent-browser", "browsers", `chrome-${v}`), { recursive: true });
    const launch = headed => execFileSync("bash", ["-c", `${block}\nprintf %s "$AGENT_BROWSER_ARGS"`], { env: { ...process.env, HOME: home, USERPROFILE: home, AGENT_BROWSER_HEADED: headed }, encoding: "utf8" }).split("\n");
    // A visible browser already tells the truth: a user agent flag would only empty its client hints.
    assert.deepEqual(launch("1"), ["--disable-blink-features=AutomationControlled"]);
    const args = launch("0");
    assert.equal(args.length, 3);
    assert.match(args[2], /^--screen-info=\{1920x1080 /);
    assert.equal(args[0], "--disable-blink-features=AutomationControlled");
    assert.match(args[1], /^--user-agent=Mozilla\/5\.0 \([^)]+\) AppleWebKit\/537\.36 \(KHTML, like Gecko\) Chrome\/157\.0\.0\.0 Safari\/537\.36$/);
    assert.doesNotMatch(args[1], /Headless|undefined/);
  } finally {
    rmSync(home, { recursive: true, force: true });
  }
});
