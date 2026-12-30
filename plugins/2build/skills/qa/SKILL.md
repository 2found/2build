---
name: qa
description: Systematically test a web application, fix issues caused by the current change, and re-verify. Use for full QA loops, critical user flows, release checks, or test-and-fix requests.
---

> **Prerequisite — the `bbs` CLI.** Every command below shells out to `bbs`.
> Install it first: `brew install 2found/2build/bbs` (macOS/Linux), the release
> tarball on Linux, or WSL/Git-Bash on Windows (no Windows binary is published);
> `go run ./cmd/bbs setup` from a checkout works on any OS. Without `bbs` the
> skill reports `BBS_DEGRADED` and stops.

# qa
Exercise the application like a user and leave reproducible evidence.

After a compaction re-read this file, the case matrix and the run reports. Shared
refs (`../../shared/*.md`) are filesystem paths beside this skill's directory, so read them by path, not as `skill://`.

| When | Read |
|---|---|
| Before you dispatch an executor; or the assignment names Executor mode | [executor.md](references/executor.md) |
| The change touches a screen | [ui-conformance.md](references/ui-conformance.md) |
| The Task assigns a phase's integration worktree | [team-integration.md](references/team-integration.md) |
| Before grading | [rubric.md](references/rubric.md) |

## Verdict rules
- `PASS`/`FIXED` require **every applicable** rubric dimension at B or better and
  freshness at A, every required criterion covered and passing, and an executed
  end-to-end run as the *most recent* evidence (tool, journey steps, observed
  result) with the app proven running locally, or the local-run blocker named.
  Happy-path-only is not a PASS.
- Any applicable dimension at C or D, missing required coverage, an unchecked
  prototype state, a required unknown still open or failed acceptance forces
  `VERDICT: FAIL`.
- `VERDICT: FAIL` always pairs with `STATUS: BLOCKED` — never `DONE*`: the PR gate
  reads any `DONE*` as ready.
  `DONE_WITH_CONCERNS` is only for nonblocking residuals once all required
  acceptance and coverage pass.
- Every terminal status needs completed cleanup evidence. An owned process still
  alive forces `STATUS: BLOCKED`, even when the product passed.
- `NEEDS_CONTEXT` only when neither docs nor conversation name a single intended
  behavior to verify.
- "Pre-existing" is a claim to prove: watch it fail at the base commit (a scratch
  `git worktree add` keeps this tree untouched). How old the code looks is not
  evidence.
- A fix is reported only after the original reproducer passes.
- Keep test data reversible; no destructive production actions.
- The gate is the caller's `bbs autopilot verification begin --gate qa` / `record`
  pair around this run ([verification.md](../autopilot/references/verification.md));
  a FAIL is recorded too, its blocker under `limitations`.

## Flow
1. **Load what to test**, disk first, conversation as fallback.
   Missing docs are not a gate. With a ticket (`bbs ticket resolve`), read whichever exist:
   - `bbs ticket path requirement --read`: acceptance criteria
   - `bbs ticket path plan --read`: intended behavior, scope, contracts and
     invariants, `**Unknowns:**`, `**Design:**`, `**Verify:**`
   - for changed UI, the Task spec's `## Prototype` section, else the plan's design
     links or `bbs ticket path design --read`; open the prototype itself
   - `bbs ticket path handoff --skill implement --latest --read`: each
     `## Deviations` entry is the likeliest home of a wrong guess; check its
     findings and prototype evidence for relevance and freshness
   - `bbs ticket path review --skill review-pr --read`: unresolved `FINDINGS` go
     into the matrix; `RISK_AREAS`/`FIXED` seed security and regression cases

   Change surface: `git diff $(git merge-base origin/"$(bbs autopilot base-branch)" HEAD)`.
   Target and login come from `.babysit/qa.yaml`:
   ```bash
   eval "$(bbs secrets load)"                         # exports .babysit/.env values
   ENV=$(bbs secrets qa default-env); ENV=${ENV:-local}
   eval "$(bbs secrets qa probe --env "$ENV" 2>/dev/null)"  # QA_ENV_URL, QA_ENV_{USERNAME,PASSWORD}_ENV, …
   QA_USER=$(printenv "${QA_ENV_USERNAME_ENV:-QA_USER}" 2>/dev/null || true)
   QA_PASS=$(printenv "${QA_ENV_PASSWORD_ENV:-QA_PASS}" 2>/dev/null || true)
   ```
   A needed credential that resolves empty is the local-run blocker; never test
   signed-out instead. No `qa.yaml` → derive the target from conversation or the
   repo and note how credentials were obtained.
