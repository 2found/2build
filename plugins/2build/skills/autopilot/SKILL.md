---
name: autopilot
description: "Deliver one ticket end-to-end from a requirement or accepted plan to a verified, releasable change left uncommitted in its checkout. Own implementation, review fixes, QA, and evidence across resumes; the default for any size of change, including a day-long one. In a folder with no project yet, start one from an idea (or none): a prototype, a market round to show it to people, then scaffolded services and a feature backlog; with nothing after the command, do the project's next step. Use team only for phased releases, independent phase verification or parallel work on disjoint parts."
---

> **Prerequisite — the `bbs` CLI.** Every command below shells out to `bbs`.
> Install it first: `brew install 2found/2build/bbs` (macOS/Linux), the release
> tarball on Linux, or WSL/Git-Bash on Windows (no Windows binary is published);
> `go run ./cmd/bbs setup` from a checkout works on any OS. Without `bbs` the
> skill reports `BBS_DEGRADED` and stops.

# autopilot
Take one ticket from requirement to a verified, releasable change left
**uncommitted** in the checkout this session was started in. **Autopilot is an
assistant, not an orchestrator**: it cuts no branch or worktree and never
commits, pushes or opens a PR. The human commits after a direct run; under
`team` the lead lands one commit per phase ([git flow](../../shared/git-flow.md)).

After a compaction or in a cold session, first re-read this file, the checkpoint,
`requirement.md`, `plan.md` and the file for the step in hand:

| Moment | Read |
|---|---|
| A fresh invocation: ticket, routing, harness | [init.md](references/init.md) |
| An open Team Dispatch | [team-assignment.md](references/team-assignment.md), instead of the loop here |
| The routed workflow | `workflows/<name>.md`, default [builder](workflows/builder.md) |
| Before any subagent step | [subagent-steps.md](references/subagent-steps.md) |
| Before review or QA | [gates.md](references/gates.md), [verification.md](references/verification.md) |

Follow [the preamble](../../shared/preamble.md) and the
[Auto-Decision Framework](../../shared/auto-decision-framework.md). Shared refs
(`../../shared/*.md`) are filesystem paths beside this skill's directory, so read them by path, not as `skill://`.

## Completion condition
A goal tool is set with this, and every run holds itself to it:
```
<ticket> is done: acceptance criteria verified on the uncommitted tree,
current review-pr and qa gates passed, no unresolved material findings,
release readiness checked, evidence and handoff persisted —
or a NEEDS_CONTEXT / BLOCKED status block printed verbatim.
```
- `DONE`: every acceptance criterion has current evidence, no material finding
  remains, and the change can go to the authorized release step with no more work.
  It does not mean published or deployed. `DONE_WITH_CONCERNS` is only for
  nonblocking residuals. A missing required check or unmet criterion is
  `BLOCKED`/`NEEDS_CONTEXT`. A report-only workflow keeps its report outcome and
  never claims release readiness.
- Map each criterion to its check and evidence in the plan and handoff. Derive
  checks from the requirement and the repository's release/CI commands, failure
  paths included; add build, packaging, migration, compatibility or rollout checks
  only where the change needs them. A named fallback proves the same behavior: a
  unit check never stands in for a required browser journey.
- **Scope.** One ticket, one workflow; it ends when its accepted criteria pass.
  Never stop, block, defer or ask the user to switch to `team`
  because the work is long or large.
  Extra findings go under `## Remaining` in the handoff, with their evidence; a
  request outside the ticket gets its own ticket in a **fresh session** (one line,
  with the command to paste). Never invoke autopilot recursively, message other
  sessions to run them, or put several writers in one checkout.

## Stops and approvals
Implementation, review, fixes and QA are agent work: once building starts, never
stop for routine findings, cosmetic choices or repairable failures. Taste
decisions are summarized in the handoff. For a judgment about needing human input
use `../semantic-decision/SKILL.md` kind `human-review`: repair local gaps,
escalate genuine User Challenges, and honor every explicit stop or approval
before a model recommendation. A truly human-only decision ends in `NEEDS_CONTEXT`
naming the exact missing input. These always stop a run, `--auto` included:
`--stop-after=<requirement|plan>`, an approval the invoker holds (a lead's plan
approval), the decision floors, an unconfirmed agent-drafted requirement, and a
gate the project declares in `.babysit/factory/`
([factory gates](../../shared/factory-gates.md)).

