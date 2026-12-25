# Kickoff: the brief touchpoint

Read once when a project starts or its design reopens. This is the first of
the human's two touchpoints: they give the requirement, confirm the spec and
approve the basic design. Spend their attention here, once, so the run needs
none of it.

## The human's two touchpoints

| Touchpoint | The human | Mechanism |
|---|---|---|
| **1. Brief** | gives the requirement, answers one batch of questions, confirms the spec | step 1; the preamble's escalation channel |
| | approves the basic design and the release plan — which phases may ship mid-run (`auto`) | `project-plan` approval (step 2); `--auto` delegates it to you |
| **2. Handover** | reviews the built product, then gives the release go or feedback | the last phase's `release` approval ([delivery](delivery.md#hand-over)); human only, under every posture |

Nothing else waits on them; the few mid-run exceptions are listed in the
skill (*No mid-run questions*), each parking only what it blocks. Money, auth and irreversible-data work is not an exception: the
human approved it when they approved the design that names it, and you review
those ticket plans at `high` effort on their behalf.

## 0. Initialize

Read [runtime](runtime.md) for the exact bootstrap and cold-resume
protocol. Confirm Orca is reachable, adopt the current lead session,
initialize or recover the parent ticket, and claim it. Use the supported `bbs ticket ensure` / `bbs ticket init` commands; there
is no top-level `bbs init`. Persist identifiers and checkpoints as work advances.

Git has one flow and no policy to resolve: the skill's first invariant
([git flow](../references/git-flow.md)). Find the release profile the `release` skill would use (`RELEASE.md`, `.babysit/release.md` or the one
linked from `AGENTS.md`/`CLAUDE.md`); without one every phase is `release:
none`. Rebuild the task list from durable state. On resume, continue the first
unmet gate — `bbs team next "$PARENT"` names it (`snapshot --json` has the
detail) — without replacing live workers or replaying completed work.

## 1. Clarify the requirement

The lead does this itself; it is the goal it keeps. Write the parent
`requirement.md`: outcome, audience, scope and non-goals, constraints
(deadline, platforms, data, compliance), assumptions, and open questions.
Have one subagent on your model read the codebase and docs enough
to answer what they can and return a digest of at most ~400 words with
`file:line` cites; spot-check one cite yourself. The raw reads would stay in
your context for the whole project. Classify each remaining
question with the Auto-Decision Framework: answer Mechanical and Taste
questions as recorded assumptions; ask the human only what would change the
architecture, the scope or the phase plan.

**When the goal is about a product that already runs** ("rebuild", "improve",
"make X manage Y"), audit it before the spec: one worker on the `design` route
opens the product as its users, with up to four read-only `flash` subagents,
one per area, each returning findings with a screenshot or `file:line`. It
keeps only findings that stand between a user and the goal, ranked by how
often and how badly they hurt ([findings to tickets](../references/findings-to-tickets.md));
the same worker, still warm, then does the basic design. An audit is one pass:
it ends in the spec's journeys and criteria, not in a second audit. It leaves
the before picture in the parent's `evidence/baseline/`: per screen that will be
rebuilt, a screenshot at each supported width, the jobs a user can finish there
today, and any speed the spec promises to improve.

Then write the **spec** back in `requirement.md`, in the human's terms: who
it is for, the journeys they will be able to complete, numbered acceptance
criteria a reviewer can check by using the product, non-goals, constraints,
and the assumptions you took. Send it with the remaining questions as **one
batch** through the preamble's channel and wait: this is the cheapest place
in the project to be wrong, and the last place you ask. Fold the answers in,
note `Confirmed: <who>, <UTC time>` at the top, and move on; a spec the human
corrects goes round once more, not mid-run. Under `--auto` ask nothing but a
User Challenge; the spec and its assumptions go to the design review instead.

