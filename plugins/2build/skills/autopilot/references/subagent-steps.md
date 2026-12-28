# Subagent steps: `design-ui`, `plan-draft`, `investigate`, `perf-audit`, `implement`

Links resolve against the autopilot skill directory. Most of these steps' tokens
are exploration this session never needs again, so each runs in a subagent and
this session [waits for its report](../../../shared/preamble.md#subagents).

## Models

- **Pinned tiers: `design-ui` on `pro`, `implement` on `flash`.** Read the
  binding from `bbs team model --dir "$REPO" --json` (settings may override it):
  `.tiers.pro.<agent>` and `.tiers.flash.<agent>`. Claude Code defaults: `pro` is
  `model: "opus"`, `effort: "high"`; `flash` is `model: "sonnet"`, `effort: "high"`.
  Elsewhere use the binding the policy returns, else the harness's matching
  advertised model at high effort, or inherit when the subagent tool has no
  selector (record which). Always pass the model and effort explicitly; never rely
  on a machine default such as `CLAUDE_CODE_SUBAGENT_MODEL`.
- `implement` on an `XS`/`S` ticket (`bbs ticket get ticket_size`) drops to
  `effort: "medium"`; `M`/`L`, a money/auth/irreversible-data path and any retry
  after a failed check keep `high`.
- An inherited subagent is called with the session's own model alias: an omitted
  `model` resolves to `CLAUDE_CODE_SUBAGENT_MODEL` on a machine that sets it.
- There is no `--planner` flag and no per-step model flag. The session model is
  a **launch** decision, the human's or the lead's. Autopilot does not select a
  model tier or reroute the session beyond the pins above and a small
  `plan-draft` on `flash` (below).

## `design-ui`, then `plan-draft`

- **`design-ui` always runs in a subagent**, dispatched from this session before
  `plan-draft`, never from inside a `plan-draft` subagent: nested delegation is
  rejected on some harnesses. A `plan-draft` run in this session that needs
  `design-ui` dispatches it the same way. If it reports S2 unchecked for want of a
  subagent tool, dispatch that cold read from here, to a fresh subagent that sees
  only the screenshots.
- **Design then plan: two subagents, never this session.** After `design-ui`
  returns, `plan-draft` runs in a **fresh** subagent that starts from the spec's
  `Code map` and the prototype on disk instead of re-surveying the code. Continue
  the `design-ui` subagent for the plan only after a light design (few
  iterations, ended under ~60k tokens of context) on a harness that can
  (Claude Code: `SendMessage`); record the choice.

## `plan-draft`, `investigate`, `perf-audit`: decide per run

- Default to a subagent on the session's model (inherited, no effort override)
  when the survey, failure or measurement spans more than a few files or signals.
  Run in session when the needed context is already warm, or briefing would cost
  more than the work. Log the choice in the checkpoint.
- A `plan-draft` subagent runs on `flash` when the work touches no
  money/auth/irreversible-data path and its size estimate is `S`, or at most `M`
  with a design `Code map`; an `L` plan or a floor path keeps the session's model.
  It plans from the spec at `pointers.design` and does not invoke `design-ui`:
  missing UI coverage comes back as a gap, and this session dispatches `design-ui`
  and re-plans.
- An `investigate` subagent runs in the repair loop with nothing else editing; it
  may apply its fix in ticket scope, and this session re-runs the reproducer
  before accepting it.
- A `perf-audit` subagent measures and writes its report; it changes no code. A
  fix it ranks is `implement` work.

When `plan-draft` returns, inspect the artifacts, confirm they belong to this
attempt, and read `bbs ticket verdict-status --skill plan-draft`. Missing or
inadequate output is not a plan: run it once more, naming the gap. Still
inadequate because the model cannot carry it → stop with `NEEDS_CONTEXT` naming
the observed capability or artifact gap and durable resume pointers; the lead or
the human chooses the replacement session; Autopilot does not select another model.
Never silently replace an accepted plan.

## `implement`

- **`implement` runs in a subagent on the `flash` tier** for every `M`/`L` plan,
  UI/UX work included, and for an `XS`/`S` plan unless this session has already
  read the files it touches; then code it here. A session that itself runs on the
  `flash` tier codes **every** size here, except the second half of a
  [milestone pair](#milestone-pairs).
- An `M`/`L` plan with two or more milestones (a manifest's rows count) is
  dispatched one milestone at a time, in plan order, or as a pair; any other plan
  is one dispatch. Each dispatch gets its milestone, the earlier milestones'
  handoffs and the plan's acceptance checks for it; the subagent codes it, runs
  those checks and writes the implement handoff (`## Deviations` included).
- **Accept a milestone.** Read its handoff and `git diff --stat`, then only the
  hunks of files its Deviations name, files the plan does not name (scope drift
  the handoff did not log is a failed milestone), and
  money/auth/irreversible-data paths. Re-run its checks in one
  [`bbs check`](../../../shared/preamble.md#long-commands) call (never the full
  suite), plus the [file size check](../../../shared/file-size.md) against the
  ticket's starting revision: an `OVER` file the plan did not accept fails the
  milestone. Record each accepted milestone in the checkpoint with its handoff
  filename. A failure goes back once with the evidence, then to the repair loop.
- **Keep one implement subagent warm:** when the harness can continue it (Claude
  Code: `SendMessage` to its agent id), send the next milestone and a failed-check
  retry to the same one. Start a fresh one only when it cannot, its last report
  shows more than ~150k tokens of context (Claude Code: `subagent_tokens`), or it
  failed the same milestone twice.
- Every review/QA fix is coded in this session: those are small edits against
  context it already holds.
- An `implement` subagent never invokes `design-ui`: a user-facing surface without
  a spec comes back as a gap, and this session dispatches `design-ui` first. A
  browser it opens uses a session name this session entered in the cleanup
  ledger, and it returns a `CLEANUP:` line.

<a id="milestone-pairs"></a>
**Milestone pairs.** Code two milestones at the same time when the plan's
**Milestones** line (or the manifest) puts neither after the other, their paths
are disjoint, both are more than a few edits, and neither changes a schema, a
migration, a lockfile or a generated file. Launch both subagents in one message,
never more than two. Each edits only its own paths and runs only its own tests:
a whole typecheck or suite would read the other's half-written code. A path it
needs outside them comes back as a gap, not an edit. When both have reported,
accept them together with the checks above over the whole tree. Doubt about any
condition means plan order.

## The assignment

Carries the resolved `SKILL.md` path; ticket id and absolute repo/ticket paths;
requirement, checkpoint, plan and design pointers; and what it may write
(`design-ui`: spec, prototype, `pointers.design`; `plan-draft`: plan, pointers,
`plan-draft` verdict, handoff; `investigate`: the fix; `perf-audit`: its report;
`implement`: its milestone's code and handoff). It carries no git, push, ticket
status, gate, close-out or autopilot authority. No subagent tool → run the step
here and record why.

Record each step's mode (subagent or session), model, effort, artifact paths and
result in the checkpoint. A cold resume continues at the first milestone the
checkpoint does not record as accepted: a handoff already on disk for it is
checked as above, not re-dispatched, and a subagent sent to a milestone with code
but no handoff is told the tree holds a partial attempt.
