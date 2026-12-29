# Init: every fresh invocation

Links resolve against the autopilot skill directory. A checkpoint with work in
flight is re-entry (SKILL.md § The work loop), not init. Init never executes
workflow steps.

## Harness and terminal portability

- Resolve the harness from session metadata and the tools exposed: the
  preamble's `AGENT` / `SKILL_REF`, never the terminal brand or an installed CLI.
- Claude Code, Codex and OMP use the same workflow and disk gates. No Skill
  tool → read the resolved skill's `SKILL.md` in full and follow its references,
  preamble, telemetry and output contract. No TaskCreate → the harness's
  task/plan tool, else checkpoint milestones on disk. Never invent a tool or
  claim a hook fired.
- Plain terminal, cmux and Orca are presentation, not model selectors. Use
  terminal-specific transport only when requested or required by the invoking
  workflow; its absence is not a gate.
- A run started under a `/goal` (typed by the human, or carried by a spawn
  prompt) takes that block as its completion condition and works.

## Steps

1. **Resolve the invocation**: inline requirement, ticket id, named workflow,
   or resume.
2. **Folder, ticket, requirement.** A new product never starts in a folder that
   is not its own: when the current one is the home folder, Desktop, Documents,
   Downloads or holds unrelated files, make a folder named after the idea inside
   it, work there, and tell the person to open the agent in it next time. Not a
   git repo yet → `git init -b main` plus an empty initial commit
   (`git commit --allow-empty -m init`), so the ticket has a base. Then:
   ```bash
   ENSURE_OUT=$(bbs ticket ensure --no-branch --from-input "<the ask, one line>")
   TICKET=$(printf '%s\n' "$ENSURE_OUT" | sed -n 's/^TICKET=//p')
   ```
   Parse, never eval: `TICKET_HOME` is an unquoted path. An `export` here does
   not survive into the next tool call on harnesses with per-call shells, so
   every later `bbs ticket` / `bbs autopilot` call runs as
   `BABYSIT_TICKET="$TICKET" <cmd>`. `--no-branch` keeps the ticket on this
   checkout; one that is already a ticket worktree (Team put you here) is fine.
   - Seed `requirement.md` with open decisions listed, never papered over
     ([finding-unknowns](../../../shared/finding-unknowns.md)).
   - A requirement an agent drafted (a Soot draft, another agent's ticket) is
     confirmed once before step 4, `--auto` included, with its after-release
     criteria rewritten and its effort estimate as the plan's size bound; who
     confirms it is in [agent-drafted requirements](../../../shared/agent-drafted-requirements.md).
   - Before edits, record the starting HEAD, integration base and pre-existing
     working changes in the checkpoint; keep that baseline on resume, so the
     ticket's own changes stay distinguishable.
   - Stop here on `--stop-after=requirement`.
3. **Route.** First match:
   - A parent a team lead owns (`bbs ticket get assignee` names a team) → stop
     and hand it back; never dispatch or merge its children here.
   - `bbs ticket get assigned_to.role` set and not `swe` (human, marketing, ops
     work) → `NEEDS_CONTEXT` naming the role and the fix
     (`bbs ticket assign-to swe`).
   - A `kind` of `milestone` or `phase` is a container → work its `swe` children
     (`bbs ticket find --milestone|--phase <id> --role swe --ready`), not it.
   - The invocation names a workflow (`new`, `market`, `upkeep`, or a project's
     `.claude/workflows/<name>.md`) → that one.
   - The invocation carries nothing at all → the
     [next step](references/next-step.md) names one.
   - The checkout holds no project (no service code and no package manifest, at
     most notes, documents or a prototype) → [`new`](workflows/new.md), the
     inline text as its idea, or none, until its prototype is approved; from then
     the next step decides. A checkout that already holds a project never routes
     there on its own.
   - A project exists and there is no ticket, requirement, plan, manifest or
     branch work at all → `NEEDS_CONTEXT`.
   - Everything else → [`builder`](workflows/builder.md), whatever its size or
     length: several requirements, or a `manifest.md` nobody's team owns, are
     ordered milestones of one plan in this one ticket. When phased releases or
     parallel work on disjoint parts would genuinely help, add at most one
     `Alternative:` line naming `team` to the final handoff.
4. **Seed the plan** when the routed mode needs one (build or child mode, size
   above XS) or `--stop-after=plan` asks: `plan-draft` per
   [subagent steps](references/subagent-steps.md). Work that adds or reshapes a
   user-facing surface runs `design-ui` first, so design is reviewed before it
   is built. Size relaxes only this step: an XS change still gets the step-2
   ticket and the gates; there is no inline path. Requirement and plan are
   single-pass on wording. Stop here on
   `--stop-after=plan`, with the pointer lines below and a native resume
   instruction instead of a question.
5. **Enter the work loop**: directly under `--auto`, otherwise after SKILL.md
   § Design approval.

## The design question

One question through the invocation's channel, the last thing on screen.
Condense what `plan-draft` and `design-ui` printed into one pointer line per
artifact that exists, in plain words and the user's language; never assume the
human knows git or 2factory's internals.
```
<ticket> is ready to build. Review what will be built:
  plan:      <plan.md path>
  design:    <design spec path>
  prototype: <prototype path and URL>
Approve to build it now, or say what to change.
```