A requirement **an agent drafted** (a Soot `company-loop` draft, another
agent's ticket) is the exception: a person confirms its spec once even under
`--auto`, its after-release criteria are rewritten into checkable ones, and
its effort estimate bounds the design — all three per
[agent-drafted requirements](../references/agent-drafted-requirements.md).
Dispatch no design worker before that confirmation.

The spec is also the yardstick for touchpoint 2: handover feedback inside it
is a fix the team owes, feedback beyond it is a change request.

## Starting from a backlog

The request names tickets that exist (`backlog: <id> …`, an audit report with
its `tickets.yaml`, or "the ready work"). Their requirements already carry the
problem, evidence, scope and acceptance
([findings to tickets](../references/findings-to-tickets.md)), so the brief is
short:

1. Import the file when that has not been done, then take the tickets named, or
   `bbs ticket find --role swe --ready --json`. Leave out one another team has
   claimed, one whose evidence no longer holds (re-run its measurement or open
   its cited lines), and one waiting on an owner decision; say which.
2. Group by context ([topology](topology.md#split-by-context)): tickets that own
   the same files become one ticket's scope, under the first one's id, and the
   others close as `duplicate` when it lands. What is left with disjoint paths
   is one phase, or phases by risk when some must ship first.
3. Write the parent artifacts yourself, without a design worker, when every
   ticket is decision-complete: `requirement.md` lists the criteria under the
   ids `project.json` will use, `design.md` has one `## <seed key>` brief per
   ticket (owned paths, contracts, risk), `plan.md` the phases. The prototype is
   N/A while no screen gains a new flow or state. Dispatch the design worker of step 2
   for the tickets that need one: a new screen or flow, a schema or public
   contract, a money/auth/irreversible-data path, or a choice left open.
4. One `project-plan` approval covers the list, as in step 2 below: what each
   ticket gives the user, what was left out and why, and the release mode.

Open the phase as usual, except that each ticket keeps its id:
`bbs ticket ensure --ticket <id> --mode=worktree` cuts its worktree
([topology](topology.md#decompose-and-prepare-topology)).

## 2. Basic design and phase plan

Read [project contract](project-contract.md),
[execution contract](execution.md) and
[phases](phases.md). Dispatch one basic-design worker on the
**design** route in the parent checkout, using `--plan-worker`
(default: this lead's harness), to produce the architecture
(`design.md`), one prototype of the whole product (`prototype.html`, N/A with
interfaces and examples for non-UI work), `plan.md`, `manifest.md` and
`project.json` with its `phases`, with one decision-complete ticket brief
per seed ([project contract](project-contract.md#project-design-checkpoint);
a prototype or design the human supplied is reused, only its gaps are made)
— sized, ordered and release-safe per
[the phase plan rules](phases.md#the-phase-plan), and tickets per
[topology](topology.md#decompose-and-prepare-topology). When what ships has
public surfaces beyond the product itself — a docs or marketing site, SDK/CLI
reference, examples, e2e or fixture scripts, store listings — the last phase
carries a **launch** ticket that brings them in line with what ships, so the
handover does not leave "docs not synced" to the human.

Where tickets or teams will build against each other in parallel, the
design names those seams as **interface contracts** — repo files indexed in
`.babysit/contracts.yaml`, delivered first ([contracts](../references/contracts.md)).
`design.md` also states, per [agent-operable](../references/agent-operable.md)
row the product touches, how it is met or that it is a named gap, so no
ticket re-decides it.
The confirmed spec and the approved basic design together are the SPEC
between the human and the team.

Present it for **human review before any phase ticket or production
dispatch**, as one reviewable package: the prototype first, then the phase
plan in product terms (what the human can use after each phase, which phases
ship to production on their own and which wait for the handover), then the
alternatives weighed for the one-way decisions, then the architecture and
briefs for whoever wants them. Ask them to mark any phase
they want released mid-run as `auto`; the default is one release, at the
handover ([phases](phases.md#the-phase-plan)).

A design larger than an agent-drafted requirement's appetite goes to the
requester even under `--auto`
([rule 3](../references/agent-drafted-requirements.md#3-the-requesters-effort-estimate-is-the-appetite)).

Only explicit `--auto` delegates this review; persist that choice across
resumes. Under `--auto`, the lead reviews the same artifacts itself and
records the approval with evidence. A material scope/design change returns
here; ticket plans are reviewed against the accepted design.

The basic design is where design effort pays off: one worker, warm, decides
architecture, contracts and UI for every ticket, and the human reviews it
once. Spend depth there (its `design-ui` iterates the whole prototype until it
holds), so the tickets only build.

