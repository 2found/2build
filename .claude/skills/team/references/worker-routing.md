# Worker launch and route persistence

Read [model routing](model-routing.md) for how to classify an assignment;
this file owns launching it, following it up and resuming it.

## Launch

Select the agent from `--plan-worker` (basic design), `--implement-worker`
(ticket sessions) or `--qa-worker` (phase QA / integration); omitted means the
lead's own harness. Never replace it because of usage. Then every worker is two
commands:

```bash
TASK="$(bbs team task create "$FOREMAN_ID" --ticket "$TICKET" --kind <kind> \
  --spec-file <spec> | sed -n 's/^TASK=//p')"
bbs team task launch "$TASK" --agent <agent> --worktree <assignment-worktree> \
  --profile <profile> --complexity <simple|normal|hard> \
  --phase-class <normal|critical|design> [--hard-reason <reason>] [--skill autopilot]
```

`launch` does the whole start: it picks model and effort from the policy of the
assignment's repository, validates and records the route on the ticket, reserves
machine capacity ([profiles](topology.md#resource-admission)), opens the Task's
next Dispatch, starts the agent and checks the terminal Orca shows. Pass
`--model`/`--effort` only for an explicit ticket override.

| It prints | Then |
|---|---|
| `VERIFICATION=matched` (`transport-matched` into `--terminal`) | the worker runs |
| `ADMISSION=queued` | nothing to retry: hand the Task to `bbs team batch` with the rest and end the turn; the watcher launches it when there is room |
| non-zero, `mismatch` | the Dispatch is open on that terminal: `task abandon` it, close the terminal, launch again |
| non-zero, no terminal | the attempt settled itself and gave its capacity back: fix the named cause, launch again |

Launch a whole batch and its `bbs team batch` as one `set -e` script and read
its output once: each separate tool call re-reads the lead's whole context.

The spec carries only the assignment; bbs adds the transport and lifecycle of
[worker-lifecycle.md](worker-lifecycle.md). `--kind` is required: `ticket` for
a ticket session and `repair|redirect` for its follow-ups (their `task done` is
refused until the ticket's readiness passes);
`phase` for a one-ticket phase that verifies itself ([phases](phases.md#phase-session-a-one-ticket-phase-verifies-itself));
any other name — `design`, `phase-qa`, `handover-fix`, `product-review`,
`release` — is ungated.

Orca does not report the effective model or effort, so the spec tells the
worker to confirm its session's settings before ticket work and report a
conflict, never switch the live model. An OMP worker starts in its own terminal:
[worker-routing-omp.md](worker-routing-omp.md); every other agent never loads it.

## Follow-ups and resume

A ticket has one route. The first `ticket` or `phase` launch pins it on the
ticket (`worker_agent`, `worker_model`, `worker_effort`), and a
`redirect` launched with only `--worktree` and `--profile` follows it. A
`repair` of wrong work goes [one tier up](model-routing.md#assignment-routing): pass
`--agent`, `--complexity normal` and `--phase-class normal`; one that only
finishes a scope that was too big passes neither and follows the ticket. Point the
follow-up's spec at the ticket's handoffs.

Relaunching a Task whose worker exited, was lost or abandoned needs no new
Task: `launch` it again on the same model, and its spec gains a Resume section.

A follow-up goes into a session that is still live (only with
`foreman_keep_settled_workers`, since a settled worker is shut down:
[ticket session ownership](tickets.md#ticket-session-ownership)) with
`--terminal <handle>`, when that is the exact handle recorded for this ticket
and `orca terminal show` still names its agent; add `--created-terminal` when
an earlier Dispatch of this lead created it.

If Orca reports rate limiting, never switch accounts or downgrade tiers.
`bbs team model`, `route` and `resource reserve` remain for inspecting one step
on its own.
