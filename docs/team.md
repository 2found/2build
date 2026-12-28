# Team: hand over a whole project

Describe the product, approve the design, and come back to something finished. Team works like a product team you hire: it designs, builds, reviews and tests in phases, and you meet it twice.

```text
/bbs:team "Rebuild the request flow across web and API"
```

In Codex, type `$bbs:team`. Team needs [Orca](https://www.onorca.dev), which gives each worker its own copy of the code and its own terminal.

## The two times you meet

**1. The brief, at the start.** You say what you want. The team reads your code and writes back what it understood: what people will be able to do, how each point will be checked, what is left out, and what it assumed. Its questions come all at once. Then it designs the whole product, with a prototype you can click and a plan of phases. You approve the design. You can also let a phase go live before the end; unless you do, nothing ships until you say so.

**2. The handover, at the end.** You get one page: what you can now do, how to see it running, the proof for each point you agreed on, the decisions the team made for you and how to undo them, and what the release will put online. Try the product, then answer:

- **Approve**, and the team releases it and watches it afterwards.
- **Send feedback**, and it fixes everything inside the agreed scope, then hands over again. A new wish comes back to you as a change to the design.
- **Decline**, and nothing ships.

## What can still reach you in between

Almost nothing. The team settles its own questions from what you approved, picks the choice that can be undone, and lists it in the handover. You hear from it earlier only when:

- you put it on hold yourself (`bbs team hold`);
- a release failed twice;
- something stayed blocked after three attempts, or needs something only you have, such as a password;
- it needs your permission to commit changes you left in the project, because they are in the way;
- a phase is due to go live while the project also holds work from outside this one. If you do not answer within 30 minutes, that phase simply ships later.

Each of these pauses only the work it affects. Changes to money, sign-in or data that cannot be restored are in the design you approve, and the lead checks those plans again with extra care.

## Team or Autopilot?

[Autopilot](../README.md#try-your-first-ticket) is faster and cheaper for one change, even one that takes all day. Choose Team when you want at least one of these:

- **To step away.** Two meetings instead of following a session.
- **To release in stages.** Each phase can go live on its own.
- **A second pair of eyes.** A fresh session reviews and tests every phase.
- **Separate parts built side by side,** such as a website and its API.

It costs more: on top of the building work there is a session that leads, one that designs, and one per phase that puts the pieces together and tests them. [What it costs in tokens](foreman-cache-economics.md)

## Follow or pause a project

```bash
bbs dashboard                 # progress in the browser
bbs team next <project>       # what happens next, and who it waits for
bbs team report <project>     # where things stand
bbs team hold <id>            # stop it from approving things for you
```

More in [watching a team](operations.md#watching-a-team).

To run with nobody at the keyboard, add `--auto`: the lead also approves the design. It still cannot give the final release go, and a later design change cannot move work you were going to release yourself into an automatic release.

## How it works inside

The rest of this page is for people who run Team often or want to tune it.

The lead is a coding agent and `bbs team` is its toolkit. The commands keep the state and the rules that must hold: one commit per phase (plus fix commits), a person's go for the handover release, phase order and contract ownership. Two rules decide the token bill: the lead wakes once per settled batch, and each ticket runs start to finish in one worker session. Team was called Foreman; `bbs foreman` and `/bbs:foreman` still work.

A project has three layers: the **project** (the spec and its basic design), **phases** (release increments) and **tickets** (one worker session each).

**Design.** One design session decides architecture, interface contracts and UI for every ticket, and iterates the whole-product prototype until it holds; it also names the structurally different shapes it weighed for the one-way decisions and why each lost, so you review a choice, not just a result. Each ticket gets a brief — what to build, files it owns, the prototype screens it implements, acceptance IDs, what it must not change — so tickets build instead of redesigning. Phase 1 is a walking skeleton of the first journey; every phase is safe to release on its own (dark launch, expand/contract migrations). A phase is two to four parallel tickets of about an hour each where the code separates, one ticket where it does not. For a product that already runs, the team audits it first and keeps screenshots of the old screens for QA to compare with. The last phase is `ask` — its release go is the handover; earlier phases are `none` (shipped with the handover) unless you mark them `auto`.

**Each phase.** The lead opens a phase once the previous one has landed and launches its tickets as one batch. **One ticket is one worker session:** a single autopilot Dispatch plans (`M`/`L` only — `XS`/`S` build straight from the brief), implements and runs focused checks on one model, then reports; review and QA happen once, on the phase commit. Plans are self-approved by the worker; the lead sees one only when the worker escalates it. Workers never commit: each passing ticket's `task done` snapshots its work on a hidden ref. `bbs team integrate` composes the phase into **one commit** in its own worktree and `bbs team land` fast-forwards local base to it at once, so parallel work builds on it immediately; then one integration session reviews the phase diff, runs **cumulative QA** — every acceptance criterion of this phase and all earlier ones, re-testing this phase's and whatever its diff touches and carrying the rest — plus a product review when the contract asks, and fixes every failure itself; `integrate` + `land` turn the fix into one more commit, and that passing QA is the phase done. A session does not run on and on: after two hours a ticket (four for an integration session) is told to report what works and list the rest, and the integration session clears those lists in one round. A lost session is started again on the same model; only work that came out wrong goes to the stronger one. Local base is never pushed before the release, and a release needs phase QA passed. An `auto` phase releases right after with `release`; a rolled-back release stops the line until it is fixed forward. `bbs team readiness --phase <id>` enforces the order and `bbs team next <parent>` reads it back as suggested steps; it also turns your handover feedback into the fix round.

**Contracts.** Your confirmed spec and approved design are the SPEC between you and the team; the approval pins their exact revision. Where tickets — or two teams on one product — build against each other at the same time, the design names the seam as an **interface contract**: repo files listed in `.babysit/contracts.yaml`, versioned by content. See [contracts](../.claude/skills/references/contracts.md).

**Waking.** Each batch is handed to `bbs team batch`, and the lead ends its turn. A detached watcher — kept alive by launchd or systemd while a batch is open — supervises the workers and wakes the lead once when the batch settles, early only for a worker question, an exited worker or one still stalled after its nudges. Token measurements and how to re-check them are in [team token cost](foreman-cache-economics.md).

The handover page is built from the decision trail (`bbs team log`) and opens with a **Check first** list: any decision whose evidence does not resolve or is not verified.

## Choose agents and models

Orca supplies worktrees and worker terminals; the Task/Dispatch lifecycle (launch, questions, reports) is bbs's own (`bbs team task`), so no Orca orchestration, mailbox or heartbeat is involved. It selects a worker's agent from `--plan-worker` (basic design), `--implement-worker` (ticket sessions), and `--qa-worker` (phase QA); omitted means the lead session's own harness. Legacy 2factory YAML agent/provider/model/effort preferences are retired and ignored.

2factory selects the worker's model and effort from task complexity (`simple`, `normal`, or `hard`) and phase class: `design` for basic design (architecture, prototype, phase plan), `critical` for ticket workers and diagnosis, `normal` for integration, QA, release and cleanup. The policy maps these combinations to `lite`, `flash`, `pro`, or `max` tiers, each with model bindings for the selected agent; for Claude these are `haiku`, `sonnet`, and `opus` for both `pro` (`high` effort) and `max` (`xhigh`); for Codex `gpt-6-luna`, `gpt-6.1-sol`, `gpt-6.1-sol`, `gpt-6-astra`; for OMP the `@smol`, `@slow` and `@plan` roles, with the `normal` role
expressed by omp's own configured default (omp has no `@normal` alias).
`simple` and `normal` ticket workers and mechanical re-checks run on `flash`; basic design, phase integration and the repair of a ticket that came out wrong run on `pro`, and `max` is reserved for `hard` tickets and `hard` designs, and a `hard` route must name the invariant its own diff changes (`--hard-reason money|auth|security|live-data|concurrency`). Pin the harness with `--plan-worker`, `--implement-worker`, and `--qa-worker` at spawn or adopt; usage does not switch the agent. Explicit phase overrides and valid persisted resume routes take precedence.

Inspect the effective policy or look up one selection from your project directory:

```bash
bbs team model --json
bbs team model --agent codex --complexity normal --phase-class critical --json
```

`bbs team task launch --complexity … --phase-class …` makes the same selection by itself. These lookups need no ticket or Orca connection. Add `--dir <repo-or-worktree>` to inspect another project's policy. Override individual fields under `foreman.models` in `~/.babysit/settings.json` or `<repo>/.babysit/settings.json`; repository settings take precedence over global settings, then built-in defaults. For example, route normal phases of hard tasks to the `max` tier:

```json
{
  "foreman": {
    "models": {
      "routing": {
        "hard": { "normal": "max" }
      }
    }
  }
}
```

See [model routing](../.claude/skills/team/references/model-routing.md#model-tiers) for per-agent model/effort bindings and resume behavior.