2. **Boot or probe the local target**; a hosted URL only when a local run is
   impossible and the reason is recorded; a target that cannot be started here is the
   recorded blocker. QA the current checkout as-is, and confirm
   the surface serves the change (probe a marker from the diff); if not, name the
   stale surface. Run `QA_ENV_PREPARE` first when it is set. Fixes edit the checkout
   under test; committing them stays the invoking workflow's job. First record what
   already runs, then keep a ledger of every process this attempt starts (server
   handle/PID, browser session/namespace, simulator UDID, driver): ownership, not
   process name, decides what cleanup may stop. In a ticket worktree use the ports,
   databases and secrets `qa.yaml` names. A resource only one ticket can hold needs
   `bbs ticket surface acquire` first, then `QA_ENV_REVERT` and `surface release` on every outcome
   ([worktrees](../../shared/worktrees.md)).
3. **Code-level checks** gate; they never prove a journey. Read
   [test](../test/SKILL.md) for affected-test selection and failure investigation.
   Run the tests of what changed and the repository's required checks once, in one
   [`bbs check`](../../shared/preamble.md#long-commands) call. Never the full suite: it is
   the release's ([scope](../../shared/preamble.md#test-scope)). The call's
   `RESULTS` file is the gate record's `checks`. A recorded result is reused only for
   the same code state (uncommitted changes included), environment and scope, and
   when no gate requires a fresh run. After a fix rerun the affected lanes. Never
   weaken or skip a failing test to get green.
4. **Write the case matrix** before touching the app (§ The matrix).
5. **Execute end-to-end with a real client.** Steps 2, 5, 7 and 8 run in one
   Executor mode subagent (Claude Code: `model: "sonnet"`, `effort: "medium"`)
   with a fresh context, in every mode; a caller's own executor assignment satisfies
   this. This session keeps the matrix, the returned block and the failures it
   triages. Run inline, and record why, when no subagent tool exists, the executor
   cannot reach the target, or the matrix has no browser step and is only a few
   commands. Web UI: read `../browse/SKILL.md` § Engine before the first browser
   command; its session-name export and setup are mandatory. Non-UI: a real call
   sequence (curl, CLI, the repo's e2e suite). Never "test" a flow by reading code or
   by unit tests alone. **Prototype conformance**: every prototype state the change
   owns, per [ui-conformance.md](references/ui-conformance.md). Add off-script time
   around the changed surface; what it finds becomes a derived case.
6. **Fix regressions this change owns.** `test`'s `create` workflow decides whether
   the fix needs a regression test. Fix the class, not the instance: name what makes
   the fault possible, and check and fix every other route, screen or state in the
   change with the same shape in the same round. Rerun the reproducer, the affected
   flow and the checks.
7. **Finish with one full pass of the primary journey** on the final code state; a
   code change before the verdict is recorded means running it again, and once
   recorded nothing stales it. Screenshot this pass and each failure or fixed
   reproducer to `bbs ticket path evidence --skill qa --name <f>.png --write` and
   list the paths in `EVIDENCE:`. Report each material finding/unknown as confirmed,
   corrected or open, with its evidence and acceptance impact; surface what changes
   the human's understanding.
8. **Clean up before persisting the verdict or returning any status**, errors
   included. `browse` closes and verifies its own session and simulator; stop every
   server, driver, recorder, proxy or watcher this attempt started and wait for
   exit; revert and release a surface it took. Leave pre-existing targets and shared
   surfaces, and name them. Compare with the ledger. Never `pkill`/`killall`,
   `agent-browser close --all` or a simulator-wide shutdown. Retry a stop once, then
   record the process and command and return `BLOCKED`. Leave nothing running for
   human review: screenshots are the handoff.

## The matrix
One case = *as a user, do `<steps>` → observe `<result>`* plus evidence, anchored to
its source ("criterion 2", "review-pr finding 1", "derived: shares session state").
Usually 5–10 cases; that is a size, not a cap. The **primary journey** delivers the
feature's core value, carries the verdict and runs last. Cover happy path,
validation, empty/error, failure/retry and responsive behavior, from the acceptance
criteria and not just the diff. Three axes are mandatory wherever the change reaches
them:
- **Ship surface** — each case names the surface that ships (packaged app shell,
  live provider/sandbox payload, prod-shaped schema, real agent path) and runs there.
  A fixture, stub, browser-mode build, dev-only DB or implementer-written payload in
  its place is a named gap; work deferred to hypercare goes into `SUMMARY` as a
  release-checklist item.
- **Actor** — changed UI runs signed-out and as a lower-privilege user; shared
  session/credential state adds a wrong-credential or expired-session case. A new or
  changed action, status or API also runs once as an agent would: its non-UI path
  with a scoped credential, the write repeated with the same key, its preview, one
  invalid input ([agent-operable](../../shared/agent-operable.md)); a row the plan
  named a gap is reported, not failed.
- **Hard-to-reach states** — every dialog, confirm or dirty-state guard gets cancel
  and Escape; background/hidden-window, offline and timing states are probed. A state
  the fixture cannot reach is forced by injection or named as a gap; unit tests alone
  do not cover a case.

Derive the reach yourself: callers and flows sharing state or routes with each
changed file get an adjacent-regression case (`BLAST_RADIUS` is the producer's own
claim). When the diff touches auth, money or data paths, `security`, `a11y` and
`compat` carry a real grade, off-script exploration is mandatory, and the harness's
`security-review` runs too when it has one.

Self-review: every criterion, `BLAST_RADIUS` entry, unresolved finding, deviation,
owned prototype state and material plan finding/unknown has a case, evidence that
still matches this code state (an implementation claim alone is not proof), or a
named gap; each touched flow has at least one
non-happy-path case; behavior the requirement never mentions gets a *derived
criterion* case with the gap named in `SUMMARY`; items outside this change's
acceptance get a reason. Save it:
`bbs ticket path evidence --skill qa --name test-matrix.md --write`.

Batch each case group into one script that prints one pass/fail line per case, and on
a failure its last 30 lines. Reference the matrix, scripts and evidence by path.

## Output
```text
STATUS: DONE | DONE_WITH_CONCERNS | NEEDS_CONTEXT | BLOCKED
VERDICT: PASS | FIXED(<N>) | FAIL
SUMMARY: <local target/blocker + flow matrix with a non-happy-path result + material findings/unknown outcomes + prototype conformance when applicable>
SOURCES: <context read in step 1: requirement, plan, design/prototype, implement-handoff, review-pr — or conversation-only>
RUBRIC: flow=<> boundary=<> regression=<> data=<> compat=<> security=<> a11y=<> perf=<> freshness=<>  (grade or N/A: reason each)
EVIDENCE: <last e2e run: tool + journey + result; screenshot + errors/report paths under evidence/qa/>
CLEANUP: <owned resources stopped and verified; pre-existing/shared resources retained>
```
With a ticket, persist the **full block**, repair and phase QA included, and also when
QA was impossible (`FAIL`, `BLOCKED`, the missing coverage and blocker named):
`bbs ticket set-review --skill qa --body-file <path>`. A report without `STATUS` and
`VERDICT` is unreadable to the gate. Tie every failure to the criterion it violates,
with reproduction steps.
