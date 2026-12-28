# Running the gates: `review-pr`, then `qa`

Links resolve against the autopilot skill directory. SKILL.md § Current-session
gates holds the rules that decide a gate; this file is how to run one. Evidence
commands and file shapes: [verification.md](references/verification.md).

## Scope, for both

- Scope each gate from the ticket, not from memory: the resolved skill path;
  ticket id and absolute ticket/repo paths; requirement, plan and handoff paths;
  acceptance criteria, check commands, QA URL/surface; permitted edits, and no
  git or close-out authority. Read those artifacts, so the gate judges the
  revision on disk rather than what you intended to write.
- The review target is the complete ticket diff: the working tree against the
  ticket's starting revision (recorded at init), untracked files included. Pass
  the plan as `review-pr --fix --plan <plan.md path>`, so its Plan conformance
  angle checks the diff against the accepted Approach and contracts.
- A gate owns the checkout while it runs: edit none of its files until its
  report is in.

## Review

`review-pr` starts its own finder and verifier subagents, so making it a child
creates nested delegation that some harnesses reject. Its fan-out is allowed and
required; honor its resolved effort. If this session cannot provide the fan-out,
record `BLOCKED` rather than delegating the whole skill or silently lowering the
effort.

Write the QA case matrix while the review's finders work (that is not running
the gate), then add a case per unresolved finding and fix.

## QA

Load the real `qa` skill here and own its judgment: context, code-level checks
and case matrix (`qa` steps 1 and 3–4, with the check commands listed in the
matrix rather than run), triage and fixes (step 6), grades and the persisted
verdict. The rest (`qa` steps 2, 3's runs, 5, 7–8) needs no judgment and goes to
**one executor subagent**, or two to three at once for a long matrix
([shards](../../qa/references/executor.md#shards)), in `qa`'s
[Executor mode](../../qa/references/executor.md):

- Model: Claude Code `model: "sonnet"`, `effort: "medium"` (it follows a written
  matrix); elsewhere the advertised model one tier below the session's, or
  inherited when the subagent tool has no selector.
- Its assignment carries that file's path, the ticket id and absolute repo/ticket
  paths, the matrix path, target URL/env, run number, cases to run, and the
  browser session name you chose and entered in the cleanup ledger.
- It edits no code, runs no git and writes no gate or verdict. It returns only the
  Executor-mode block; read its report file only for the failures you triage.
- After a fix, send the failed and affected cases plus the final primary-journey
  pass back to the same executor when the harness can continue it (Claude Code:
  `SendMessage`); otherwise run a new one. Record its model, runs and report paths
  in the checkpoint.
- Run the whole QA in this session, and record why, when the harness has no
  subagent tool, the executor cannot reach the target, or the matrix has no
  browser step and is only a few commands.

Require real runtime QA with a relevant error, empty, validation or responsive
case. When the session lacks what a check needs (no browser, no runnable target),
the skill's named fallback applies and the limitation is recorded.

## Accepting a gate

Record the session model, reviewed revision, report, fixes and evidence paths in
the checkpoint, and inspect each report and unresolved finding. On a cold resume recover any
recorded attempt and its artifacts; never start a duplicate while one is in
flight.

A sub-skill that reports `DONE_WITH_CONCERNS` for blocked required coverage keeps
its report, and the gate is recorded with the unmet check under `limitations`
(the producer records it `BLOCKED`).

## Readiness

Reconcile the acceptance/evidence mapping, refresh the checkpoint and read both
verdict bodies, then run
`BABYSIT_TICKET="$TICKET" bbs ticket readiness --action review --json`. Inspect
`ok` and `data.ready`, not just exit 0; any false or error result is unfinished.
Markdown verdicts never satisfy readiness: it reads only the evidence
`bbs autopilot verification record` accepted, and it does not grade a report, so
also verify coverage and unresolved findings from the reports themselves.

Leave one release handoff: acceptance results, final revision, review and QA
evidence, nonblocking residuals and the exact remaining release action, so the
human never has to repeat review or QA to learn whether it is ready.
