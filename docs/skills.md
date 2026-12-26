# Skill index

You type a handful of commands, one per step of the 2found loop. Autopilot and
Team run the other skills for you as steps of their work.

## Commands you type

| Step | Command | Stops at |
|------|---------|----------|
| Prototype an idea | `/bbs:autopilot "<idea>"` in an empty folder (or no idea: it asks, then offers three) | A clickable prototype you approve, after at most three questions. Nothing is installed or committed |
| Show it to people | `/bbs:autopilot` (or `/bbs:autopilot market`) | A page search engines can read with the prototype on it, two posts and a filled-in video command. It goes online only on your yes; you post |
| Read the reactions | `/bbs:autopilot market "<numbers and comments>"` | One recommendation against the rule set beforehand: build, change or stop. You decide |
| Set up the real product | `/bbs:autopilot` | A runnable repository: services scaffolded from [starters](starters.md), local setup, release documents, the 2build harness and `docs/BACKLOG.md` of paste-ready `/bbs:autopilot` lines. One skeleton commit; nothing is provisioned or deployed |
| Do the next step | `/bbs:autopilot` with nothing after it | Whatever the project's files say comes next, down to the next backlog item ([order](../.claude/skills/autopilot/references/next-step.md)) |
| Connect a project | `/bbs:setup-project`, then `/bbs:harness-audit` | 2build config, QA target and project docs; AGENTS.md checked against the code |
| Prototype a screen of an existing product | `/bbs:design-ui "<screens>"` | A clickable prototype for you to approve |
| Build one ticket | `/bbs:autopilot "<requirement>"` — feature or bug fix (auto-selects build/implement/child/verify) | QA-verified change, left uncommitted |
| Build a whole project | `/bbs:team "<project>"` — an autonomous product team on Orca: you confirm the spec and approve the basic design, then review the handover | A reviewed product, one commit per phase with cumulative QA, released on your go at handover; in-scope feedback fixed by the team |
| Check performance | `/bbs:perf-audit "<feature>"`, or no target for the whole system | A report in two parts: the owner part first (what people feel in seconds, why, numbered recommendations with cost, risk and the command to paste), technical detail below a divider ([guide](performance-and-architecture.md)) |
| Release | `/bbs:release` (`--local`, `--dry-run`, `--prepare`, `--resume <tag>`) | Verified distribution, deploy and hypercare |
| Market video | `/bbs:marketing-video "<goal>"` | Per-platform video files (TikTok, YouTube, Reels, X, LinkedIn) from a script a simulated panel could retell; you read the script, then post them yourself |

Autopilot has three built-in workflows: `builder` for one ticket, `new`, which
autopilot picks in a folder with no project (or `/bbs:autopilot new "<idea>"`),
and `market`, which shows an approved prototype to people before the build.
There is no separate command for them. A project may add its own under
`.claude/workflows/`. Every stop a person reads follows
[owner language](../.claude/skills/references/owner-language.md): what happened,
where to look, the command to paste.

