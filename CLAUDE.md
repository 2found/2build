# CLAUDE.md

## 1. Think Before Coding

**Don't hide confusion. Surface tradeoffs.**

Before implementing:

- If multiple interpretations exist, name them - don't pick silently. With a human at the keyboard, ask when the choice changes what lands; a skill running unattended decides and logs it ([Auto-Decision Framework](#decisions-run-through-the-auto-decision-framework)).
- If a simpler approach exists, say so. Push back when warranted.

## 2. Simplicity First

**Minimum code that solves the problem. Nothing speculative.**

- No features beyond what was asked.
- No abstractions for single-use code.
- No "flexibility" or "configurability" that wasn't requested.
- No error handling for impossible scenarios.
- If you write 200 lines and it could be 50, rewrite it.

Ask yourself: "Would a senior engineer say this is overcomplicated?" If yes, simplify.

## 3. Surgical Changes

**Touch only what you must. Clean up only your own mess.**

When editing existing code:

- Don't "improve" adjacent code, comments, or formatting.
- Don't refactor things that aren't broken.
- Match existing style, even if you'd do it differently.
- If you notice unrelated dead code, mention it - don't delete it.

When your changes create orphans:

- Remove imports/variables/functions that YOUR changes made unused.
- Don't remove pre-existing dead code unless asked.

The test: Every changed line should trace directly to the user's request.

## 4. Goal-Driven Execution

**Define success criteria. Loop until verified.**

Transform tasks into verifiable goals:

- "Add validation" → "Write tests for invalid inputs, then make them pass"
- "Fix the bug" → "Write a test that reproduces it, then make it pass"
- "Refactor X" → "Ensure tests pass before and after"

## 2factory

2factory (called 2build until it was renamed) is a 2found product for product engineering, with a Claude Code and Codex skill pack for **autonomous** workflows — scheduled runs, background jobs, CI loops, anything where no human is at the keyboard to approve or course-correct. Repository: `2found/2build`. Follow [BRANDING.md](BRANDING.md) for names; `bbs`, `bbs:` and `.babysit` remain compatibility identifiers.

One ticket runs the `builder` autopilot workflow; a multi-ticket project runs
under `team` (formerly `foreman`). A new skill earns its place only by owning a 2factory contract,
evidence format or workflow boundary — see [docs/skills.md](docs/skills.md).
A skill that only makes sense when a human asks for it sets
`disable-model-invocation: true`, so it stays a `/bbs:<name>` command without
costing every session a listing line; never set it on a skill a workflow
invokes through the Skill tool.

The dashboard's home is a factory floor. Read [DESIGN.md](DESIGN.md) before a
UI change. [docs/factory.md](docs/factory.md) owns the factory files
(`internal/factory/`), flow and upkeep; the files draw the work and drive
nothing, except that a gate a project adds makes agents ask
([factory gates](.claude/skills/references/factory-gates.md)). [docs/factory-ui.md](docs/factory-ui.md) owns the contract of
`web/src/factory/`.

## Security

- Never commit `.env` files, tokens or keys.
- The dashboard listens on `127.0.0.1` and refuses cross-origin writes. Keep both.
- Activity files hold a kind and a time. Never write command text, paths, file
  contents or prompts into them or onto the floor.
- `web/src/factory/` runs in a sandboxed frame: no fetch, storage or outside
  address.
- Upkeep runs an agent with permission prompts off. It stays off until the owner
  turns it on for a repository.

## Working principles

Skills here should prefer decisions Claude can make and verify alone over decisions that need a human in the loop.

When writing or adapting a babysit skill:
- **Only Team depends on Orca** — keep its transport, lifecycle, and launch
  instructions under `team/`; inject worker adapters at dispatch. Other skills
  and shared preambles consume generic inputs and return artifacts/status.
