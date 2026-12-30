# Skill Preamble
Run the bootstrap first and telemetry last. Decisions follow the
[Auto-Decision Framework](auto-decision-framework.md); deliverables follow
[Handoff Contracts](handoff-contracts.md).

## Agent-specific skill references
Use the printed `SKILL_REF` for all babysit invocations, including examples:
Codex `$bbs:<skill>`, OMP/Cursor `/<skill>`, Claude Code/grok `/bbs:<skill>`.

## Resolving shared references
Resolve `../references/<file>.md` from the skill's filesystem directory.
Do not use `skill://` for sibling references: some harnesses strip `..`.

## Output style — terse by default
Keep machine output terse, human output concise, and downstream artifacts
complete: preserve reasons, constraints and gotchas. Use full explanations
for security, destructive actions or ambiguity. Skill-specific formats win.

## Turns and tool output cost context
A hook gives every session and subagent the working rules (batch reads, read by
range, short output, scoped tests, no polling). They are not in your context
(a harness without that hook, or an older `bbs`)? Run `bbs hooks session-rules`
once and follow what it prints; if it is unknown there, keep to the list above.

## Test scope
**A ticket, review, QA pass or phase runs the tests of what it changed, never the
full suite.** The full suite runs once per release. Several sessions share the
machine, and a suite of an hour in each ticket stops them all.
- Use the project's own selector or rule when it has one (`AGENTS.md`, a
  `test-changed` script, a `check` in `.babysit/qa.yaml`); it wins over a skill.
  Else pick the changed test files, the tests of the changed files and those of
  their direct callers. In a big package name the tests; do not run all of it.
- A shared contract, schema, lockfile or runner reaches further: add the tests of
  its consumers, by name.
- The whole suite is fine when it takes under two minutes, or when the user or
  the project's rules ask for it by name.
- Say in the handoff that the full suite was not run, and which changed files no
  test covers. That is not a failed gate.

## Long commands
Run a suite, typecheck, lint or build through `bbs check`: `bbs check <service>`
for the checks in `.babysit/qa.yaml`, `bbs check --run '<command>' --run '…'`
for any other. One queue serves the whole machine, so sessions do not slow each
other into timeouts, and a check that passed on this exact content is not run
again. It prints one line per check and the end of a failing log; a full log is
at the printed path. A single test you are iterating on runs directly.
A later step that needs a check calls `bbs check` with the same command, which
reuses the pass while the content is the same.
- Call it in the foreground with the longest timeout your tool allows (Claude
  Code: `timeout: 600000`). `RUNNING` means `bbs check wait <id>`.
- `--fresh` when the result depends on something outside the checkout: a
  database, a network service, an environment variable, an ignored file you
  changed.
- Never put a command in the background and `sleep` until it ends: every look
  re-reads the whole context. Wait on the thing itself, in one call (a command
  that blocks, `agent-browser wait`, a bounded `until <probe>` for a port).
- An installed `bbs` without `check`: run the command in the foreground.

## Subagents
Some harnesses (Claude Code) start every subagent in the background: the
launch call returns at once and the report arrives later as a notification.
- **Wait for the report.** A launch message is not a result; act on nothing
  the subagent was sent to find or do until its report is in.
- **How to wait.** Do work that touches none of its files, if there is any;
  otherwise end the turn, and the report resumes you. Never poll, sleep or
  read its transcript. Ending a turn this way is a wait, not a stop: it does
  not break a rule to keep going until a condition holds.
- "One at a time" means the next launch follows the previous report.
- Pass the model and effort on each call wherever the skill names them. An
  omitted effort is the harness's choice and changes with the model version.
- A subagent starts its own only when its tool list has the subagent tool;
  without it, the step comes back as a named gap.

<a id="escalation-channels"></a>

## One mode, four escalation channels
Never prompt for taste or cosmetics mid-run. Classify escalation through the
Auto-Decision Framework; look up derivable facts and try recoverable paths.
A second `NEEDS_CONTEXT` in one run means stop and report.

`AGENT_ROLE` (fallback `GT_ROLE`, default `developer`) selects delivery:

| Channel | Action |
|---------|--------|
| `developer` | One `AskUserQuestion`. |
| `dashboard` | Publish an approval record and await its answer. |
| Caller-supplied | Follow the injected escalation adapter. |
| Other roles | Print `NEEDS_CONTEXT` for the orchestrator; never prompt locally. |

An authenticated caller assignment overrides a stale role/spawned shell echo.
Only delivery changes; analysis, artifacts and decisions stay the same.

### `AGENT_ROLE=dashboard`
```bash
bbs ticket approval publish --kind plan --note "<one question>"
bbs ticket approval await
```
Await without a hard timeout: elapsed time is not approval. `await` polls
every 10s, returns the outcome on stdout and the human's note on stderr;
`--reminder-min` defaults to 30. Handle outcomes:

- `approved`: continue.
- `dropped`: stop the ticket and report.
- `redirected`: rework from the required note and publish a new checkpoint.
- `stale`: reviewed `project-plan` artifacts changed; re-publish for review.

Publish once per checkpoint. Re-publishing an unchanged pending record is
idempotent and does not reset its clock.

### `NEEDS_CONTEXT` shape
```text
STATUS: NEEDS_CONTEXT
REASON: <missing fact or conflicting interpretations>
ATTEMPTED: <what you checked>
RECOMMENDATION: <specific question or next action>
```

## Native task list
Multi-step work MUST mirror the driving artifact into the native task list:
Claude Code `TaskCreate`/`TaskUpdate`, Codex `update_plan`, OMP `todo`.
If unavailable, checkpoint milestones on disk. Mark work in progress when
started, complete after verification. On cold resume, rebuild from disk.

## Preamble (run first)
```sh
bbs skill enter --name <skill>
```
Use the skill's frontmatter `name:`. Keep the returned `SESSION_ID` for the
exit call. The command loads config/identity, checks updates, refreshes
sessions, initializes ticket state, recovers context and logs skill start.
The snapshot supplies facts, never release permission. `--json` retains the
telemetry-only API for callers that own bootstrap.

The flags a skill states for a `bbs` command are the ones it needs: run it as
written. For anything else, `bbs <group> <verb> --help` prints that verb's
flags alone and never runs it.

If `bbs` is missing from PATH, try its installed absolute path (usually
`~/.local/bin/bbs`, or the plugin's `bbs` at the plugin root). If absent or
too old, report `BBS_DEGRADED` with `bbs setup` (`go run ./cmd/bbs setup`
from a checkout) / `brew upgrade 2found/2build/bbs` guidance and continue
the skill where possible.

### Interpreting the state echo
- `INVOKER`: escalation channel above.
- `PROACTIVE=false`: run only requested skills; silently skip auto-invocation.
- `TELEMETRY=off`: skip all telemetry; otherwise local only.
- `SPAWNED=true`: skip welcome text and optional summaries.
- `STANDING_CONSENT`, printed only when the caller set it: who approves a spec
  or a plan follows [standing consent](standing-consent.md).

### Ticket consistency — the four-layer invariant
1. Resolve identity on startup/resume: `BABYSIT_TICKET` → manifest cwd-match →
   branch regex. Never infer it from conversation; trunk tickets are valid.
2. Compare `checkpoint.json.ticket` with the resolved ticket. Mismatch →
   `BLOCKED`, naming both IDs and recommending identity correction or
   `bbs autopilot clear <ticket>`; do not resume mismatched state.
3. `bbs autopilot` records step boundaries in `timeline.jsonl`.
4. `bbs ticket get status` is authoritative for ticket existence/status.

No ticket is valid: skip ticket-state writes with a one-line note and use
conversation requirements/plans. Never invent an ID. Branch shape and git
prerequisites belong to workflows.

### Handling update-check output
- `UPGRADE_AVAILABLE <old> <new>`: mention `bbs update` once; continue without updating.
- `JUST_UPGRADED <from> <to>`: start the response with:
  “babysit upgraded v<from> → v<to>. Restart your coding agent to pick up the new skills.”

## Telemetry (run last)
```sh
bbs skill exit --invocation <SESSION_ID> --outcome <outcome>
```
Run after success, error or abort. Outcomes: `success`, `error`, `abort`,
`blocked`, `needs_context`, `done_with_concerns`, `unknown`; the CLI
lower-cases what it gets and records `done`/`succeeded` as `success`. When
compaction lost the ID, pass `--name <skill>` instead of `--invocation`. Exit correlates the event, computes duration and removes only its
invocation marker. Session records remain available for recovery.

## Completion Status Protocol
End with one status block. Verdicts are defined in [Handoff Contracts](handoff-contracts.md).
```text
STATUS: DONE | DONE_WITH_CONCERNS | BLOCKED | NEEDS_CONTEXT
VERDICT: <skill-specific verdict>
SUMMARY: <1–2 sentences>
```
- `DONE`: completed with evidence.
- `DONE_WITH_CONCERNS`: completed with nonblocking concerns.
- `BLOCKED`: cannot proceed: tool/access failure, three failed attempts or security uncertainty.
- `NEEDS_CONTEXT`: requires human information, or scope exceeds what you can self-verify.

Non-happy statuses add `REASON`, `ATTEMPTED`, `RECOMMENDATION`.
Gate-enforced: QA `FAIL` → `BLOCKED`; unresolved material review findings →
`BLOCKED`; minor review residuals → `DONE_WITH_CONCERNS`.