`humanizer-vi` edits Vietnamese prose (scripts, captions, docs, EN → VI
translations) for AI and translationese tells; it is the Vietnamese edition of
[blader/humanizer](https://github.com/blader/humanizer) and needs no `bbs`.
The agent picks it up when it writes or reviews Vietnamese, or type
`/bbs:humanizer-vi`.

`marketing-video`, `agent-first-docs` and `niche-audit` belong to the market
step of the loop, not to product engineering. When 2market ships they move to
its namespace and keep a `bbs:` alias.

### From an audit to a release

Each step leaves files the next one reads, so any of them can start in a fresh
session.

| Step | Command | Leaves |
|------|---------|--------|
| Find work | `/bbs:ui-audit`, `/bbs:perf-audit`, `/bbs:harness-audit`, `/bbs:architect`, `/bbs:telemetry-review` | A ranked report and, for three fixes or more, `tickets.yaml` ([format](../.claude/skills/references/findings-to-tickets.md)) |
| File it | `bbs ticket import tickets.yaml` (the audit runs it) | Backlog tickets with acceptance criteria; importing again adds nothing |
| Build one | `/bbs:autopilot <id>` | A reviewed, QA-verified change, uncommitted |
| Build many | `/bbs:team "backlog: <id> <id> …"` | You approve the list once; one worktree per ticket, one commit per phase on local base, reviewed and QA'd |
| Release | your go at Team's handover, or `/bbs:release` | Deploy and hypercare |

Several autopilot sessions editing one checkout have to coordinate by hand, and
every message between them re-reads both contexts. For parallel work use Team,
or give each session its own worktree
(`bbs ticket ensure --ticket <id> --mode=worktree`).

### Roles → commands

The start guide names five kinds of work. They are roles you play, not
commands; each maps to a command you already have.

| Role | Work | Command |
|------|------|---------|
| Prototyper | Try a risky idea before building it | `/bbs:design-ui`; a throwaway code spike is a direct agent task |
| Builder | A feature or bug fix through review and QA | `/bbs:autopilot` (`/bbs:team` for a phased project) |
| Sweeper | Simplify without changing behaviour | Claude Code `/simplify`, or `/bbs:review-pr` |
| Grower | Copy, conversion, a growth experiment | `/bbs:marketing-video`, `/bbs:agent-first-docs`; a copy or flow change goes through `/bbs:autopilot` |
| Maintainer | Failures, security, dependencies | `/bbs:autopilot` (it investigates first); `/bbs:investigate` for root cause only; Claude Code `/security-review` |

## Steps the workflows run

Autopilot and Team call these on their own. Type one only for a focused job
outside a workflow.

| Need | Skill |
|------|-------|
| Plan without coding | `/bbs:plan-draft` |
| Implement a scoped change | `/bbs:implement` |
| Add missing behavioral coverage | `/bbs:test create` |
| Audit weak, redundant or unrun tests | `/bbs:test audit` |
| Measure and optimize test lanes | `/bbs:test optimize` |
| Root-cause a bug | `/bbs:investigate` |
| Baseline and verify a performance change | `/bbs:perf-audit` (`verify <report>`) |
| Focused browser check | `/bbs:browse` |
| Full test/fix browser loop | `/bbs:qa` |
| Pre-landing code review | `/bbs:review-pr` |

`semantic-decision` makes bounded judgments inside the workflows (judged by the
current LLM). It sets `user-invocable: false`,
so it is not in the `/` menu.

## Occasional commands

These set `disable-model-invocation: true`: they are not in the model's skill
listing, so the agent never picks them up on its own — type the command.

| Need | Skill |
|------|-------|
| Create a pull request after human review | `/bbs:create-pr` |
| Classify and unblock a stalled/BLOCKED run | `/bbs:triage` |
| Turn 2build's own telemetry into ticket-ready findings | `/bbs:telemetry-review` |
| Find where session tokens and background context go, rank savings | `/bbs:token-audit` |
| Audit a running app's UI against the UI bar: broken or duplicated flows, complexity, text, component and loading drift, UI speed; inventory work flows | `/bbs:ui-audit` |
| Map the current architecture and design the next generation: diagrams, headroom, a scaling roadmap with measured triggers; `new` designs the smallest system for a product with no code yet ([guide](performance-and-architecture.md)) | `/bbs:architect` |
| Evaluate external code | `/bbs:recon` |
| Docs, quick start or marketing page built around one agent prompt; agent-readable Markdown | `/bbs:agent-first-docs` |
| Find or audit a small-business niche for a one-person company or a product owner: growing market, customer words, trend check, brand gap; GO/WATCH/DROP with every claim sourced and the cheapest test first | `/bbs:niche-audit` (`find [<seed>]`, `audit <niche>`) |
| Draw an image or cut one out locally (Qwen Image, RMBG-1.4; no account); marketing-video's `mvf art` uses it | `/bbs:image-gen` |

Renamed, old commands still work: `release-prd` → `release`,
`analytics-review` → `telemetry-review`, `foreman` → `team`.

## Skill boundary

`release` reads the target repo's release profile (`RELEASE.md`,
`.babysit/release.md`, or the linked inline instructions). Use
`/bbs:release --local` when CI quota is exhausted: checks and builds run
locally, required artifacts are published manually, and affected automatic
workflows are guarded/restored. `/bbs:release --local --dry-run` reports
the plan without mutations; `--prepare` stops before remote delivery and
`--resume <tag>` recovers a partial release. Options are skill instructions,
not a new CLI subcommand. Codex uses `$bbs:release` with the same options.
Autopilot's existing QA checkpoint does not grant release authority.

A standalone skill earns its place by owning a 2build contract, evidence format,
repo convention or workflow boundary. Ordinary reasoning, brainstorming, copy
and script writing are direct agent tasks.

Removed shortcuts: `conversion-fix`, `copy-rewrite`, `growth-experiment`,
`office-hours`, `reason`, `social-content`. Ask the agent directly for those
jobs, and use `agent-first-docs` for the product activation/docs standard.

Removed with the archetype model: the `prototype`, `sweep` and
`maintain` skills and the `prototyper`, `sweeper`, `grower` and `maintainer`
workflows (telemetry: `builder` ran 396 times, the four others 7 in total). A
spike is an ordinary agent task; simplify with Claude Code's `/simplify` or
`review-pr`; audit security with `/security-review`; fix a bug with
`autopilot` (`investigate` inside it). `fix-pr` is gone too — ask the agent to
address the PR's review comments; `product-marketing-page` merged into
`agent-first-docs`. The reasoning benchmark remains archived
under `tests/reason-bench`; it is not an installed skill.

`create-pr` retains PR and ticket-state protocols; `telemetry-review`
retains telemetry interpretation; `triage` retains bounded checkpoint recovery.
Low personal usage alone is not a reason to remove these contracts.