- **Write only babysit-specific context** — assume a capable model knows ordinary engineering, debugging, planning, and writing practices. Keep commands, schemas, state/ownership contracts, thresholds, product policy, and non-obvious failure constraints. State each rule once in its owning file; link to it from consumers. Remove general tutorials, motivational prose, repeated rationale, and redundant examples instead of moving them into another loaded reference.
- **Prefer decisions over prompts** — default to deciding and logging the decision. Reach for `AskUserQuestion` only when the alternative is a wrong assumption that would land wrong code (see below).
- **Strong self-verification** — run the type-checker, tests, or browser check before declaring done; don't rely on a human to notice regressions.
- **Bounded blast radius** — never force-push, never drop DBs, never send messages without explicit durable authorization (see top-level instructions on reversibility).
- **Observable, not steerable** — emit telemetry (see below) so the human can audit *after the fact* instead of steering in the moment.
- **Write stops for the person reading** — every stop a person reads (question, handoff, `NEEDS_CONTEXT`, report) follows [owner-language.md](.claude/skills/references/owner-language.md): what happened, where to look, the command to paste.
- **Fail loud, fail local** — on unresolvable ambiguity, stop with a clear `BLOCKED`/`NEEDS_CONTEXT` status rather than guessing silently.

### Loose skills, strict workflows

Skills and workflows enforce different layers of rules:

- **Workflows enforce strict prerequisites** — they're the orchestration layer.
  When a workflow routes into a step that dispatches a sub-skill, the workflow
  hard-gates on inputs the sub-skill needs (`pointers.requirement`, `pointers.plan`,
  `origin.plan` for sub-tickets, a resolved ticket, current verification evidence).
  See `.claude/skills/autopilot/workflows/*.md` and the workflow frontmatter
  `needs-state:` declarations for the canonical pattern.
- **Skills relax those rules** — a skill can be invoked many ways: composed by
  a workflow (where the gate already ran upstream), by `/bbs:<skill>` from a
  developer terminal where the user has pasted a requirement/plan into context
  instead of writing it to disk, by an orchestrator that supplies docs via
  conversation, or as part of a partial recovery after a crash. A skill that
  refuses to run because `pointers.requirement` is empty cripples every
  non-workflow invocation. Instead, prefer **graceful fallback**: read the doc
  from `pointers.<key>` when present, fall back to conversation context when
  not, and only emit `NEEDS_CONTEXT` when neither source has the input.

The five most common over-strict patterns to avoid in skills (loosen if you
find them — workflows already cover the strict path):
1. **Doc-existence gates** — `pointers.{requirement,plan,design}` missing → don't
   exit 1; read from conversation context, fall back to disk-glob, only
   `NEEDS_CONTEXT` if both are empty AND the skill genuinely cannot proceed.
2. **Ticket-id required** — derive from branch when present, work without it
   when not (skip ticket-state writes silently, log a one-line note).
3. **Branch shape** — `feat/<ticket>_*` should be a hint, not a precondition.
   A skill running on `main` with conversation-supplied context is a valid
   shape.
4. **Git-dirty refusal** — pushed/dirty/clean is the workflow's concern (it
   wraps release gates with the appropriate policy). A skill that does
   read-only or contained work shouldn't refuse a dirty tree.
5. **Git protocol in the skill** — git belongs to Team
   ([git flow](.claude/skills/references/git-flow.md)): autopilot and every
   skill it runs edit the current checkout and leave the work uncommitted;
   Team owns worktrees, the one commit per phase, and landing. The
   one sanctioned exception is `qa`, which takes the surface lease
   (`bbs ticket surface acquire/release`) itself when a shared resource needs
   it — that is test-surface management, not topology. Other skills only edit
   the working tree. A skill invoked directly (e.g. via `/goal`) operates on
   the current checkout as-is and verifies the surface it tests actually
   serves the change, instead of enforcing how it got there.

Rule of thumb: when adding a gate to a skill, ask "does the workflow that
calls this skill already enforce this?" If yes, the skill check is dead
weight that breaks legitimate non-workflow invocations. Push the gate up to
the workflow and let the skill assume it ran.

### Decisions run through the Auto-Decision Framework

The *core* of babysit is `.claude/skills/references/auto-decision-framework.md`.
It classifies every decision as **Mechanical**, **Taste**, or **User
Challenge**, gives 6 principles for auto-answering, and routes User Challenges
to the right surface for the invocation mode. Every skill in the pack references
it — the Mechanical/Taste classifier and the "replaces judgment, not analysis"
rule are the core of how babysit decides unattended.

When adding or editing a skill, don't write new ad-hoc prompts. Classify the
decision point and let the framework route it.

### Escalation channels — design skills accordingly