### Design approval
Without `--auto`, a run whose init produced a plan or prototype asks once before
building — a question, never a block to paste — through the invocation's channel:
`developer` one `AskUserQuestion`, `dashboard` a `--kind plan` approval record.
Its wording is in [init.md](references/init.md).
- **Approved** → `BABYSIT_TICKET="$TICKET" bbs ticket set-pointer design_approved true`,
  so a resume does not ask again, and enter the work
  loop in the same turn, as Autonomous entry steps 2–3.
- **Changes requested** → revise the design or plan from the note and ask again.
- **Nothing to review** (an `XS` change, a plan accepted before this invocation,
  verify mode) → no question; enter the work loop.

### Autonomous entry (`--auto`)
Nobody will answer a prompt. A Team assignment, `SPAWNED=true` and an open Team
Dispatch imply it. Record it once with `BABYSIT_TICKET="$TICKET" bbs ticket
set-pointer autopilot_auto true`, so a resume keeps it.
1. Never ask for design approval or stop to wait for one.
2. If this agent has a goal tool in **its own tool list** (Codex's `goals`, OMP's
   goal mode), set it with the completion condition and keep working. A slash
   command only a user can type (Claude Code's `/goal`) is not one: never ask anyone to type it.
   Autopilot never asks anyone to paste or type `/goal`.
3. Otherwise enter the work loop directly in this session: do not end the turn
   until the condition holds or a terminal status block is printed, except to
   [wait for a subagent](../../shared/preamble.md#subagents).
4. Judge the design checkpoint in session: `human-review` on the plan/prototype,
   continue on `proceed`, repair `revise` once in place. A genuine User Challenge
   ends the run with a `NEEDS_CONTEXT` block through the invocation channel.

### Standing consent
When the preamble printed `STANDING_CONSENT`, [that file](../../shared/standing-consent.md)
decides who approves the spec and the plan, with or without `--auto`: each gets
an approval record before code, in place of the design question, step 4 and the
money, auth and irreversible-data stop.

## The work loop
The workflow file is a mode router plus gate list, not a script: pick the mode from
durable state, honor the gates, and work freely between them.
- Read `bbs autopilot snapshot --json` once at entry; accept it only with
  `schema_version: 2` and `ok: true`, else read the ticket files. It is a
  read-only packet, never readiness or permission to finish.
- Checkpoint at milestones (plan seeded, implementation verified, findings fixed,
  QA verdict), mirrored in the native task list and rebuilt from disk on
  re-entry. Disk must always be enough for a cold session; a live one uses what it
  already learned.
- Outside a Team dispatch: `bbs ticket set-status in_progress` at entry,
  `in_review` with the `DONE` handoff, `blocked` with a terminal `BLOCKED`. Under
  Team leave status alone; the lead owns it.
- "Run `<skill>`" means load and execute that skill, never approximate it:
  `plan-draft`, `design-ui`, `implement`, `review-pr`, `qa`, `investigate`, and
  `perf-audit` (a requirement citing its report uses that report as the baseline
  and `verify <report>` as acceptance evidence; `audit` only when none exists).

### Subagent steps (`design-ui`, `plan-draft`, `investigate`, `perf-audit`, `implement`)
Read [subagent-steps.md](references/subagent-steps.md) before the first one. They
run **one at a time** (two for a milestone pair), never beside another editing step
or a gate. This session keeps the checkpoint, every gate and the judgment of what
comes back; a subagent never decides readiness. `design-ui` always runs in one on
the `pro` tier, `implement` on `flash`; model and effort are passed on every call.
Review and QA fixes are coded here.

### Team ticket assignment
An open Team Dispatch (the launch prompt names it, `bbs team task show <task>
--spec` confirms it, even when a state echo says `SPAWNED=false`) replaces this
loop: plan, approval, build and focused checks, one `task done`; review and QA
belong to the phase. Honor the spec's `AGENT_ROLE=orca` and
use the spec's worker lifecycle instead of asking for design approval. It outranks
the workflow's mode selection. A direct run never loads that file.

### Current-session gates (`review-pr`, `qa`)
Both gates are judged in this session, on the session's model: neither
gate is ever dispatched to a child, a second session, or an external process.
`review-pr` needs its own three subagents: a session that cannot start them records
`BLOCKED`, never a lower effort. Only QA's mechanical execution goes to an executor subagent, which returns
evidence, never a verdict.
1. Begin each gate with `bbs autopilot verification begin`, run the real skill,
   then `record`. That command is the only writer of gate evidence, and it is what
   the push/PR hook and `bbs team task done` read; `set-verdict` refuses both
   names.
2. **Review once.** One `review-pr --fix` pass is the review gate, on the
   complete ticket diff. Its fixes, QA fixes and repairs are proven by the checks
   they record, never by another review. Nothing stales a recorded gate.
3. **One gate at a time.** Finish review and its fixes, then `qa`; neither runs
   beside implementation. Every step runs the tests of what
   changed; the full suite is the release's.
4. **Accept evidence, not completion text**: from this attempt and this change.
   Persist each full report the skill did not:
   `BABYSIT_TICKET="$TICKET" bbs ticket set-review --skill <review-pr|qa> --body-file <path>`. A
   crash, a missing report or an inadequate check is not a pass: fix and re-run
   the gate, or record `BLOCKED`. A missing capability is never a fabricated PASS.
   Never replace a failed gate with your own success, or rewrite old evidence.
   Unresolved material findings go in `unresolved_findings`, required coverage
   that could not run in `limitations`.
5. QA includes at least one validation, error, empty or responsive case, and a
   `CLEANUP:` line; without it the verdict is incomplete.
6. "Implemented but not QA'd" is incomplete. Under Team a gate that is not needed is
   named with `bbs team task done --no-gate "<why>"`; a missing gate is a concern to
   report, not a reason to stall.
7. Finish on `bbs ticket readiness --action review --json` with `data.ready: true`.

### Repair until the final change passes
1. Triage every finding with semantic-decision kind `review-finding`: a
   reproduction you ran against the real code (name it when it cannot run), cited
   guards and callers, the review verdict ladder. Reuse a recorded decision. Fix
   in-scope defects; use `investigate` when the cause is unclear. Record the
   evidence for refuted or nonblocking ones. Required behavior is never deferred to
   get a green verdict; unrelated improvements stay out.
2. After a fix, rerun the affected checks only.
3. Persist each failure, attempted fix and result; retry with a changed hypothesis.
   Before the second attempt record `premise: the fix assumes <X>` and observe X on
   the real artifact: `holds`, `fails` (stop fixing, hand premise and evidence to
   `investigate`) or `inconclusive` (go on, report it as unconfirmed). A resume
   reads the recorded premise.
4. Three failed attempts at one blocker end in `BLOCKED` with the reproduction and
   the exact missing capability or decision. Never reset that count on resume or
   count a live check as a failure. Finish independent in-scope work first.

### Process cleanup gate
Keep a ledger in the checkpoint of every external process a step starts (browser
session and namespace, server, watcher, recorder, proxy, simulator UDID, driver)
and of what was already running. A shared dev server, a human's browser or a
Team-owned leased surface is not yours to stop; preserve anything whose owner is
uncertain. On **every** terminal path close what you own, wait for exit, and verify
it (a simulator back in its recorded state) before printing the status block: `qa`/`browse` finalize themselves and report
`CLEANUP:`; a subagent that returned without that line leaves its session and
target to you. Never `pkill`/`killall`, `agent-browser close --all` or a
simulator-wide shutdown, and leave nothing running for review. Retry a close once;
if it survives, persist the resource, PID and attempt and return `BLOCKED`, which
no passing verdict overrides.

## Rules
- Git is exactly: `git init` plus its empty first commit on an unborn repo,
  the `new` workflow's one skeleton commit, and reading history. Never otherwise
  commit, and never push, stash, reset, rebase, branch or open a PR; step skills neither.
- Never force-push, drop data or send external messages.
- Every stop a person reads follows [owner language](../../shared/owner-language.md):
  what happened, where to look, the exact command to paste.
- Hand off clean and short: no debug leftovers, checkout, files changed, QA
  evidence, next action. After edits that follow the last checkpoint run
  `BABYSIT_TICKET="$TICKET" bbs autopilot checkpoint --refresh`.
## Output
```text
STATUS: DONE | DONE_WITH_CONCERNS | NEEDS_CONTEXT | BLOCKED
VERDICT: PLANNED | BUILT | FIXED | HANDOFF | PROTOTYPE_READY | MARKET_READY | MARKET_LIVE | MARKET_DECIDED | PROJECT_READY
SUMMARY: <acceptance results, final revision, review/QA evidence, release readiness>
CLEANUP: <owned processes stopped and verified; pre-existing/shared resources retained>
NEXT: commit it, or /bbs:create-pr for the verified change; where `bbs delivery show` says work
goes through pull requests, commit it on its own branch and `bbs delivery land` — under a team lead,
nothing: your task done records the work and the lead lands its phase
```
