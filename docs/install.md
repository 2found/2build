# Install 2factory

One prompt, and your agent sets itself up. You need a coding agent that can run commands on your computer, and nothing else to sign up for.

```text
Install 2factory for the coding agent I am using, following
https://raw.githubusercontent.com/2found/2build/main/docs/install.md.
Check that both the bbs command and the skills work. If something is missing,
tell me what it is instead of saying it worked. Then tell me whether to restart
and exactly what to type for my first task.
```

Restart the agent when it asks you to, then [give it a first task](../README.md#try-your-first-ticket).

**What gets installed:** the skills your agent follows, and `bbs`, a small command-line tool that remembers plans and progress. The prompt changes only the agent you are using.

**Which computers:** macOS and Linux. On Windows, run your agent and 2factory inside WSL.

**Which agents:** Claude Code, Codex, Antigravity, OMP, Grok, and others that support Claude Code skills. Claude Code, Codex and OMP need their command-line version; the desktop app alone is not enough.

Coding agents installing 2factory for someone: follow the [installation contract](#installation-contract-for-agents).

## Install it yourself

With Homebrew, on macOS or Linux:

```bash
brew tap 2found/2build https://github.com/2found/2build
brew install 2found/2build/bbs
bbs install
```

`bbs install` finds the agents on your computer. To choose one:

```bash
bbs install claude          # Claude Code
bbs install codex           # Codex
bbs install antigravity     # Antigravity
bbs install omp             # OMP
```

Restart the agent, then check:

```bash
bbs --version
```

No Homebrew? Use a [release archive](#release-archives-macos-or-linux). Using Grok or another agent? See [below](#grok-and-other-compatible-agents).

**Update:** a Homebrew install [updates itself](operations.md#auto-update), tool and skills. `bbs update` does it now. **Remove** the tool with `brew uninstall bbs`; remove the skills from your agent's own plugin settings.

### Grok and other compatible agents

Install the `bbs` CLI using [Homebrew](#install-it-yourself) or a
[release archive](#release-archives-macos-or-linux), then load the skills through
your agent's own mechanism. `bbs install` automates Claude Code, Codex,
Antigravity and OMP; it does not install Grok.

- **Grok:** run `grok plugin install https://github.com/2found/2build`, restart,
  then invoke `/bbs:autopilot`.
- **Other agents supporting Claude Code skills:** make the complete
  `.claude/skills` tree available using the agent's skill-directory configuration
  or native installer. Keep sibling `references/`, workflows, scripts and data
  together; copying only individual `SKILL.md` files loses required resources.
  Use the agent's native invocation or ask it to run the installed `autopilot` skill.

Confirm the agent discovers Autopilot and can read its shared references before
starting a task. Skill compatibility does not install runtime hooks or add Team
worker support; see [hook adapters](artifact-gated-approval.md#installation-and-agent-contracts)
and [Team](team.md) for those capabilities.

## Release archives (macOS or Linux)

Download the archive for your OS and architecture plus `checksums.txt` from the **same**
[release](https://github.com/2found/2build/releases/latest).
Use the [platform matrix](#platform-matrix) to choose the archive. Verify its SHA-256 with
`sha256sum` on Linux or `shasum -a 256` on macOS against the matching row in
`checksums.txt` before extracting. Keep the published filename so it matches
that row. Do not install an archive with a missing or mismatched checksum.

After verification, extract `bbs` and install it:

```bash
mkdir -p ~/.local/bin
install -m 0755 bbs ~/.local/bin/bbs
export PATH="$HOME/.local/bin:$PATH"
bbs --version
bbs install
```

Add the PATH entry to your shell's startup file if it is missing, then verify
`bbs --version` in a new shell. The `bbs-config` compatibility alias
is optional; current skills call `bbs <subcommand>` directly.

## If something goes wrong

| Symptom | Next step |
|---------|-----------|
| `brew` is missing | Use the release archive path above; Homebrew is optional. |
| `bbs: command not found` after extracting | Check `~/.local/bin/bbs --version`, add `~/.local/bin` to PATH and restart the shell/agent. |
| No supported agent (harness) detected | Run `bbs install <agent>` for the one you use. Claude Code/Codex still require their CLI on PATH. |
| The agent has no `plugin` command | Update its command-line version by following its own instructions, then retry. |
| Installation exits nonzero | Read the error for the agent it names; another agent succeeding does not mean this one did. Retry `bbs install <agent>`. |
| Skill is missing after installation | Restart the agent, check the plugin is enabled, and verify installation in the same user/environment where the agent runs. |

For a source/development install, use `go run ./cmd/bbs setup --full` in a
checkout, then run the local marketplace registration commands it prints.

## Installation contract for agents

1. Identify the OS/architecture and the **current harness from session context**.
   Installed executables alone do not identify the agent running this session.
   Target that harness, rather than installing into every agent on the machine.
2. Check `command -v bbs`, `bbs --version` and `bbs install --help`. Reuse a
   working released CLI that supports installation. If an older CLI lacks
   `install`, use `bbs update` for a supported install shape or replace it with
   a current release archive, then recheck.
   For a missing CLI, use [Homebrew](#install-it-yourself) if available, otherwise a verified
   release archive. Do not require Go, Node, a source checkout or Orca for a
   release install. Windows users should run the CLI and coding agent in WSL.
3. For Claude Code/Codex/OMP, check the harness CLI is on PATH and supports
   `plugin` commands. A desktop app alone is insufficient. If missing, report
   the exact prerequisite and let the user enable/install that harness's CLI;
   do not silently install the pack for a different agent.
4. Run `bbs install claude`, `bbs install codex`, `bbs install antigravity`,
   or `bbs install omp` for those harnesses. For Grok or another compatible
   agent, use the
   [compatible-agent installation path](#grok-and-other-compatible-agents).
   Installation must exit successfully. If a command
   fails, fix a recoverable local issue and retry for that target, or report the
   failed command and the missing prerequisite.
5. Verify **both layers** before reporting installed:

   | Layer | Check |
   |-------|-------|
   | CLI | `bbs --version` reports a release version and `bbs install --help` works from the user's shell. |
   | Claude Code | `claude plugin list --json` shows `bbs@babysit` installed and enabled. |
   | Codex | `codex plugin list --json` shows the `bbs` plugin installed and enabled; do not confuse an available marketplace listing with an installed plugin. |
   | Antigravity | Its managed plugin has `plugin.json`, `skills/autopilot/SKILL.md` and `skills/references/preamble.md` in the locations below. |
   | OMP | `omp plugin list --json` shows `bbs@babysit` installed. |
   | Grok / other compatible agents | The agent discovers `autopilot/SKILL.md` and can read the sibling `references/preamble.md` by filesystem path. |

6. Tell the user to restart the affected agent and supply its first invocation:
   Claude Code/Grok `/bbs:autopilot`, Codex `$bbs:autopilot`, OMP `/autopilot`;
   in Antigravity or another compatible agent, use its native skill invocation
   or ask it to use the installed `autopilot` skill. After restart, confirm that the agent
   can discover the skill before claiming it is loaded. Explain the
   [first-ticket plan/prototype review → build handoff](../README.md#try-your-first-ticket).
7. **The same request also starts a product or a ticket?** Once both layers are
   verified, start it now instead of waiting for the restart: read the installed
   pack's `autopilot/SKILL.md` in full by filesystem path and follow it, with the
   person's idea or task as its inline text. On Claude Code the pack is under
   `installPath` in `claude plugin list --json`, at
   `.claude/skills/autopilot/SKILL.md`; elsewhere use the location verified in
   step 5. Say that the restart is only needed for typing the command later. If the
   pack cannot be read that way, stop at step 6.

Completion means the CLI is runnable and the pack is installed for the intended
agent. A restart still pending means **installed, restart required**, not a
verified first run. The user's existing agent/model account supplies inference;
2factory adds no separate model service requirement. Normal agent usage costs apply.

## Technical details

The rest of this page is for people who maintain an installation or 2factory itself.

### What `bbs install` does

Detection checks CLI executables, Antigravity's `.gemini/antigravity*`
directories, and Codex / Antigravity macOS apps. Leftover `~/.claude` or
`~/.gemini/config` directories are not treated as an installed harness.
Claude Code, Codex and OMP require their CLI on PATH:
`bbs install` registers the `babysit` marketplace and installs `bbs@babysit`.
The marketplace keeps its legacy ID `babysit` for compatibility; the source is
`2found/2build`. An existing marketplace is refreshed, so rerunning the command is supported.
Failures name the harness and return a nonzero exit code; installation still
continues for other detected harnesses. No detected harness is an error with
instructions, not a silent success. Restart affected harnesses afterwards.

Antigravity receives a native skill plugin at `~/.gemini/config/plugins/bbs`;
when its CLI is detected, also at `~/.gemini/antigravity-cli/plugins/bbs`.
These are the [documented Antigravity plugin locations](https://antigravity.google/docs/plugins/).
The installer uses the CLI checkout's skills when available; otherwise it
downloads the matching release tag using Git. It preserves sibling references,
workflows, scripts and data, and only replaces bundles marked as managed by
`bbs install`. This installs skills; it does not port Claude's hooks or add
Antigravity worker dispatch to Team.

OMP uses the same marketplace (`babysit` from `2found/2build`) through
[omp plugins](https://omp.sh/docs/plugins). `bbs install omp` adds the catalog
and installs `bbs@babysit`; a rerun refreshes the catalog and upgrades the
plugin. Skills load from the plugin's `skills/` directory (a symlink to
`.claude/skills`); `hooks/omp.ts` loads as the plugin extension. Invoke
`/autopilot` — OMP does not apply the `bbs:` skill prefix.

For 2factory development, `go run ./cmd/bbs setup --full` builds the CLI and
prints the commands for registering the checkout as a local marketplace.

### How `bbs update` works

`bbs update` follows the running binary: a checkout is pulled and rebuilt; a
Homebrew installation is upgraded with `brew upgrade bbs`. When running from a
checkout, it also checks `brew list --versions bbs` and upgrades that copy if
present. A failed Homebrew upgrade returns a failure instead of claiming the
entire update succeeded. Replace other standalone copies by hand. `type -a bbs`
shows every copy on PATH and which one wins.

### What is in the binary

The release binary contains the whole CLI and the dashboard, so a
Homebrew-only install needs no checkout and no npm; `bbs install` supplies the
skills through each agent's plugin system. The commands are listed in the
[bbs reference](companion-cli.md).

`bbs --version` prints the release tag the binary was built from. A build from a
checkout reads the `VERSION` file instead; `unknown` means neither was available.
`bbs-config` is a symlink kept for older installs and runs `bbs config`.

The tap needs its full URL because the repository is `2found/2build` and not the
conventional `homebrew-2build`. See [Homebrew's tap documentation](https://docs.brew.sh/Taps).

### Platform matrix

Released artifacts (no Windows — see below):

| OS | arch | artifact |
|----|------|----------|
| macOS | arm64 (Apple Silicon) | `bbs_<version>_darwin_arm64.tar.gz` |
| macOS | amd64 (Intel) | `bbs_<version>_darwin_amd64.tar.gz` |
| Linux | arm64 | `bbs_<version>_linux_arm64.tar.gz` |
| Linux | amd64 | `bbs_<version>_linux_amd64.tar.gz` |

**Windows:** `bbs` is cross-compiled for Windows in CI purely as a regression
check (so a change that breaks the Windows build fails a PR). **No Windows
artifact is published.** The runtime hooks are compiled into `bbs`
(`bbs hooks pre-tool-gate` / `bbs hooks session-writer`), so they run on any
OS with no bash or jq on PATH. For native PowerShell/cmd, the skill pack
ships `.claude/skills/references/preamble.ps1` (the shared preamble — same
state-echo contract as the bash block) and `bbs setup` (the installer — `go
run ./cmd/bbs setup` from a checkout); skill bodies still assume a POSIX
commands, so Git-Bash/WSL remains the fully supported path.

## For maintainers: cutting a release

Changing `VERSION` and pushing to `main` triggers the release pipeline. Keep the
Claude marketplace's `metadata.version` and `plugins[0].version`, the Codex
plugin's `version`, and `package.json`'s `version`, in the same commit. A push that retains an existing version
is a no-op; CI does not generate versions from commit messages.

CI validates the mirrors and runs the full test workflow before tagging the
verified commit. It builds macOS/Linux amd64+arm64 CLI archives with the dashboard
SPA embedded, the versioned 2factory pack, and a documentation archive. The release
also carries `release.json`, `DOWNLOADS.md` and `checksums.txt`; the release body
is the current download page and links the documentation at that tag.

The complete release stays draft while CI commits `Formula/bbs.rb` with the real
checksums, and publishes only afterward. A concurrent main version change stops
formula sync rather than writing an older formula over it. This product has no
separate native desktop app; `bbs dashboard` serves the embedded web dashboard.

Tag creation and distribution share one dependency graph because tags pushed
with `GITHUB_TOKEN` do not trigger another workflow. A manual `v*` tag remains
supported and must match source. Rerun failed jobs or dispatch `release.yml` with
the existing tag to resume an unpublished release. Never move published tags or
replace their assets; a changed build needs a new version.

```sh
goreleaser check
goreleaser build --snapshot --clean
node --test scripts/release-plan.test.mjs scripts/release-assets.test.mjs scripts/go-test.test.mjs
```

CI does not update the 2found website. Each release refreshes it as a
post-release step: sync its docs and downloads from a local `2found/2found.dev`
checkout, then deploy it ([RELEASE.md](../RELEASE.md#post-release-refresh-2founddev)).

Main checks and release share one workflow run. Release calls the reusable
Test workflow once, even without a version bump; PR tests stay read-only.
Distribution requires a new source version and all required checks.