Every skill always runs autonomously: decisions go through the Auto-Decision
Framework, and skills *never* prompt mid-flight for taste, style, or cosmetic
choices. The only thing that varies between runs is the **delivery channel**
for `NEEDS_CONTEXT`, picked by `AGENT_ROLE` (or legacy `GT_ROLE`):

- `AGENT_ROLE=developer` (default, no env var) — render `NEEDS_CONTEXT` as a
  single `AskUserQuestion`. The human is at the Claude Code terminal.
- `AGENT_ROLE=dashboard` — publish the question as a durable approval record
  (`bbs ticket approval publish`) and block on `approval await`. The human
  answers in the web dashboard, where the artifacts are readable; nobody is
  watching this terminal.
- Caller-supplied channel — the outer invocation provides its escalation
  adapter. Team injects its worker transport contract; member skills do not
  depend on that runtime.
- `AGENT_ROLE=mayor|general|scanner|...` — emit the structured `NEEDS_CONTEXT`
  block. An orchestrator (babysit-office, gastown, cron) relays via its own
  channel. `AskUserQuestion` here would hang the run.

When you write a skill, don't branch the *behavior* by mode — branch only the
*delivery surface* for User Challenges and the final taste-decision gate. The
analysis, artifacts, and decision logic are identical either way.

