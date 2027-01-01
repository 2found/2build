# 2factory's agent-browser

The `browser-use` skill drives the current Chrome for Testing with
[agent-browser](https://github.com/vercel-labs/agent-browser) (Vercel,
Apache-2.0). Launch flags take away most of what tells a page it is automated.
`agent-browser.patch` does what flags cannot. Soot uses the same build.

One rule decides what it changes: **take away what automation adds, and invent
nothing.** Version, system, graphics, fonts and time zone stay the computer's own.

| A page could see | With the patch |
|---|---|
| Client hints emptied by the changed user agent, also in cross-site frames, popups and dedicated, shared and service workers | the browser's own (`AGENT_BROWSER_UA_METADATA`), set before the page's first line runs |
| `Runtime.enable`: a logged object is read by the DevTools client | never sent while browsing (`AGENT_BROWSER_QUIET=1`); `errors` and `console` enable it for about a millisecond when asked |
| Popups let through without a click | blocked, as in any browser (with `AGENT_BROWSER_QUIET=1`) |

Without those two variables the patched program behaves like upstream's.

It does not solve a CAPTCHA and is not for getting around a refusal. It says
Chromium, not Google Chrome, because that is what it is. A server without a
graphics card draws in software, which a page can see.

## How it reaches a computer

`.claude/skills/browser-use/stealth.mjs` downloads the file for the computer from this
repository's releases (`agent-browser-v<version>`), checks its SHA-256 against the
pin beside it (`agent-browser.json`), and keeps it in
`~/.agent-browser/2build/<version>/`. No file for the system, no network or a wrong
checksum: npm's agent-browser runs with the launch flags alone. Delete the folder
to download it again.

The release also carries the licence and the patch, which is the notice of what
was changed.

## Publish

The version is upstream's and a revision: `0.45.1-1`. A published file is never
replaced, so a changed patch needs a higher `revision` in `agent-browser.json`.

1. `node browser/build.mjs` builds all five platforms into `browser/dist/`, or name
   one: `node browser/build.mjs darwin_arm64`. Each takes about 6 minutes.
2. Commit and push `browser/`.
3. `node browser/build.mjs --publish` makes the GitHub release, downloads every
   file again to compare it, and writes the pin into the browser-use skill.
4. Commit the pin and release 2factory. `node browser/build.mjs --check` fails while
   the pin and the patch do not belong together.
5. Soot: copy `.claude/skills/browser-use/agent-browser.json` to the Forge adapter
   (`plugins/browser-use/adapter/agent-browser.json`), then publish its browser.

## Move to a new agent-browser release

1. Set `version` and the tag's `commit` in `agent-browser.json`, `revision` to 1.
2. In a checkout of that tag run `git apply --3way agent-browser.patch`, resolve,
   and write the patch again with `git diff`. `cdp/quiet.rs` holds the logic; the
   other files only call it.
3. Run `RUST_MIN_STACK=16777216 cargo test --bin agent-browser` in `cli/`, then
   open a page with a cross-site frame and each kind of worker and check that all
   of them report the same version.

If upstream takes a fix (pull request 2974 is about `Runtime.enable`), drop that
part of the patch.
