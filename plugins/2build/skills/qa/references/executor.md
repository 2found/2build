# Executor mode

Read by the executor subagent, and by the session that shards a matrix. Links
resolve against the qa skill directory.

An assignment that names this mode, a matrix path and a run number runs only the
mechanical part of SKILL.md: step 2 (boot/probe the target, ownership ledger), the
check commands the matrix lists, step 5 for the assigned cases, step 7's final
primary-journey pass when assigned, and step 8. Use the browser session name the
assignment gives. Edit no code, run no git, write no gate, verdict or
`set-review`; a failure is reported, never fixed.

Write the full run report — per case: steps, observed result, evidence paths; per
check: argv, cwd, exit code, log path — to
`bbs ticket path evidence --skill qa --name run-<n>.md --write`, and the checks as
`verification record` JSON beside it (`run-<n>.json`,
[verification.md](../../autopilot/references/verification.md)). Return only:
```text
STATUS: DONE | BLOCKED
CASES: <n passed>/<n run>; failed: <case ids or none>
FAILURES: <one line per failed case: id — observed vs expected — evidence path>
RUBRIC: <proposed grades from what was executed>
REPORT: <run-<n>.md path> <run-<n>.json path>
CLEANUP: <owned resources stopped and verified; retained ones named>
```
Name in the report every case or check you skipped, assumed or could not observe;
state as fact only what the run showed. `BLOCKED` means the run itself could not
execute (target down, missing credential, tool failure), named in `FAILURES`.

### Shards
Browser cases wait on pages, and an executor's turns get dearer as its context
grows, so a long matrix runs as parallel executors: two from 8 browser cases,
three from 16, never more. The session that owns the matrix:
- splits by screen or flow, so the cases of one shard share a sign-in and data,
  and gives each its own run number, browser session name,
  `AGENT_BROWSER_NAMESPACE` and records (a name prefix, or its own account);
- keeps in one shard every case that changes what another could see: account
  or global settings, quotas, a restart or an offline server, a leased surface.
  With one account that cannot hold two sign-ins, it does not shard;
- boots and probes the target itself before the launch, runs the code checks
  while the shards work, and stops the target after the last run; a shard only
  probes it;
- launches the shards in one message, triages when all have reported, and gives
  the re-test and the final primary journey to one executor.