**The operational rules — when to escalate, the `NEEDS_CONTEXT` format the
orchestrator expects, the `INVOKER` values — live in
[.claude/skills/references/preamble.md § Escalation channels](.claude/skills/references/preamble.md#escalation-channels).**
That file is loaded at skill-invocation time regardless of which repo the skill
runs in. *This* `CLAUDE.md` is only in context when someone is working inside
the babysit repo itself; non-`developer` invocations from babysit-office or
gastown won't see it. Keep runtime rules in preamble.md; keep authoring
guidance here.

`autopilot` is the skill that makes the rest of babysit usable unattended. Core units plan, implement, review, and QA; domain skills stay directly invocable. `autopilot` is a **goal proxy**: init owns durable state (ticket, requirement, plan) on the current checkout — it never manages git topology — then the work loop runs in the same session (a human-typed `/goal` or the agent's own goal tool holds the same completion condition) — inside it the model works free-form with full context, the workflow file is a mode router + gate list rather than a script, and the persisted `review-pr`/`qa` verdicts are the terminal condition.


When to reach for it (and how to think about it when editing it):

- **The composition problem it solves is context, not control flow.** Chaining `plan-draft` → `implement` ad-hoc can lose the plan and handoff state if the session crashes or gets compacted. `autopilot` runs the workflow in one session, and checkpoints all state to disk (`checkpoint.json`, `plan.md`, `requirement.md`, `handoffs/`) after each step. A fresh session after a crash re-reads the workflow + checkpoint and picks up at the next step — no conversation memory required.
- **Prefer `/bbs:autopilot <workflow> <ticket>` over hand-chaining skills** whenever one ticket needs >1 heavy skill, or when the user's ask could be "build this whole thing." Inline free-text (`/bbs:autopilot <one-line requirement>`) routes to the `builder` workflow, which creates the ticket, seeds `requirement.md`, and picks its own one-ticket mode (child / implement / build / verify) from ticket state. A decomposed parent routes to `team`; autopilot never orchestrates its children.
- **Workflows are markdown, not code.** `.claude/skills/autopilot/workflows/*.md` (built-ins: `builder`, `new`, which starts a project in an empty checkout, `market`, which shows its prototype to people before the build, and `upkeep`, which fixes one costly thing, by hand or weekly) and `.claude/workflows/*.md` (per-project). Steps are `## <step-id>` headings with optional `> needs:` / `> produces:` directives. Workflow frontmatter declares `needs-state:` prerequisites so autopilot's Assign phase can route deterministically. Adding a new workflow is a file, not a refactor. See [authoring.md](.claude/skills/autopilot/references/authoring.md).
- **When editing autopilot or its workflows**, disk state must always be *sufficient*: on cold start or resume, re-read the workflow file and checkpoint, re-derive `$TICKET` through the identity ladder (`BABYSIT_TICKET` → manifest cwd-match → branch regex). That's the crash-survival contract — anything that makes resume *require* in-context state is a regression. But sufficiency is not amnesia: within a continuous session the model keeps using what it already learned; a rule that forces a healthy session to behave like a cold one caps run quality at the worst case.

### Human checkpoints shape where workflows stop

Workflows are split along the four points where a human actually adds value:

1. **Requirement accepted** → `requirement.md` on the ticket. Autopilot drafts it in Flow steps 1–2 and stops at `--stop-after=requirement` if requested; requirement drafting is part of autopilot, not a separate skill.
2. **Plan accepted** → `plan.md` on the ticket. Owner: autopilot init via `plan-draft` (builder's build mode when init didn't seed it). User-facing work runs `design-ui` first, in a `pro`-tier subagent, so the plan carries the UI spec and prototype **before** the design approval, which is one question, never a block to paste. `--auto` judges it in-session and builds on; `--stop-after=plan` stops here.
   **Team meets the human twice**: the brief (spec confirmed, then one basic design approved before any phase ticket) and the handover (the last phase's release request, the only `ask` phase). Ticket plans between them never wait on the human. `--auto` delegates the design approval, never a release go. Owners: [project contract](.claude/skills/team/references/project-contract.md) for the brief, plan approvals and the safety floor, [phases](.claude/skills/team/references/phases.md) for release modes and the handover, [operations](docs/operations.md#who-approves-hold-and-grant) for hold and grant. Two things no posture reaches: a money, auth or irreversible-data plan under a design the lead approved for itself goes to a human (or, under a caller's [standing consent](.claude/skills/references/standing-consent.md), to a fresh reader), and a rubric that can't be filled ends in `BLOCKED` with the gaps named.
3. **QA ready** → work implemented, reviewed, checked with `qa` or a named fallback, and left uncommitted in the checkout. Owner: `builder` (implement / build / child / verify modes), the default end-to-end stop. For a multi-ticket project `team` owns it one release phase at a time: ticket sessions plan, build and run focused checks; the phase becomes **one commit** landed on local base (or, where the repository's `delivery` block says so, merged through a pull request once its QA passed); one review and a cumulative QA run on exactly that commit; release waits on it. `bbs team readiness --phase` enforces that order, and verdicts are always verified from disk. Owners: [git flow](.claude/skills/references/git-flow.md), [phases](.claude/skills/team/references/phases.md), [phase QA](.claude/skills/team/references/phase-qa.md), [delivery](.claude/skills/team/references/delivery.md).
4. **PR ready** → a human reviews the QA handoff and, if the team wants a PR, invokes `create-pr`. No workflow crosses this checkpoint: autopilot never commits (the one exception is the `new` workflow's skeleton commit on a repository it started from empty), and Team's only commits are the phase commit (and its QA fix commits) it lands on local base; nothing reaches a shared base before phase QA passes, and nothing is pushed to one without a pull request before the release. A single ticket committed, pushed or PR'd on its own is unfinished work, not a delivery.

When adding or editing a workflow, be explicit about which checkpoint it stops at, and make sure the final step's handoff comment ends with a `Next:` line pointing at the human's next action (read + accept plan, review QA evidence, run `create-pr`, etc.). A workflow that crosses a checkpoint without stopping should say so in its frontmatter description (see `builder.md`).

Pick the workflow whose stop-point matches the checkpoint you want to own. `/bbs:autopilot <workflow> <ticket>` runs the whole thing end-to-end in one session; if it crashes mid-workflow, re-dispatching resumes from the last checkpoint on disk.

## Skill inventory by `INVOKER` compatibility

When composing an autonomy workflow (scheduled run, orchestrator pipeline, CI
loop), pick only from the **`INVOKER`-agnostic** column. The
**`developer`-only** skills hang when run without a human — use them from a
terminal or wrap them in an orchestrator that can relay `NEEDS_CONTEXT`.

| Compatibility | Skills |
|---------------|--------|
| **`INVOKER`-agnostic** (safe to chain unattended) | `agent-first-docs`, `architect`, `autopilot`, `browser-use`, `create-pr`, `design-ui`, `harness-audit`, `humanizer-vi`, `image-gen`, `implement`, `investigate`, `niche-audit`, `perf-audit`, `plan-draft`, `qa`, `recon`, `release`, `review-pr`, `semantic-decision`, `setup-project`, `team`, `telemetry-review`, `test`, `token-audit`, `triage`, `ui-audit` |
| **`developer`-only** (require a human at the keyboard) | `marketing-video`: the owner reads the first script before anything is voiced (`mvf approve`) and signs in to a provider for the judge (`! soot login`). Unresolved setup policy uses the caller's `NEEDS_CONTEXT` channel. |

Team reaches its parent human design checkpoint by default; unattended callers
must explicitly pass `--auto` to delegate routine project design reviews. Child
reviews, artifact requirements, holds, safety floors and release modes still apply.

Rules of thumb when wiring a workflow:
- Treat "`developer`-only" as a hard stop for non-`developer` orchestrators.
  If you need that capability unattended, add a code path that emits
  `NEEDS_CONTEXT` instead of calling `AskUserQuestion`.
- Before adding a new skill to the `INVOKER`-agnostic column, confirm it
  follows the single-mode pattern in
  [preamble.md](.claude/skills/references/preamble.md) and routes decisions
  through the Auto-Decision Framework.

## Layout

```
babysit/
├── bbs              # the multicall binary (gitignored; `go build -o bbs ./cmd/bbs`)
│                    #   bbs secrets   .babysit/.env loader + env resolve/is-set/prompt + qa.yaml
│                    #   bbs config    ~/.babysit/config.yaml, + workspace (multi-repo registry)
│                    #                 and repo (<repo>/.babysit/config.yaml)
│                    #   bbs autopilot checkpoint + timeline runner behind the autopilot skill
│                    #   bbs ticket    ticket identity (the big subcommand); `ticket env` derives
│                    #                 slug / branch / ticket from git remote + branch
│                    #   bbs factory   check/show/flow/upkeep
│                    #   bbs delivery  show/check/init/land: how this repository's work lands
│                    #                 (the `delivery` block of RELEASE.md, shared with Soot)
│                    #   bbs upgrade (+ upgrade check), dashboard, team (alias foreman), …
│                    #   bbs hooks <name>   release gate, session writer, repo pre-commit
│                    #                 (compiled subcommands, not files)
│                    #   bbs setup     installer — builds bbs + links it into ~/.local/bin/
├── hooks/             # command-hook manifest + OMP extension adapter (see docs/artifact-gated-approval.md)
├── tests/             # shell + python suites for bins, workflows, and autopilot integration
│                      #   (tests/fixtures/lib/ — shared shell library, lock.sh)
├── docs/              # identity, workspaces, operations, artifact-gated-approval, …
├── web/               # dashboard SPA (Vite/React) over ~/.babysit state, with the
│                      #   embeddable factory UI in src/factory/; release
│                      #   builds stage it into internal/webui/dist for //go:embed
│                      #   (scripts/build-webui.sh), so brew-only installs can serve it
├── RELEASE.md         # release profile; its `delivery` block says how work lands here
└── .claude/
    └── skills/        # see "Skill inventory by `INVOKER` compatibility" above
```

Skills are namespaced with the `bbs:` prefix when installed globally (e.g. `bbs:implement`).

## Workspaces — three meanings, one registry

"Workspace" names three different things here: an **Orca terminal** (a visible
worker's tab), the **worktree pool** (`<ticket>_<slug>` checkouts — in Orca's workspace dir
when cut from an Orca terminal, else `.babysit/worktrees/`),
and the **registry workspace** (`bbs config workspace` — a named list of repos that
form one product). When you write output or docs, meaning 3 always carries its
name ("workspace acme"), meaning 1 always carries the `Orca` prefix, and
meaning 2 is called a worktree. See [docs/workspaces.md](docs/workspaces.md)
for the registry's files, the `RELATED_*_REPO` fallback rule, and the
`BABYSIT_HOME` test guard.

## Ticket identity

A ticket is identified by three signals, in priority order:

1. **`BABYSIT_TICKET`** env var — autopilot sets it on each `bbs` call;
   `bbs ticket session attach <id>` prints the export for a fresh shell.
   Always wins.
2. **`tickets/<ticket>/manifest.yaml`** — durable identity anchor; one row
   per repo with `name / branch / canonical / worktree / base / pushed`.
3. **Branch regex** `^(feat|fix|chore|bug|refactor|hotfix)/<ticket>_<slug>` —
   the legacy fallback. Pre-`manifest.yaml` ticket dirs still resolve here.

`bbs ticket resolve` walks the ladder; conflicts (e.g. `BABYSIT_TICKET=A` on
a `feat/B_…` branch) exit 2 with a 3-line BLOCK. There is exactly one
identity codepath. Schema lives in [docs/identity.md](docs/identity.md).

Sessions persist at `~/.babysit/sessions/<id>.yaml` via the
`bbs hooks session-writer` plugin hook (SessionStart, after shell tools and in
the background before other tools; ticket from the cwd's worktree dir or branch,
else the one `bbs autopilot checkpoint` bound) — the preamble's
session-writer block is best-effort only, since skills aren't guaranteed to
execute it. `bbs ticket session list / attach / end` manage them; `attach`
echoes `export BABYSIT_TICKET=…` so a fresh shell can recover identity after
a crash.

## Install

```
go run ./cmd/bbs setup --full       # builds bbs → ~/.local/bin/, prints Claude Code, Codex and OMP plugin commands
go run ./cmd/bbs setup --uninstall
```

## Releasing — version bumps

Use [.claude/skills/release/SKILL.md](.claude/skills/release/SKILL.md)
with [RELEASE.md](RELEASE.md) for the complete delivery and post-release contract.
`--local` runs checks/build/distribution on the operator's machine without CI
runtime; its workflow guard restores original workflow states afterward.
Autopilot still stops at its existing QA handoff and does not invoke release.

When bumping the version (any change to `VERSION`), **always update the plugin
manifests in the same commit: `.claude-plugin/marketplace.json` for Claude Code,
`.codex-plugin/plugin.json` for Codex, and `package.json` for OMP**. The plugin
loaders use those files to detect upgrades — a stale version can leave users on
old skills.

Five fields must stay in sync across plugin ecosystems:

| File | Field | Plugin |
|------|-------|--------|
| `VERSION` | bare version string, e.g. `1.4.2` | all |
| `.claude-plugin/marketplace.json` | `metadata.version` | Claude Code |
| `.claude-plugin/marketplace.json` | `plugins[0].version` | Claude Code |
| `.codex-plugin/plugin.json` | `version` | Codex |
| `package.json` | `version` | OMP |

Quick check: `rg -uu 'version|^[0-9]' .claude-plugin/ .codex-plugin/ package.json VERSION` — all five should show the same value. CI enforces this too: `.github/workflows/release.yml` fails the run when they disagree, rather than shipping a plugin that misreports its own version.

**Bumping VERSION on `main` is the release.** Other work lands on `main` through
a pull request (`bbs delivery land`), and `scripts/land-check.sh` refuses one
that changes `VERSION`: only `release`, with the owner's yes, pushes that commit.
`release.yml` validates all five
version fields, calls the full test workflow, then tags the verified source.
Dependent distribution jobs build the four CLI archives (with the dashboard
embedded), the `2build-pack` archive and versioned docs/download metadata, commit the
formula's checksums, and publish the complete draft last. Ordinary pushes with
an already tagged version do not release. A manual `v*` tag must match `VERSION`;
workflow dispatch with an existing tag resumes an unpublished release.

The version is never derived from commit messages. Tagging and distribution
stay in one dependency graph: `GITHUB_TOKEN`-created tags do not start another
workflow. Published assets/tags are immutable; fixes need a new version.
`DOWNLOADS.md`, `release.json` and `checksums.txt` are assets of each release and
its body links the matching docs. 2factory ships a CLI with an embedded web
dashboard, not a separate native desktop app.

## Go tests

While working, run what you touch: `scripts/go-test.sh ./internal/cmd -run TestLand`.
A finished change runs the tests of the packages and commands it touched. The whole
suite, `scripts/go-test.sh` with no arguments, is for a release: it
splits `internal/cmd` over processes, at low priority, one run per machine at a
time. Do not add `t.Parallel` there; the tests share cwd and environment. Test
repositories come from `copyRepo`, and git calls go through `git.Run`, which
remembers only answers a command cannot change.

## Telemetry

Logged events land under `~/.babysit/analytics/skill-usage.jsonl`. Because babysit runs unattended, telemetry is the *primary* feedback channel — treat it as load-bearing, not decoration.
