## Decompose and prepare topology

Before any phase opens, pass **Project design checkpoint** in the project
contract. Basic design drafts phases, seeds and interfaces; it does not
authorize worktrees or production dispatch. Reuse current approved artifacts
on resume. Tickets are created per phase, when [the phase opens](phases.md#1-open-the-phase),
under that phase's ticket.

1. Use the approved manifest from the basic-design worker. Each **ticket** is
   an **independent, testable unit** of one phase, with its own worktree,
   verdicts and revert, run end to end by **one worker session** in about an
   hour. Any size on the
   [size rubric](../references/ticket-size-rubric.md) up to `L` is a valid
   ticket; draw boundaries by [context, not size](#split-by-context). Never
   split one module across siblings merely to widen the DAG, and never
   split inside a worker. A worker that finds its ticket beyond one coherent plan, or a
   sub-ticket needing its own worktree, returns the proposed split to the lead
   for approval against accepted scope, bidirectional linkage and DAG
   admission; workers never own topology.
   Preserve shared interfaces, edit ownership, and acceptance-to-seed/evidence mapping. Missing accepted coverage
   needs a child or repair; changed scope or non-delegable decisions escalate.
   Persist the ticket's workflow with
   `BABYSIT_TICKET="$TICKET" bbs ticket set-pointer workflow <workflow>`:
   `builder` unless the project defines its own. A follow-up a worker's handoff
   names becomes a ticket only on its evidence; never pre-admit speculative
   work.
2. For each seed of the opening phase, run `bbs ticket ensure --mode=worktree
   --from-input-file "$SEED_PATH" --reason foreman-decompose` from the
   canonical repo, so the ticket starts from the local base the previous phase
   landed on. `ensure` owns the ticket id, scratch branch naming, and
   initial checkout — without `--ticket` it only cuts on its slow path, so never pre-create the
   ticket id: a resolved `BABYSIT_TICKET` forces the fast-path no-op and no
   worktree is made. A backlog ticket that already exists takes
   `ensure --ticket <id> --mode=worktree` instead, and keeps its id and
   requirement. Parse and persist its `TICKET`/`BRANCH`/`WORKTREE`
   output; never `eval` it. Existing child → read `manifest.yaml` and reuse
   its exact branch/worktree instead of calling `ensure` again.
3. Initialize each child as a sub-ticket of its **phase ticket** from inside
   its own worktree: `bbs ticket init --parent <phase-ticket> --origin-type sub_ticket --seed <seed
   path> --plan <parent plan> --design-doc "<parent design.md>#<seed key>"
   --position <n> --worktree <path>`, then `bbs ticket set-pointer design
   <parent design.md>` so `plan-draft` and `implement` take the accepted
   design and prototype as their baseline instead of designing anew. Running it
   from the worktree records the ticket branch in `pointers.branch`; from
   the primary it would record `main`. `init --parent` also lists the child on
   the parent; `BABYSIT_TICKET="$PHASE_TICKET" bbs ticket add-child "$CHILD"`
   after it is an idempotent check that the link holds. A later
   phase already starts from an earlier one's code, so it needs no edge; an
   edge inside a phase only delays the dependent (phases.md).
   Never edit `index.json` directly. Write `requirement.md` and assign parent and
   children to this team.
   Bind the accepted seed with `bbs team bind "$PARENT" --seed <key>
   --child "$TICKET"` and include their parent acceptance IDs in the Task.
   Once every ticket is linked, emit the DAG with the dispatch plan — see [runtime](runtime.md), **Intake and DAG**.
4. Validate every recorded worktree path and the base before dispatch. A
   missing worktree of a finished ticket (its `task done` recorded a
   snapshot) needs nothing: `integrate` builds from the snapshot ref, and
   `bbs ticket ensure` recreates the worktree only when a fix needs it. One
   that never finished is re-dispatched. A worktree with unexpected changes
   is a recovery case, not permission to replace it.
5. Launch every ready ticket of the phase in one batch; one with a
   `blocked_by` edge waits for its prerequisite's `task done`.

## Split by context

A ticket boundary is a prompt-cache boundary. A worker session's cost is
dominated by re-reading its context every turn, which the cache serves at a
tenth of the input price or less; a new session pays again to load the requirement,
plan and code. In measured runs
(2026-10, 135 worker sessions) each extra session cost about 2M
input-equivalent tokens against about 6M for a median whole ticket, and 34 of
66 tickets needed one — nearly all to refresh or repair against a sibling that
edited the same files or reshaped an interface it consumed. So a boundary goes
where contexts separate:

- **Same context → one ticket.** One module, package or subsystem; the same
  files; a producer and its consumer while their interface is still being
  shaped; a migration and the code that reads it; a screen and the endpoint
  built only for it. Keep them in one ticket even when that makes it `L`: the
  plan, code and fixtures stay warm for every later step. Work too large for
  about an hour is cut along the journey into phases, each landed before the
  next starts: compaction does not carry a day-long session cheaply (measured
  2026-12: ten sessions of 12–34 hours, 11–47 compactions each, about 245k
  tokens re-read per turn, and all seven that closed left work over; three `L` tickets cut this way took
  66–83 minutes and 2–3 compactions).
- **Disjoint contexts → separate tickets, only when all three hold:** the
  modules share at most an interface frozen in the basic design (a contract,
  schema or API shape) before either starts; each side is at least `M`; and
  running them in parallel saves wall time the plan names. Each is separately
  testable and revertible and never reads the other's code. An `XS`/`S` side
  joins its neighbour's ticket: a cold start costs more than it saves.
- **Order alone is not a seam.** Work that needs another part's code is one
  ticket working in order, or the next phase built on the landed base —
  never two tickets of one phase.
- **Parallelism buys a cold start only on disjoint code.** Two workers in one
  module conflict, refresh and repeat each other's exploration; that costs
  more than the wall time saved.
- **Size is not a seam.** Scope one coherent plan cannot hold is the
  exception, and it splits along module lines, never into steps of one change.

Across phases, a later ticket on a module an earlier ticket built names that
ticket's handoff, `plan.md` and last report in its spec, so its worker loads
the module's decisions from a summary instead of re-deriving them from code.
When the manifest gives two tickets of one phase the same files, merge them
before the phase opens instead of sequencing them. The lead checks every split
in the manifest against these rules with the brief bar
([project contract](project-contract.md#project-design-checkpoint)) and
returns an unjustified one to the design worker to merge.
It checks every `none` phase boundary the same way: a `none` phase that names neither reason in [the phase plan](phases.md#the-phase-plan) is merged into the next phase.

**Every shared seam has one owner per phase.** The files parallel tickets each
want one line in — a composition root, route or listener registration, a
module `index`, a catalog, generated types — are the usual compose conflict
(measured: five repair sessions in one three-ticket phase, all on such files).
The manifest's owned-files column lists every file a ticket edits, wiring
lines included; a seam file goes to exactly one ticket of the phase, or to an
earlier phase's producer that leaves the hook the others fill. If two rows of
one phase still need the same file, merge them or move the seam earlier.
A conflict that slips through is not a repair: `task done` warns
(`COMPOSE_WARNING=`) and `integrate` lays it out in the phase worktree for
resolution in place ([git flow](../references/git-flow.md) step 6).

## Resource admission

`FOREMAN_MAX_WORKERS` (`bbs team resource status`, never `eval`) is the batch
size and a per-lead ceiling: `parallel_max_workers` when that is a
positive integer, otherwise min(16, max(2, CPUs - 2)). Every launch also reserves
machine-global weighted capacity, shared by all leads and derived from CPU and
RAM; `parallel_global_units` can lower that budget, never raise it.

Pick the launch's `--profile` from the Task's requirement, plan and acceptance
commands:

| Profile | Use for | Cost |
|---|---|---|
| `plan` | planning, design feedback, other read-only work; waits only on memory, not CPU load | 1 |
| `standard` | ordinary implementation, compilation and tests: a ticket worker | 1 |
| `android-simulator`, `ios-simulator` | emulator, device or simulator acceptance; one at a time | 4 |
| `local-ml` | local model loading, training or inference; one at a time | 4 |

CPU load never holds a project that has nothing running: its first `plan` or
`standard` worker starts anyway, and only the ones after it wait.
When the evidence is ambiguous between `standard` and a heavy profile, use the
heavy one. A launch without room, or whose every mapped quota pool is exhausted,
prints `ADMISSION=queued` with the reason. That is backpressure, not a failed
attempt: the Task keeps the request and `bbs team batch` takes it like a
launched one. The watcher retries it every tick, starts one a tick, and wakes
you only when it cannot start (`launch-failed:`) or has waited 30 minutes
(`queued:`). On the latter tell the human in one line what holds the machine
(`resource status`) and end the turn: the batch stays open and keeps retrying,
and handing it over again only buys the same wake 30 minutes later;
never raise a limit, stop
someone else's work or lower the profile to get in.

Capacity returns by itself: a settled Dispatch releases it, and an open one
whose agent exited is settled `failed`
("worker exited without reporting") first. A live or unverifiable worker keeps it
(`RESOURCE_HELD`); never release by age. Keep one writer per child worktree.

## Worker envelope

Every worker Task spec must establish the execution envelope before naming its
ticket work: this is a lead Dispatch (Task id named), its effective
`AGENT_ROLE=orca`, and it is already spawned. It invokes autopilot with
`--auto`, so the worker sets its own goal where its agent can and otherwise
works the loop directly; the lead never types `/goal` or any prompt into a
worker pane. It also names the resource
profile the Task launches with, and whether it is a ticket assignment
or a follow-up (`repair` or `redirect`) on an existing
ticket session, with the trigger evidence and the gates it invalidates. The worker invokes the installed skill
directly in that turn, skips the developer design-approval question, uses
`bbs team task ask` for a genuine User Challenge, and follows the
[worker lifecycle](worker-lifecycle.md) through exactly one `task done`. This
statement in the Task spec is load-bearing because `orca agent launch` does
not expose an environment option; never assume a coordinator shell export reached the worker process.
