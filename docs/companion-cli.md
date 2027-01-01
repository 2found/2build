# The bbs command

`bbs` is the small tool behind the skills. It remembers plans, progress and proof on your computer, which is why your agent can stop, restart and carry on. Your agent runs it for you; these are the few commands worth typing yourself:

```bash
bbs dashboard          # the factory floor: every task and its progress, in the browser
bbs update             # update the tool and the skills
bbs team next <id>     # for a Team project: what happens next, and who it waits for
bbs --version          # which version you have
```

## Pick up where you stopped

Closed the agent halfway? Open it in the same project and give it the ticket ID from its last message:

```text
/bbs:autopilot <ticket-id>
```

It reads the saved plan and progress and continues. Lost the ID? `bbs dashboard` lists your tickets.

## All commands

This is the reference, mostly for agents and scripts. Run `bbs <command> --help` for the full usage. Skills such as `/bbs:autopilot` are typed in your agent; the commands below are typed in a terminal.

| Command | Purpose |
|---------|---------|
| `bbs bootstrap` / `bbs starter check` | Create a verified project from a versioned starter; report applicable releases from committed provenance without changing application files. [Starter commands and update contract](starters.md). |
| `bbs autopilot` | `snapshot --json` reads canonical state, mode, policy and gate evidence; `recover --json` adds bounded artifact excerpts for recovery. `checkpoint`, `attempt` and `verification` persist execution state; `clear`, `base-branch` and `lint-workflow` support lifecycle. |
| `bbs ticket` | Ticket-layout broker and state-probe surface. `env` derives `SLUG`/`BRANCH`/`TICKET`/`BABYSIT_PROJECT_HOME` through the identity ladder — `BABYSIT_TICKET` env → `manifest.yaml` cwd-match → branch regex — which is what every skill preamble evals and what autopilot resume relies on; `path <kind>` resolves Layout C file paths; `verdict-status --skill <n>` reads the latest verdict for a sub-skill (used by autopilot's Probe and Verify-post) |
| `bbs config` | `get` / `set` / `list` plus `workspace` operations, all in `~/.babysit/config.yaml` |
| `bbs next [--json] [--dir <folder>]` | Says what the product in a folder needs next: `prototype`, `market`, `setup`, `build` (with the first open item, and in `--json` every item that waits for nothing), `release`, `listen`, `stopped` or `unplanned`. It is worked out each time from the product's files and its last version tag; nothing is stored. `/bbs:autopilot` with nothing after it follows it. |
| `bbs changelog add\|check\|rotate` | Writes a changelog without an agent reading it. `add --notes <file\|->` prepends a `## <version>` section (refuses a version already present) and reports size; `check` reports it read-only; past `--max-bytes` (default 40000) both print `rotate: suggested`. `rotate --keep N` (default 10) moves older sections to the top of `CHANGELOG-ARCHIVE.md` beside it (`--archive`) and links it from the header. `--file` defaults to `CHANGELOG.md`. |
| `bbs check [<service>…\|--all\|--run '<cmd>']` | Runs suites, typechecks, lints and builds through one queue per machine and prints one line per check. Services come from `.babysit/qa.yaml`; none named means the ones with changed files. The run survives the call that started it: exit 3 prints the ids for `check wait`. `RESULTS=<path>` is ready for `bbs autopilot verification record --file`. `status` and `stop <id>` manage the queue; reuse rules are in [operations](operations.md#one-queue-for-checks). |
| `bbs semantic-decision` | Records the calling LLM's bounded judgment in one call: `--kind <kind> --input <request.json> --llm-answers <answers.json>` validates the answers against the request and prints `DECIDED`. [Human-review policy](operations.md#settings-without-a-dashboard-control). |
| `bbs team model` | Prints the effective model policy as JSON; add `--agent codex --complexity normal --phase-class critical` to select a model/effort. Pin worker harnesses with `bbs team spawn --plan-worker|--implement-worker|--qa-worker` (default: the team lead's own agent). Defaults are built into bbs; override individual fields in `~/.babysit/settings.json` or `<repo>/.babysit/settings.json` (repo wins). `--dir` selects the assignment repo/worktree. See [model settings](../.claude/skills/team/references/model-routing.md#model-tiers). |
| `bbs team task create\|launch\|show\|list\|done\|ask\|answer\|abandon` | The team lead worker lifecycle, owned by bbs on disk (`$BABYSIT_HOME/tasks/<task>/`): `create` stores a Task spec, `launch` opens a Dispatch and starts its agent through `orca agent launch --surface terminal` (or into `--terminal`) and records verified launch evidence; the worker reports once with `done` (a succeeded `done` of a project ticket snapshots its uncommitted tree for the phase, or its `--artifacts` for an artifact-only ticket) and asks blocking questions with `ask` (exit 4 = still pending, `--resume <id>`), which Team answers with `answer`. No Orca orchestration, mailbox or heartbeat. [Worker lifecycle](../.claude/skills/team/references/worker-lifecycle.md). |
| `bbs team integrate <parent> --phase <id>` | Composes the phase's recorded snapshots (taken at each ticket's `task done`, plus any later edit) into **one commit** on local base (base itself does not move; after the phase landed, the rebuild is one fix commit against it) and checks it out detached in the phase worktree `<parent>_phase-<id>` (Orca's workspace dir when run in Orca, else `<repo>/.babysit/worktrees/`) for phase QA. Base moving since the tickets started is a plain three-way merge; a conflict is laid out with markers in that worktree (`CONFLICT=`, `RESOLVE_IN=`) — resolve it there and run `integrate` again to commit the resolution. |
| `bbs delivery show\|check\|init\|land` | How this repository's code lands and is released: the `delivery` block in the front matter of `RELEASE.md`, which Soot's factory reads too. `show [--json]` prints the settings in force with defaults, and the branch and commit they were read from; `check` validates the working tree's block and names a bad field (exit 1); `init` writes the block from flags or from the repository and keeps the prose; `land` takes base in, runs the checks, pushes the branch, opens its pull request and merges it when everything passed (`land: auto`) or leaves it to a person (`ask`): exit 3 means still waiting, run it again. [Delivery settings](../.claude/skills/references/delivery-settings.md). |
| `bbs team land <parent> --phase <id> [--commit-local <message>] [--approved <words>]` | Right after `integrate`, before any QA: fast-forwards local base to the phase commit; its worktrees stay for phase QA and fixes, and are removed when phase QA passes. If base moved since `integrate`, composes the phase again on the new tip (`REINTEGRATED=`). If a checkout of base has local edits to a file the phase changes, stops before anything moves and lists that checkout's changes (`LOCAL_CHANGES=`); with the human's permission, `--commit-local` commits them on base and lands on top. Never stashes or resets. Where `RELEASE.md` sends work through pull requests, the first run opens the phase's pull request and the run after phase QA merges it; `--approved` carries a person's yes where the block says `land: ask` without pull requests. |
| `bbs team next <parent> [--json]` | Suggests what Team does now — publish or revise the design, bind or open a phase, dispatch, integrate, verify, land, release, complete — each with its command, or who it is waiting on. Advice derived from the same snapshot and gates the verbs enforce; it changes nothing. |
| `bbs contract list\|pin\|status\|check` | Interface contracts: repo files indexed in `.babysit/contracts.yaml` (optional `owner`, consumers' `checks`), versioned by content digest. A ticket pins what it builds against; a changed pin is reported by `contract status`, never a gate; `integrate` refuses a phase that changes a contract another team lead owns and records the changed ones for phase QA; `check` runs their checks. [Contracts](../.claude/skills/references/contracts.md). |
| `bbs team readiness <parent> --action dispatch\|integrate\|land\|release --phase <id> --json` | Gates each step of a phased project: opening phase `k` needs phase `k-1` landed; integrating, landing or releasing it needs every earlier phase released and no failed release upstream. Prints `ready` and reasons; a zero exit only means the read succeeded. |
| `bbs team release <parent> --phase <id> --request` / `--skip` / `--file receipt.json` | `--request` publishes the phase's human release approval (never self-resolvable); on an `auto` phase whose base carries work outside the project it is a confirmation with a deadline (`--wait`, default 30m). `--skip [--reason]` skips an `auto` phase's release (not the last phase, not after a failure): it ships with a later release. `--file` records a `release` verdict (`RELEASED`, `ROLLED_BACK`, `PARTIAL`) after checking the released SHA contains every ticket of the phase and earlier ones. |
| `bbs team supervisor status\|install\|uninstall` | The launchd/systemd unit that keeps `bbs team watch` alive while a batch is open; `bbs team batch` installs it. `BBS_WATCH_SUPERVISOR=off` disables it. |
| `bbs update` | `git pull` + `bbs setup`, then refreshes installed Claude Code and Codex plugins; writes a `JUST_UPGRADED` marker. `bbs update check` is the cached probe — prints `UPGRADE_AVAILABLE <old> <new>` when a new release exists. A Homebrew install [updates itself](operations.md#auto-update) |
| `bbs factory check\|show\|flow\|upkeep` | The [factory](factory.md) of a repository. `check [--json]` validates `.babysit/factory/`, or the built-in default, and exits 1 with one line per problem (2 on a usage error). `show [--json]` prints its stages, gates and roles. `flow [--json]` compares the last 7 days of the base branch with the 7 before: shipped, median time from first commit to landed, share of repairs. `upkeep on [--agent claude\|omp\|codex]` schedules a weekly repair round, off until you turn it on; `upkeep off`, `status [--json]` and `run` remove it, report it and start a round now. All take `--dir`. |
| `bbs secrets` | Everything a skill reads to reach a running app. `load` (emit `export KEY='…'` for `.babysit/.env` keys not already in shell env) / `seed` — project-local credential auto-loader; `qa <probe\|list\|default-env\|check\|leak-check>` — named-environment fields (`url`, `start`, `check`, `flows`, `prepare`/`revert`) from `.babysit/qa.yaml` |
| `bbs dashboard` | Serves the dashboard + JSON API on `127.0.0.1` and opens it on the factory floor. The SPA is embedded in released binaries, so a brew-only install needs no checkout and no npm; a checkout's own `web/dist` wins when it exists. `--no-open` serves without opening, `--port` picks the port, `build` rebuilds `web/`. It answers only requests addressed to `127.0.0.1` or `localhost`. While it runs it also starts the oldest queued request of a repository once its checkout is free |

## Removed commands

These now fail as unknown commands. Use the replacement:

| Removed | Replacement | Reason |
|---------|-------------|--------|
| `bbs design` (`tokens`, `suggest`, `components`, `ux-check`) | Read the project's design doc and component/token source directly. | No workflow needs the parser or generic CSV recommendations; `design-ui` handles project context and visual iteration. |
| `bbs autopilot probe`, `bbs autopilot explain` | `bbs autopilot snapshot --json` | The skill already uses the canonical snapshot; the old probe initialized ticket state and maintained a second routing implementation. Mode is in `data.run.mode`, with policy, artifacts and gates alongside it. |
| `bbs autopilot context` | `bbs autopilot recover --json` | No skill, hook or dashboard consumes the cursor/delta cache. Recovery supplies the bounded artifact view without writing a cache. |
| `bbs ticket get-pointer <key>` | `bbs ticket get pointers.<key>` | Same field read through the existing dotted-path accessor. |
| `bbs ticket set-kind`, `set-product`, `set-window`, `loop set` | `bbs ticket import plan.yaml`, or the dashboard's `POST /api/tickets/<project>/<ticket>/fields` | Never called; import and the dashboard write the same fields. `loop show` is `bbs ticket get loop`. |
| `bbs ticket decide`, `bbs ticket record-actual` | The ticket's page in the dashboard | Never called; the dashboard is where a person decides. `bbs company log` still reads them. |
| `bbs ticket repair-relations` | `bbs ticket migrate` | Migrate runs the same repair. |
| `bbs ticket get-manifest`, `bbs ticket set-branch` | Read or edit `manifest.yaml` on the ticket | Never called; `ensure` and `init` write it. |
| `bbs ticket clear --all` | Delete a ticket in the dashboard | Never called, and it removed every project's tickets at once. |
| `bbs secrets resolve`, `is-set`, `list-prefix`, `prompt`; `bbs env`, `bbs-env` | `eval "$(bbs secrets load)"`, then read the variable | Never called; it read `config/<app>/.env.base` files no current project has. |
| `bbs secrets ensure-gitignore` | `bbs secrets seed` | Seed adds the `.gitignore` entry itself. |
| `bbs workspace` | `bbs config workspace` | Hidden duplicate. |
| `bbs agent resolve` | Orca settings; `bbs agent detect` for the current harness | The resolver was already a failure-only retirement stub. |

Snapshot and recovery do not
choose a workflow for the model: workflow selection remains in the autopilot
skill. Existing checkpoint/attempt formats and QA/release gates are unchanged.
Legacy root aliases (`slug`, `qa-config`, `update-check`) remain for older
installed packs and the frozen differential fixtures; the `config` argv0 alias
also remains part of the Homebrew install.
